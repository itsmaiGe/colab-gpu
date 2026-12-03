package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	phaseIdle         = "idle"
	phaseAssigning    = "assigning"
	phaseConnecting   = "connecting"
	phaseOnline       = "online"
	phaseLoadingModel = "loading_model"
	phaseReady        = "ready"
	phaseStopping     = "stopping"

	maxLogLines = 150
)

// Every stage that can wait on the network or on the remote VM is bounded, so a stalled
// install, download, handshake, or release can never keep a billing GPU alive unnoticed.
var (
	modelLoadTimeout = 45 * time.Minute // engine install + weights download + server readiness
	// readinessPollInterval spaces /v1/models probes while the engine starts. A probe is one
	// small request over the existing tunnel, so a short interval costs little.
	readinessPollInterval = time.Second
	releaseTimeout        = 25 * time.Second // one unassign attempt
	reapBackoffMin        = 5 * time.Second  // first retry delay for a failed release
	reapBackoffMax        = 5 * time.Minute
)

func isVMAlivePhase(p string) bool {
	return p == phaseOnline || p == phaseLoadingModel || p == phaseReady
}

// AuthSyncSnapshot is the non-secret runtime descriptor written to CPA's colab-gpu.json
// via host.auth.save so CPA dynamically registers or unregisters colab/* models in real time.
type AuthSyncSnapshot struct {
	Type     string      `json:"type"`
	Label    string      `json:"label"`
	Disabled bool        `json:"disabled"`
	Active   bool        `json:"active"`
	GPU      string      `json:"gpu,omitempty"`
	Revision int64       `json:"revision"`
	Models   []LiveModel `json:"models"`
}

// StatusSnapshot is the JSON payload returned by GET /v0/management/colab/status.
type StatusSnapshot struct {
	Version          string        `json:"version"`
	Phase            string        `json:"phase"`
	VMRunning        bool          `json:"vm_running"`
	ModelRunning     bool          `json:"model_running"`
	Authorized       bool          `json:"authorized"`
	GPU              string        `json:"gpu,omitempty"`
	Runner           string        `json:"runner,omitempty"`
	Model            string        `json:"model,omitempty"`
	Port             int           `json:"port,omitempty"`
	Modality         string        `json:"modality,omitempty"`
	Endpoint         string        `json:"endpoint,omitempty"`
	Hardware         *HardwareInfo `json:"hardware,omitempty"`
	LiveModels       []LiveModel   `json:"live_models"`
	StartedAt        string        `json:"started_at,omitempty"`
	LastActivity     string        `json:"last_activity,omitempty"`
	IdleMinutes      int           `json:"idle_minutes"`
	IdleRemainingSec int           `json:"idle_remaining_sec"`
	DefaultIdle      int           `json:"default_idle_minutes"`
	InFlight         int64         `json:"in_flight"`
	NoticeSeq        uint64        `json:"notice_seq,omitempty"`
	Notice           string        `json:"notice,omitempty"`
	UsageVersion     uint64        `json:"usage_version"`
	CCU              *CCUInfo      `json:"ccu,omitempty"`
	OrphanCount      int           `json:"orphan_count"` // owned runtimes still awaiting release
	ExternalVMs      int           `json:"external_vms"` // runtimes on the account this plugin did not start
	GPUs             []GPUSpec     `json:"gpus"`
	Logs             []string      `json:"logs"`
}

// RuntimeManager orchestrates the two-stage Colab lifecycle:
//
//	Stage 1 (VM):    StartVM / StopVM — allocates GPU VM, opens SSH tunnel, probes hardware, runs idle watchdog.
//	Stage 2 (Model): StartModel / StopModel — loads, hot-switches, or unloads models on the live VM without releasing the GPU.
type RuntimeManager struct {
	mu     sync.RWMutex
	cfg    PluginConfig
	colab  *ColabClient
	usage  *UsageStore
	ledger *Ledger

	phase         string
	vmSpec        VMSpec
	modelSpec     ModelSpec
	assignedGPU   string
	endpoint      string
	proxyURL      string
	proxyToken    string
	tunnel        remoteRuntime
	hardware      *HardwareInfo
	hwProbedAt    time.Time
	liveModels    []LiveModel
	activeSession *activeSessionTracker
	startedAt     time.Time
	idleMinutes   int
	noticeSeq     uint64
	noticeMsg     string
	vmCancel      context.CancelFunc
	modelCancel   context.CancelFunc
	modelDone     chan struct{} // closed when the current model load goroutine has exited
	watchdogStop  context.CancelFunc
	stopDone      chan struct{}
	vmGen         uint64
	modelGen      uint64

	lastActivityUnix atomic.Int64
	inFlight         atomic.Int64

	reconnectMu sync.Mutex

	settling  map[string]int // endpoints currently being released by StopVM / abort (protected by m.mu)
	reapMu    sync.Mutex
	reaping   atomic.Bool
	closed    chan struct{}
	closeOnce sync.Once

	logsMu sync.Mutex
	logs   []string

	syncFn       func(AuthSyncSnapshot) error
	dialTunnelFn func(ctx context.Context, proxyURL, proxyToken string, port int) (remoteRuntime, error)
}

func newRuntimeManager(cfg PluginConfig, syncFn func(AuthSyncSnapshot) error) *RuntimeManager {
	m := &RuntimeManager{
		cfg:         cfg,
		colab:       newColabClient(cfg.StateDir),
		usage:       newUsageStore(cfg.StateDir),
		ledger:      newLedger(cfg.StateDir),
		phase:       phaseIdle,
		idleMinutes: cfg.IdleShutdownMinutes,
		settling:    make(map[string]int),
		logs:        make([]string, 0, maxLogLines),
		closed:      make(chan struct{}),
		syncFn:      syncFn,
		dialTunnelFn: func(ctx context.Context, proxyURL, proxyToken string, port int) (remoteRuntime, error) {
			return dialColabSSH(ctx, proxyURL, proxyToken, port)
		},
	}
	m.colab.warn = m.addLog
	return m
}

func (m *RuntimeManager) Reconfigure(cfg PluginConfig) {
	m.mu.Lock()
	m.cfg = cfg
	if m.phase == phaseIdle {
		m.idleMinutes = cfg.IdleShutdownMinutes
	}
	m.colab.SetStateDir(cfg.StateDir)
	m.usage.SetStateDir(cfg.StateDir)
	m.ledger.SetStateDir(cfg.StateDir)
	m.mu.Unlock()
}

// spawn runs a background task. A panic is logged and routed to abort (which must restore a
// consistent state) instead of crashing the CPA host process this plugin is loaded into.
func (m *RuntimeManager) spawn(task string, fn func(), abort func()) {
	safeGo(fn, func(r any) {
		m.addLog("Internal error in %s: %v", task, r)
		if abort != nil {
			abort()
		}
	})
}

// resetRuntimeLocked clears every field describing the live VM. Callers capture what they
// still need (endpoint, session, tunnel) beforehand.
func (m *RuntimeManager) resetRuntimeLocked() {
	m.tunnel = nil
	m.endpoint = ""
	m.proxyURL = ""
	m.proxyToken = ""
	m.assignedGPU = ""
	m.liveModels = nil
	m.hardware = nil
	m.hwProbedAt = time.Time{}
	m.activeSession = nil
	m.modelSpec = ModelSpec{}
}

func (m *RuntimeManager) setNoticeLocked(msg string) {
	msg = strings.TrimSpace(msg)
	if msg == "" {
		return
	}
	m.noticeSeq++
	m.noticeMsg = msg
}

func (m *RuntimeManager) UsageReport(days, tzOffsetMin int, hasTZ bool) UsageReport {
	now := time.Now()
	if hasTZ {
		// JS Date.getTimezoneOffset() returns UTC - local in minutes (e.g. -480 for UTC+8).
		if tzOffsetMin < -14*60 {
			tzOffsetMin = -14 * 60
		} else if tzOffsetMin > 14*60 {
			tzOffsetMin = 14 * 60
		}
		now = now.In(time.FixedZone("client", -tzOffsetMin*60))
	}
	return m.usage.Report(days, now)
}

func isProgressLogLine(s string) bool {
	if strings.ContainsAny(s, "⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏▕▏█") {
		return true
	}
	// Match curl -# progress bars such as "########   94.1%" (with or without timestamp prefix).
	trimmed := s
	if strings.HasPrefix(trimmed, "[") && len(trimmed) > 11 && trimmed[9] == ']' {
		trimmed = strings.TrimSpace(trimmed[10:])
	}
	return (strings.HasPrefix(trimmed, "##") || strings.HasPrefix(trimmed, "# ")) && strings.HasSuffix(trimmed, "%")
}

// sanitizeRemoteLog strips ANSI escape sequences and carriage-return redraw prefixes
// (such as Ollama's pull progress spinner and curl's download bar) so logs stay concise and readable.
func sanitizeRemoteLog(raw string) (string, bool) {
	// Strip ANSI CSI sequences (\x1b[...letter).
	var b strings.Builder
	b.Grow(len(raw))
	for i := 0; i < len(raw); i++ {
		if raw[i] == 0x1b && i+1 < len(raw) && raw[i+1] == '[' {
			i += 2
			for i < len(raw) && !(raw[i] >= '@' && raw[i] <= '~') {
				i++
			}
			continue
		}
		b.WriteByte(raw[i])
	}
	s := b.String()
	// Keep only the final carriage-return segment if a line redrew itself with \r.
	if idx := strings.LastIndexByte(s, '\r'); idx >= 0 {
		s = s[idx+1:]
	}
	s = strings.TrimSpace(s)
	return s, isProgressLogLine(s)
}

func (m *RuntimeManager) addLog(format string, args ...any) {
	clean, isProgress := sanitizeRemoteLog(fmt.Sprintf(format, args...))
	if clean == "" {
		return
	}
	msg := fmt.Sprintf("[%s] %s", time.Now().Format("15:04:05"), clean)
	m.logsMu.Lock()
	// Collapse consecutive progress-bar ticks (e.g. curl -# or ollama pull 1%..99%) into one live line.
	if isProgress && len(m.logs) > 0 && isProgressLogLine(m.logs[len(m.logs)-1]) {
		m.logs[len(m.logs)-1] = msg
	} else if len(m.logs) >= maxLogLines {
		copy(m.logs, m.logs[1:])
		m.logs[len(m.logs)-1] = msg
	} else {
		m.logs = append(m.logs, msg)
	}
	m.logsMu.Unlock()
}

func (m *RuntimeManager) snapshotLogs() []string {
	m.logsMu.Lock()
	defer m.logsMu.Unlock()
	out := make([]string, len(m.logs))
	copy(out, m.logs)
	return out
}

func (m *RuntimeManager) TouchActivity() {
	m.lastActivityUnix.Store(time.Now().Unix())
}

// BeginInference admits one request to the serving model. The in-flight count is raised while
// the state lock is still held, so the idle watchdog (which re-checks it under the write lock)
// can never shut the VM down between admission and accounting.
func (m *RuntimeManager) BeginInference() (*http.Client, int, error) {
	m.mu.RLock()
	phase := m.phase
	tunnel := m.tunnel
	port := m.modelSpec.Port
	admitted := phase == phaseReady && tunnel != nil
	if admitted {
		m.inFlight.Add(1)
	}
	m.mu.RUnlock()

	if !admitted {
		if phase == phaseOnline || phase == phaseLoadingModel {
			return nil, 0, fmt.Errorf("Colab GPU is online, but no model is serving yet (state: %s)", phase)
		}
		return nil, 0, fmt.Errorf("Colab runtime is not running (state: %s)", phase)
	}
	m.TouchActivity()
	if !tunnel.IsAlive() {
		if err := m.reconnectTunnel(context.Background()); err != nil {
			m.EndInference()
			return nil, 0, fmt.Errorf("Colab SSH tunnel disconnected: %w", err)
		}
		m.mu.RLock()
		tunnel = m.tunnel
		m.mu.RUnlock()
		if tunnel == nil {
			m.EndInference()
			return nil, 0, errors.New("Colab SSH tunnel unavailable")
		}
	}
	return tunnel.HTTPClient(), port, nil
}

func (m *RuntimeManager) EndInference() {
	m.TouchActivity()
	if m.inFlight.Add(-1) < 0 {
		m.inFlight.Store(0)
	}
}

// LiveModels returns a defensive copy of currently serving models ONLY when ready.
func (m *RuntimeManager) LiveModels() []LiveModel {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.phase != phaseReady || len(m.liveModels) == 0 {
		return nil
	}
	out := make([]LiveModel, len(m.liveModels))
	copy(out, m.liveModels)
	return out
}

// ResolveUpstreamModel maps a public CPA model ID ("colab/<x>") back to the exact upstream ID.
func (m *RuntimeManager) ResolveUpstreamModel(requested string) (LiveModel, bool) {
	req := strings.TrimSpace(requested)
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.phase != phaseReady {
		return LiveModel{}, false
	}
	for _, lm := range m.liveModels {
		if strings.EqualFold(lm.PublicID, req) || strings.EqualFold(lm.UpstreamID, req) {
			return lm, true
		}
	}
	return LiveModel{}, false
}

// SyncHostAuth pushes the current runtime state to CPA via host.auth.save,
// triggering immediate model registration (when ready) or removal (when online/stopped).
func (m *RuntimeManager) SyncHostAuth() {
	if m.syncFn == nil {
		return
	}
	m.mu.RLock()
	active := m.phase == phaseReady && len(m.liveModels) > 0
	gpu := m.assignedGPU
	models := make([]LiveModel, 0, len(m.liveModels))
	if active {
		models = append(models, m.liveModels...)
	}
	m.mu.RUnlock()

	label := "Google Colab GPU"
	if gpu != "" {
		label = fmt.Sprintf("Google Colab (%s)", gpu)
	}
	snap := AuthSyncSnapshot{
		Type:     providerID,
		Label:    label,
		Disabled: false,
		Active:   active,
		GPU:      gpu,
		Revision: time.Now().UnixNano(),
		Models:   models,
	}
	if err := m.syncFn(snap); err != nil {
		m.addLog("host auth sync warning: %v", err)
	}
}

// errNoComputeUnits is returned by StartVM when the Colab Compute Units balance is 0.
// The panel matches this text to show a localized message.
var errNoComputeUnits = errors.New("no Colab Compute Units left (balance 0); top up before starting a GPU")

// StartVM (Stage 1) allocates a Colab GPU/CPU VM, establishes /colab/ssh, probes hardware,
// and transitions to phaseOnline so the user sees the real GPU/VRAM before choosing a model.
func (m *RuntimeManager) StartVM(spec VMSpec) error {
	m.mu.Lock()
	defaultGPU := m.cfg.DefaultGPU
	defaultIdle := m.cfg.IdleShutdownMinutes
	m.mu.Unlock()

	if err := spec.ValidateAndNormalize(defaultGPU); err != nil {
		return err
	}
	if !m.colab.HasAuth() {
		return errors.New("Google Colab OAuth not connected")
	}
	// Refuse to boot on an empty Compute Units balance. If the balance cannot be read,
	// starting is still allowed so a flaky ccu-info call never blocks the user.
	ccuCtx, ccuCancel := context.WithTimeout(context.Background(), 15*time.Second)
	ccu, ccuErr := m.colab.GetCCUInfo(ccuCtx, true)
	ccuCancel()
	if ccuErr == nil && ccu != nil && ccu.CurrentBalance <= 0 {
		return errNoComputeUnits
	}

	m.mu.Lock()
	if m.phase != phaseIdle {
		cur := m.phase
		m.mu.Unlock()
		return fmt.Errorf("instance is already %s", cur)
	}
	m.vmGen++
	gen := m.vmGen
	m.modelGen++
	vmCtx, cancel := context.WithCancel(context.Background())
	m.vmCancel = cancel
	m.modelCancel = nil
	m.phase = phaseAssigning
	m.vmSpec = spec
	m.resetRuntimeLocked()
	m.startedAt = time.Now()
	if spec.IdleMinutes != nil && *spec.IdleMinutes >= 0 {
		m.idleMinutes = *spec.IdleMinutes
	} else {
		m.idleMinutes = defaultIdle
	}
	m.mu.Unlock()

	m.logsMu.Lock()
	m.logs = m.logs[:0]
	m.logsMu.Unlock()

	m.addLog("Allocating Colab instance (%s)...", spec.GPU)
	m.spawn("instance startup", func() { m.bootVMSequence(vmCtx, gen, spec) }, func() {
		_ = m.StopVM(context.Background(), "internal error")
	})
	return nil
}

func (m *RuntimeManager) bootVMSequence(ctx context.Context, gen uint64, spec VMSpec) {
	// abort returns to idle and releases the allocated runtime, provided this boot still owns
	// the state. After a concurrent StopVM (newer vmGen) that call has already taken over both.
	abort := func(err error) {
		canceled := errors.Is(err, context.Canceled)
		if canceled {
			m.addLog("Instance startup canceled")
		} else {
			m.addLog("Instance startup failed: %v", err)
		}
		var endpoint string
		var session *activeSessionTracker
		var tunnel remoteRuntime
		m.mu.Lock()
		if m.vmGen == gen {
			endpoint, session, tunnel = m.endpoint, m.activeSession, m.tunnel
			m.resetRuntimeLocked()
			m.markSettlingLocked(endpoint)
			m.phase = phaseIdle
			m.vmCancel = nil
			if !canceled {
				m.setNoticeLocked(err.Error())
			}
		}
		m.mu.Unlock()
		if tunnel != nil {
			tunnel.Close()
		}
		reason := "startup failed"
		if canceled {
			reason = "startup canceled"
		}
		_ = m.settle(endpoint, session, reason)
		m.SyncHostAuth()
	}

	bootStart := time.Now()

	// Snapshot pre-boot CU balance for accurate session usage accounting.
	var startBalCU float64
	var hasStartBal bool
	if ccu, err := m.colab.GetCCUInfo(ctx, false); err == nil && ccu != nil {
		startBalCU = ccu.CurrentBalance
		hasStartBal = true
	}

	// 1. Allocate Colab VM (supports AUTO fallback chain).
	attempts := resolveGPUAttempts(spec.GPU)
	var assigned *assignResult
	var assignedSpec GPUSpec
	var lastAssignErr error
	triedIDs := make([]string, 0, len(attempts))
	for i, candidate := range attempts {
		if ctx.Err() != nil {
			abort(ctx.Err())
			return
		}
		triedIDs = append(triedIDs, candidate.ID)
		m.addLog("Requesting %s (%d/%d)...", candidate.ID, i+1, len(attempts))
		res, err := m.colab.Assign(ctx, candidate)
		if err == nil {
			assigned = res
			assignedSpec = candidate
			break
		}
		lastAssignErr = err
		m.addLog("%s unavailable: %v", candidate.ID, err)
	}
	if assigned == nil {
		if len(triedIDs) > 1 && lastAssignErr != nil {
			abort(fmt.Errorf("all GPUs unavailable (%s): %w", strings.Join(triedIDs, " → "), lastAssignErr))
		} else if lastAssignErr != nil {
			abort(lastAssignErr)
		} else {
			abort(errors.New("no Colab runtime allocated"))
		}
		return
	}
	gpuName := assignedSpec.ID
	if assigned.Accelerator != "" && assigned.Accelerator != "NONE" {
		gpuName = assigned.Accelerator
	}
	m.addLog("Allocated %s (endpoint %s)", gpuName, assigned.Endpoint)

	// Take ownership: publish the endpoint and write it to the ledger in one critical section,
	// so the reaper never sees an owned runtime that is not also the active one.
	session := &activeSessionTracker{
		StartedAt:      time.Now().UTC(),
		GPU:            gpuName,
		EstCUHour:      assignedSpec.EstCUHour,
		StartBalanceCU: startBalCU,
		HasStartBal:    hasStartBal,
	}
	m.mu.Lock()
	owned := m.vmGen == gen && ctx.Err() == nil
	if owned {
		m.phase = phaseConnecting
		m.assignedGPU = gpuName
		m.endpoint = assigned.Endpoint
		m.proxyURL = assigned.RuntimeProxyInfo.URL
		m.proxyToken = assigned.RuntimeProxyInfo.Token
		m.activeSession = session
	} else {
		m.markSettlingLocked(assigned.Endpoint)
	}
	ledgerErr := m.ledger.Add(assigned.Endpoint)
	m.mu.Unlock()
	if ledgerErr != nil {
		m.addLog("Ownership ledger write warning: %v", ledgerErr)
	}
	if !owned {
		// Canceled while Google was still provisioning: release and book usage right away.
		_ = m.settle(assigned.Endpoint, session, "startup canceled")
		abort(context.Canceled)
		return
	}

	// 2. Establish official /colab/ssh WebSocket tunnel.
	m.addLog("Connecting encrypted /colab/ssh tunnel...")
	tunnel, err := m.dialTunnelFn(ctx, assigned.RuntimeProxyInfo.URL, assigned.RuntimeProxyInfo.Token, 8000)
	if err != nil {
		if ctx.Err() != nil {
			err = ctx.Err()
		} else {
			err = fmt.Errorf("SSH tunnel: %w", err)
		}
		abort(err)
		return
	}
	m.mu.Lock()
	if m.vmGen != gen || ctx.Err() != nil {
		m.mu.Unlock()
		tunnel.Close()
		abort(context.Canceled)
		return
	}
	m.tunnel = tunnel
	m.mu.Unlock()

	// 3. Probe real allocated GPU/VRAM (or CPU/RAM).
	if hw, err := tunnel.ProbeHardware(ctx); err == nil && hw != nil {
		m.mu.Lock()
		if m.vmGen == gen {
			m.hardware = hw
			m.hwProbedAt = time.Now()
			if m.activeSession != nil {
				m.activeSession.DeviceName = hw.DeviceName
			}
		}
		m.mu.Unlock()
		if hw.VRAMTotalMB > 0 {
			m.addLog("Hardware ready: %s (%.1f GB VRAM)", hw.DeviceName, float64(hw.VRAMTotalMB)/1024.0)
		} else {
			m.addLog("Hardware ready: %s", hw.DeviceName)
		}
	}

	// 4. Transition to ONLINE and start the idle watchdog.
	m.TouchActivity()
	m.mu.Lock()
	if m.vmGen != gen || ctx.Err() != nil {
		m.mu.Unlock()
		abort(context.Canceled)
		return
	}
	m.phase = phaseOnline
	m.vmCancel = nil
	if m.watchdogStop != nil {
		m.watchdogStop()
	}
	wdCtx, wdCancel := context.WithCancel(context.Background())
	m.watchdogStop = wdCancel
	m.mu.Unlock()

	m.addLog("Instance online in %s · Ready to load any model", formatElapsed(time.Since(bootStart)))
	m.SyncHostAuth()
	m.spawn("idle watchdog", func() { m.watchdogLoop(wdCtx, gen) }, nil)
}

// StartModel (Stage 2) loads or hot-switches a model server on the already-running Colab VM
// without releasing the GPU runtime. If loading fails, the VM stays online so you can retry
// or pick another model immediately.
func (m *RuntimeManager) StartModel(spec ModelSpec) error {
	if err := spec.ValidateAndNormalize(); err != nil {
		return err
	}

	m.mu.Lock()
	if m.phase != phaseOnline && m.phase != phaseReady {
		cur := m.phase
		m.mu.Unlock()
		return fmt.Errorf("instance must be online before loading a model (current state: %s)", cur)
	}
	if m.tunnel == nil {
		m.mu.Unlock()
		return errors.New("SSH tunnel unavailable; restart instance")
	}
	prevCancel := m.modelCancel
	vmGen := m.vmGen
	assignedGPU := m.assignedGPU
	m.modelGen++
	modelGen := m.modelGen
	modelCtx, cancel := context.WithTimeout(context.Background(), modelLoadTimeout)
	m.modelCancel = cancel
	done := make(chan struct{})
	m.modelDone = done
	switching := m.phase == phaseReady
	m.phase = phaseLoadingModel
	m.modelSpec = spec
	m.liveModels = nil
	m.mu.Unlock()

	if prevCancel != nil {
		prevCancel()
	}

	// Immediately unregister any previously running model while switching.
	if switching {
		m.SyncHostAuth()
		m.addLog("Switching model on %s -> %s (%s, port %d)...", assignedGPU, spec.Model, spec.Runner, spec.Port)
	} else {
		m.addLog("Loading %s via %s (port %d)...", spec.Model, spec.Runner, spec.Port)
	}

	m.TouchActivity()
	m.spawn("model load", func() {
		defer close(done)
		m.bootModelSequence(modelCtx, vmGen, modelGen, assignedGPU, spec)
	}, func() {
		_ = m.StopModel(context.Background())
	})
	return nil
}

func (m *RuntimeManager) bootModelSequence(ctx context.Context, vmGen, modelGen uint64, assignedGPU string, spec ModelSpec) {
	failModel := func(err error) {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			err = fmt.Errorf("model load exceeded the %s limit", modelLoadTimeout)
		}
		m.mu.RLock()
		sameVM := m.vmGen == vmGen
		sameModel := m.modelGen == modelGen
		tunnel := m.tunnel
		m.mu.RUnlock()
		if !sameVM || !sameModel {
			return
		}

		// Stop the launcher and any partial server process on the VM, keeping the GPU VM alive.
		if tunnel != nil && tunnel.IsAlive() {
			cleanCtx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
			_, _ = tunnel.RunCommand(cleanCtx, buildStopRunnerScript(), nil)
			if hw, hwErr := tunnel.ProbeHardware(cleanCtx); hwErr == nil && hw != nil {
				m.mu.Lock()
				if m.vmGen == vmGen {
					m.hardware = hw
					m.hwProbedAt = time.Now()
				}
				m.mu.Unlock()
			}
			cancel()
		}

		m.mu.Lock()
		if m.vmGen == vmGen && m.modelGen == modelGen {
			m.liveModels = nil
			if m.modelCancel != nil {
				m.modelCancel() // release the load deadline timer
				m.modelCancel = nil
			}
			if isVMAlivePhase(m.phase) {
				m.phase = phaseOnline
			}
			if errors.Is(err, context.Canceled) {
				m.addLog("Model load canceled · GPU instance remains online")
			} else {
				m.setNoticeLocked(err.Error())
				m.addLog("Model load failed (GPU instance kept online): %v", err)
			}
		}
		m.mu.Unlock()
		m.SyncHostAuth()
	}

	loadStart := time.Now()

	// Ensure SSH tunnel is alive and pointed at the chosen runner's port.
	m.mu.RLock()
	tunnel := m.tunnel
	m.mu.RUnlock()
	if tunnel == nil || !tunnel.IsAlive() {
		if err := m.reconnectTunnel(ctx); err != nil {
			failModel(fmt.Errorf("SSH tunnel reconnect failed: %w", err))
			return
		}
		m.mu.RLock()
		tunnel = m.tunnel
		m.mu.RUnlock()
	}
	if tunnel == nil {
		failModel(errors.New("SSH tunnel unavailable"))
		return
	}
	tunnel.SetTargetPort(spec.Port)

	// 1. Stop any prior engine process (freeing VRAM) and start the new workload.
	script, err := buildRunnerScript(spec, assignedGPU)
	if err != nil {
		failModel(err)
		return
	}
	if ctx.Err() != nil {
		failModel(ctx.Err())
		return
	}
	m.addLog("Starting %s server on 127.0.0.1:%d...", spec.Runner, spec.Port)
	if _, err := tunnel.RunCommand(ctx, launchCommand(script), func(line string) {
		m.addLog("%s", truncateStr(line, 220))
	}); err != nil {
		failModel(fmt.Errorf("launch %s: %w", spec.Runner, err))
		return
	}

	// 2. Poll readiness & discover real models from /v1/models (or 2xx /health for custom).
	m.addLog("Engine launched after %s · Waiting for model readiness on port %d...", formatElapsed(time.Since(loadStart)), spec.Port)
	var discovered []LiveModel
	lastLogPoll := time.Now()

	// Bounded by ctx (modelLoadTimeout): a timeout is always a failure, never "ready".
	for {
		if ctx.Err() != nil {
			failModel(ctx.Err())
			return
		}
		m.TouchActivity()
		if models, ok := DiscoverModels(ctx, tunnel.HTTPClient(), spec.Runner, spec.Model, spec.Modality); ok {
			discovered = models
			break
		}
		if time.Since(lastLogPoll) >= 6*time.Second {
			lastLogPoll = time.Now()
			out, _ := tunnel.RunCommand(ctx, fmt.Sprintf(
				`PID=$(cat %s 2>/dev/null || true); if [ -z "$PID" ] || ! kill -0 "$PID" 2>/dev/null; then echo "__EXITED__"; tail -n 15 %s 2>/dev/null || true; else tail -n 3 %s 2>/dev/null || true; fi`,
				remotePIDFile, remoteLogFile, remoteLogFile,
			), nil)
			if strings.Contains(out, "__EXITED__") {
				cleanOut := strings.TrimSpace(strings.ReplaceAll(out, "__EXITED__", ""))
				failModel(fmt.Errorf("server exited early: %s", truncateStr(cleanOut, 300)))
				return
			}
			for _, ln := range strings.Split(strings.TrimSpace(out), "\n") {
				ln = strings.TrimSpace(ln)
				if ln != "" {
					m.addLog("[server] %s", truncateStr(ln, 200))
				}
			}
		}
		select {
		case <-ctx.Done():
			failModel(ctx.Err())
			return
		case <-time.After(readinessPollInterval):
		}
	}

	if len(discovered) == 0 {
		if spec.Model != "" {
			discovered = fallbackLiveModels(spec.Model, modelTypeForModality(spec.Modality))
		} else {
			failModel(errors.New("server became ready but /v1/models returned no models; specify a model name"))
			return
		}
	}

	// 3. Refresh GPU VRAM telemetry now that weights are loaded.
	if hw, err := tunnel.ProbeHardware(ctx); err == nil && hw != nil {
		m.mu.Lock()
		if m.vmGen == vmGen {
			m.hardware = hw
			m.hwProbedAt = time.Now()
		}
		m.mu.Unlock()
	}

	// 4. Transition to READY and dynamically register live models in CPA!
	m.TouchActivity()
	m.mu.Lock()
	if m.vmGen != vmGen || m.modelGen != modelGen {
		m.mu.Unlock()
		return
	}
	m.phase = phaseReady
	m.liveModels = discovered
	if m.modelCancel != nil {
		m.modelCancel() // release the load deadline timer
		m.modelCancel = nil
	}
	if m.activeSession != nil {
		for _, lm := range discovered {
			m.activeSession.AddModel(lm.UpstreamID)
		}
	}
	m.mu.Unlock()

	names := make([]string, len(discovered))
	for i, lm := range discovered {
		names[i] = lm.PublicID
	}
	m.addLog("Model ready in %s · Registered in CPA: %s", formatElapsed(time.Since(loadStart)), strings.Join(names, ", "))
	m.SyncHostAuth()
}

// StopModel unloads the currently serving (or loading) model and frees GPU VRAM while
// keeping the Colab VM alive in phaseOnline so another model can be loaded immediately.
func (m *RuntimeManager) StopModel(ctx context.Context) error {
	m.mu.Lock()
	if m.phase != phaseReady && m.phase != phaseLoadingModel {
		cur := m.phase
		m.mu.Unlock()
		if cur == phaseOnline {
			return nil
		}
		return fmt.Errorf("no model is running (state: %s)", cur)
	}
	cancelModel := m.modelCancel
	m.modelCancel = nil
	loadDone := m.modelDone
	m.modelGen++
	vmGen := m.vmGen
	tunnel := m.tunnel
	m.liveModels = nil
	m.phase = phaseOnline
	m.mu.Unlock()

	// Cancel an in-progress load and wait for it to let go of the VM, so the stop script
	// below always runs after the launcher was started and can terminate it.
	if cancelModel != nil {
		cancelModel()
	}
	if loadDone != nil {
		select {
		case <-loadDone:
		case <-time.After(5 * time.Second):
		}
	}

	// Unregister models from CPA immediately before stopping remote process.
	m.SyncHostAuth()

	if tunnel != nil && tunnel.IsAlive() {
		stopCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		if _, err := tunnel.RunCommand(stopCtx, buildStopRunnerScript(), nil); err != nil {
			m.addLog("Stop model warning: %v", err)
		}
		if hw, err := tunnel.ProbeHardware(stopCtx); err == nil && hw != nil {
			m.mu.Lock()
			if m.vmGen == vmGen {
				m.hardware = hw
				m.hwProbedAt = time.Now()
			}
			m.mu.Unlock()
		}
	}

	m.TouchActivity()
	m.addLog("Model unloaded · GPU instance remains online")
	return nil
}

func (m *RuntimeManager) watchdogLoop(ctx context.Context, gen uint64) {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.mu.RLock()
			if m.vmGen != gen || !isVMAlivePhase(m.phase) {
				m.mu.RUnlock()
				return
			}
			phase := m.phase
			idleMin := m.idleMinutes
			m.mu.RUnlock()

			if idleMin <= 0 {
				continue
			}
			if phase == phaseLoadingModel || m.inFlight.Load() > 0 {
				m.TouchActivity()
				continue
			}
			// Re-evaluated under the state write lock inside stopVM, so a request admitted
			// in the meantime always wins over the shutdown.
			stillIdle := func() bool {
				lastAct := time.Unix(m.lastActivityUnix.Load(), 0)
				return m.vmGen == gen && m.phase != phaseLoadingModel && m.inFlight.Load() == 0 &&
					time.Since(lastAct) >= time.Duration(idleMin)*time.Minute
			}
			if stillIdle() {
				m.addLog("Idle for %dm — auto-stopping Colab VM to save CU", idleMin)
				_ = m.stopVM(context.Background(), "idle timeout", stillIdle)
			}
		}
	}
}

// reconnectTunnel refreshes the Colab proxy token via ListAssignments and redials SSH if dropped.
// Serialized with reconnectMu so concurrent inference requests share one redial.
func (m *RuntimeManager) reconnectTunnel(ctx context.Context) error {
	m.reconnectMu.Lock()
	defer m.reconnectMu.Unlock()

	m.mu.RLock()
	gen := m.vmGen
	endpoint := m.endpoint
	existing := m.tunnel
	port := m.modelSpec.Port
	if port <= 0 {
		port = 8000
	}
	phase := m.phase
	m.mu.RUnlock()
	if !isVMAlivePhase(phase) || endpoint == "" {
		return errors.New("no active runtime")
	}
	if existing != nil && existing.IsAlive() {
		return nil
	}

	assigns, err := m.colab.ListAssignments(ctx)
	if err != nil {
		return err
	}
	var match *ListedAssignment
	for i := range assigns {
		if assigns[i].Endpoint == endpoint {
			match = &assigns[i]
			break
		}
	}
	if match == nil {
		_ = m.StopVM(context.Background(), "remote VM terminated")
		return errors.New("Colab VM no longer active")
	}
	newTunnel, err := m.dialTunnelFn(ctx, match.RuntimeProxyInfo.URL, match.RuntimeProxyInfo.Token, port)
	if err != nil {
		return err
	}
	m.mu.Lock()
	if m.vmGen != gen || !isVMAlivePhase(m.phase) {
		m.mu.Unlock()
		newTunnel.Close()
		return context.Canceled
	}
	old := m.tunnel
	m.tunnel = newTunnel
	m.proxyURL = match.RuntimeProxyInfo.URL
	m.proxyToken = match.RuntimeProxyInfo.Token
	m.mu.Unlock()
	if old != nil {
		old.Close()
	}
	m.addLog("Reconnected /colab/ssh tunnel")
	return nil
}

// SyncModels re-queries /v1/models on the active Colab server and updates CPA immediately.
func (m *RuntimeManager) SyncModels(ctx context.Context) ([]LiveModel, error) {
	m.mu.RLock()
	phase := m.phase
	vmGen := m.vmGen
	modelGen := m.modelGen
	tunnel := m.tunnel
	runner := m.modelSpec.Runner
	fallback := m.modelSpec.Model
	modality := m.modelSpec.Modality
	m.mu.RUnlock()
	if phase != phaseReady || tunnel == nil {
		return nil, errors.New("no model server is currently running")
	}

	models, ready := DiscoverModels(ctx, tunnel.HTTPClient(), runner, fallback, modality)
	if !ready || len(models) == 0 {
		return nil, errors.New("failed to query /v1/models from running server")
	}
	m.mu.Lock()
	if m.phase != phaseReady || m.vmGen != vmGen || m.modelGen != modelGen {
		m.mu.Unlock()
		return nil, errors.New("model state changed while syncing")
	}
	m.liveModels = models
	m.mu.Unlock()
	m.SyncHostAuth()
	m.addLog("Synced %d live model(s) with CPA", len(models))
	return models, nil
}

// StopVM terminates the running Colab VM immediately, closes SSH, and removes all colab/* models from CPA.
// Concurrent calls while already stopping wait cleanly for teardown completion without clobbering state.
func (m *RuntimeManager) StopVM(ctx context.Context, reason string) error {
	return m.stopVM(ctx, reason, nil)
}

// stopVM is StopVM with an optional precondition evaluated under the state write lock.
func (m *RuntimeManager) stopVM(ctx context.Context, reason string, onlyIf func() bool) error {
	m.mu.Lock()
	if m.phase == phaseIdle {
		m.mu.Unlock()
		return nil
	}
	if m.phase == phaseStopping && m.stopDone != nil {
		waitCh := m.stopDone
		m.mu.Unlock()
		select {
		case <-waitCh:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	if onlyIf != nil && !onlyIf() {
		m.mu.Unlock()
		return nil
	}
	cancelVM := m.vmCancel
	m.vmCancel = nil
	cancelModel := m.modelCancel
	m.modelCancel = nil
	cancelWD := m.watchdogStop
	m.watchdogStop = nil
	m.vmGen++
	stopGen := m.vmGen
	m.modelGen++
	endpoint, session, tunnel := m.endpoint, m.activeSession, m.tunnel
	m.resetRuntimeLocked()
	m.markSettlingLocked(endpoint)
	m.phase = phaseStopping
	doneCh := make(chan struct{})
	m.stopDone = doneCh
	m.mu.Unlock()

	defer func() {
		m.mu.Lock()
		if m.vmGen == stopGen {
			m.phase = phaseIdle
		}
		if m.stopDone == doneCh {
			m.stopDone = nil
		}
		m.mu.Unlock()
		close(doneCh)
		// Immediately clear models from CPA so zero colab/* models linger when stopped.
		m.SyncHostAuth()
	}()

	if cancelWD != nil {
		cancelWD()
	}
	if cancelModel != nil {
		cancelModel()
	}
	if cancelVM != nil {
		cancelVM()
	}
	if tunnel != nil {
		tunnel.Close()
	}
	return m.settle(endpoint, session, reason)
}

// settle releases a runtime this plugin owns and books its usage. A failed release leaves the
// endpoint in the ledger and hands it to the background reaper, which retries until Google
// confirms the VM is gone. Caller must have called markSettlingLocked(endpoint) under m.mu.
func (m *RuntimeManager) settle(endpoint string, session *activeSessionTracker, reason string) error {
	if endpoint == "" {
		return nil
	}
	unmarked := false
	defer func() {
		if !unmarked {
			m.unmarkSettling(endpoint)
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), releaseTimeout)
	defer cancel()
	err := m.release(ctx, endpoint)
	m.unmarkSettling(endpoint)
	unmarked = true
	if err != nil {
		m.addLog("Release of %s failed, retrying in background: %v", endpoint, err)
		m.mu.Lock()
		m.setNoticeLocked(fmt.Sprintf("Colab VM %s is not released yet; retrying automatically", endpoint))
		m.mu.Unlock()
		m.kickReaper()
	} else {
		m.addLog("Terminated Colab VM %s (%s)", endpoint, reason)
	}
	if session != nil {
		m.recordSession(ctx, session, reason)
	}
	return err
}

// release unassigns one owned runtime and, once Google confirms, drops it from the ledger.
func (m *RuntimeManager) release(ctx context.Context, endpoint string) error {
	if err := m.colab.Unassign(ctx, endpoint); err != nil {
		return err
	}
	if err := m.ledger.Remove(endpoint); err != nil {
		m.addLog("Ownership ledger write warning: %v", err)
	}
	return nil
}

// recordSession books one finished VM session (real CU delta if settled, else a duration-based estimate).
func (m *RuntimeManager) recordSession(ctx context.Context, session *activeSessionTracker, reason string) {
	endedAt := time.Now().UTC()
	durSec := int(endedAt.Sub(session.StartedAt).Seconds())
	if durSec < 0 {
		durSec = 0
	}
	estimate := func() (float64, bool) {
		if durSec >= 5 && session.EstCUHour > 0 {
			return session.EstCUHour * (float64(durSec) / 3600.0), true
		}
		return 0, false
	}
	cuUsed, estimated := estimate()
	if endCCU, err := m.colab.GetCCUInfo(ctx, true); err == nil && endCCU != nil && session.HasStartBal {
		if delta := session.StartBalanceCU - endCCU.CurrentBalance; delta > 0.001 {
			cuUsed, estimated = delta, false
		}
	}
	models := make([]string, len(session.Models))
	copy(models, session.Models)
	if err := m.usage.Record(UsageSession{
		StartedAt:   formatRFC3339(session.StartedAt),
		EndedAt:     formatRFC3339(endedAt),
		DurationSec: durSec,
		GPU:         session.GPU,
		DeviceName:  session.DeviceName,
		Models:      models,
		CUUsed:      cuUsed,
		Estimated:   estimated,
		StopReason:  reason,
	}); err != nil {
		m.addLog("Usage history save warning: %v", err)
	}
}

func (m *RuntimeManager) markSettlingLocked(ep string) {
	if ep == "" {
		return
	}
	if m.settling == nil {
		m.settling = make(map[string]int)
	}
	m.settling[ep]++
}

func (m *RuntimeManager) unmarkSettling(ep string) {
	if ep == "" {
		return
	}
	m.mu.Lock()
	if n := m.settling[ep]; n <= 1 {
		delete(m.settling, ep)
	} else {
		m.settling[ep] = n - 1
	}
	m.mu.Unlock()
}

// pendingReleasesLocked returns owned endpoints that are neither active nor currently settling.
// Caller must hold m.mu (read or write).
func (m *RuntimeManager) pendingReleasesLocked() []string {
	all := m.ledger.Except(m.endpoint)
	if len(all) == 0 || len(m.settling) == 0 {
		return all
	}
	out := make([]string, 0, len(all))
	for _, ep := range all {
		if m.settling[ep] == 0 {
			out = append(out, ep)
		}
	}
	return out
}

// pendingReleases lists owned runtimes that are no longer in use and still await release.
// The ledger is read under the state lock so it is always consistent with m.endpoint and m.settling.
func (m *RuntimeManager) pendingReleases() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.pendingReleasesLocked()
}

// reapOnce attempts to release every pending runtime once.
func (m *RuntimeManager) reapOnce(ctx context.Context) (released, remaining int) {
	m.reapMu.Lock()
	defer m.reapMu.Unlock()

	pending := m.pendingReleases()
	if !m.colab.HasAuth() {
		return 0, len(pending)
	}
	for _, ep := range pending {
		relCtx, cancel := context.WithTimeout(ctx, releaseTimeout)
		err := m.release(relCtx, ep)
		cancel()
		if err != nil {
			m.addLog("Release of %s failed: %v", ep, err)
			continue
		}
		released++
		m.addLog("Released leftover Colab VM %s", ep)
	}
	return released, len(pending) - released
}

// kickReaper makes sure one background reaper is working through the pending releases:
// runtimes left behind by a host restart or crash, and releases that failed earlier.
func (m *RuntimeManager) kickReaper() {
	if !m.reaping.CompareAndSwap(false, true) {
		return
	}
	m.spawn("release retry", func() {
		defer func() {
			m.reaping.Store(false)
			select {
			case <-m.closed:
				return
			default:
			}
			// Pick up anything that became pending while this run was finishing.
			if m.colab.HasAuth() && len(m.pendingReleases()) > 0 {
				m.kickReaper()
			}
		}()
		backoff := reapBackoffMin
		for m.colab.HasAuth() {
			if _, remaining := m.reapOnce(context.Background()); remaining == 0 {
				return
			}
			select {
			case <-m.closed:
				return
			case <-time.After(backoff):
			}
			if backoff *= 2; backoff > reapBackoffMax {
				backoff = reapBackoffMax
			}
		}
	}, func() { m.reaping.Store(false) })
}

// CleanupOrphans releases owned runtimes still awaiting release, immediately. Runtimes this
// plugin did not start (for example a notebook open in the browser) are never touched.
func (m *RuntimeManager) CleanupOrphans(ctx context.Context) (int, error) {
	if !m.colab.HasAuth() {
		return 0, errors.New("Google Colab OAuth not connected")
	}
	released, remaining := m.reapOnce(ctx)
	if remaining > 0 {
		m.kickReaper()
		return released, fmt.Errorf("%d Colab VM(s) could not be released yet; retrying automatically", remaining)
	}
	return released, nil
}

// Status returns a lightweight snapshot of the plugin state.
// When refresh is true, refreshes CCU balance, active hardware telemetry, and orphan count.
func (m *RuntimeManager) Status(ctx context.Context, refresh bool) StatusSnapshot {
	m.mu.RLock()
	snap := StatusSnapshot{
		Version:      pluginVersion,
		Phase:        m.phase,
		VMRunning:    isVMAlivePhase(m.phase),
		ModelRunning: m.phase == phaseReady,
		Authorized:   m.colab.HasAuth(),
		GPU:          m.assignedGPU,
		Runner:       m.modelSpec.Runner,
		Model:        m.modelSpec.Model,
		Port:         m.modelSpec.Port,
		Modality:     m.modelSpec.Modality,
		Endpoint:     m.endpoint,
		LiveModels:   make([]LiveModel, 0, len(m.liveModels)),
		StartedAt:    formatRFC3339(m.startedAt),
		IdleMinutes:  m.idleMinutes,
		DefaultIdle:  m.cfg.IdleShutdownMinutes,
		OrphanCount:  len(m.pendingReleasesLocked()),
		InFlight:     m.inFlight.Load(),
		NoticeSeq:    m.noticeSeq,
		Notice:       m.noticeMsg,
		UsageVersion: m.usage.Version(),
		GPUs:         gpuCatalog,
		Logs:         m.snapshotLogs(),
	}
	if m.phase == phaseReady {
		snap.LiveModels = append(snap.LiveModels, m.liveModels...)
	}
	if m.hardware != nil {
		hwCopy := *m.hardware
		snap.Hardware = &hwCopy
	}
	tunnel := m.tunnel
	owned := m.ledger.Len()
	phase := m.phase
	vmGen := m.vmGen
	hwStale := m.hwProbedAt.IsZero() || time.Since(m.hwProbedAt) >= 15*time.Second
	m.mu.RUnlock()

	if ts := m.lastActivityUnix.Load(); ts > 0 && (phase == phaseOnline || phase == phaseReady) {
		lastAct := time.Unix(ts, 0)
		snap.LastActivity = formatRFC3339(lastAct)
		if snap.IdleMinutes > 0 {
			rem := int(time.Until(lastAct.Add(time.Duration(snap.IdleMinutes) * time.Minute)).Seconds())
			if rem < 0 {
				rem = 0
			}
			snap.IdleRemainingSec = rem
		}
	}

	if snap.Authorized {
		if ccu, err := m.colab.GetCCUInfo(ctx, refresh); err == nil {
			snap.CCU = ccu
			if ext := ccu.AssignmentsCount - owned; ext > 0 {
				snap.ExternalVMs = ext
			}
		}
	}

	if (refresh || hwStale) && isVMAlivePhase(phase) && tunnel != nil && tunnel.IsAlive() {
		probeCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
		hw, err := tunnel.ProbeHardware(probeCtx)
		cancel()
		if err == nil && hw != nil {
			m.mu.Lock()
			if m.vmGen == vmGen && isVMAlivePhase(m.phase) {
				m.hardware = hw
				m.hwProbedAt = time.Now()
				hwCopy := *hw
				snap.Hardware = &hwCopy
			}
			m.mu.Unlock()
		}
	}

	return snap
}

func (m *RuntimeManager) Shutdown() {
	m.closeOnce.Do(func() { close(m.closed) })
	_ = m.StopVM(context.Background(), "plugin shutdown")
}

// marshalAuthSync serializes AuthSyncSnapshot cleanly for host.auth.save.
func marshalAuthSync(s AuthSyncSnapshot) (json.RawMessage, error) {
	b, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	return json.RawMessage(b), nil
}

// formatElapsed renders a phase duration for the panel log, e.g. "48s" or "3m12s".
func formatElapsed(d time.Duration) string {
	d = d.Round(time.Second)
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
	return fmt.Sprintf("%dm%02ds", int(d.Minutes()), int(d.Seconds())%60)
}
