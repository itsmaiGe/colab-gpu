package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func TestVMSpecAndModelSpecValidationAndSafety(t *testing.T) {
	// Stage 1: VMSpec requires only GPU (no model required to boot).
	vm := VMSpec{GPU: "a100_hm"}
	if err := vm.ValidateAndNormalize("AUTO"); err != nil {
		t.Fatalf("VMSpec validation failed: %v", err)
	}
	if vm.GPU != "A100_HM" {
		t.Fatalf("unexpected normalized GPU: %+v", vm)
	}

	// Stage 2: Valid vLLM ModelSpec
	s := ModelSpec{Runner: "vllm", Model: "Qwen/Qwen3-32B", ExtraArgs: `--max-model-len 65536 --tool-call-parser "hermes"`}
	if err := s.ValidateAndNormalize(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Port != 8000 {
		t.Fatalf("unexpected normalized port: %+v", s)
	}
	script, err := buildRunnerScript(s, "A100")
	if err != nil {
		t.Fatalf("buildRunnerScript failed: %v", err)
	}
	if !strings.Contains(script, "vllm serve 'Qwen/Qwen3-32B'") ||
		!strings.Contains(script, "'--tool-call-parser' 'hermes'") ||
		!strings.Contains(script, "setsid") ||
		!strings.Contains(script, "tr -dc '0-9'") ||
		!strings.Contains(script, "kill -TERM -\"$OLD\"") {
		t.Fatalf("unexpected vllm script:\n%s", script)
	}
	if strings.Contains(script, "--dtype") || !strings.Contains(script, "'--enable-prompt-tokens-details'") {
		t.Fatalf("A100 vllm script: want cache report flag, no --dtype half:\n%s", script)
	}
	sg, err := buildRunnerScript(ModelSpec{Runner: "sglang", Model: "Qwen/Qwen3-8B", Port: 30000}, "L4")
	if err != nil || !strings.Contains(sg, "'--enable-cache-report'") {
		t.Fatalf("sglang script must report cache hits, err=%v\n%s", err, sg)
	}

	// Tesla T4 (SM 7.5) auto-adds --dtype half for vLLM unless user overrides --dtype.
	t4Script, err := buildRunnerScript(ModelSpec{Runner: "vllm", Model: "Qwen/Qwen3-8B", Port: 8000}, "T4")
	if err != nil || !strings.Contains(t4Script, "'--dtype' 'half'") {
		t.Fatalf("expected T4 vllm script to auto-inject --dtype half, got err=%v\n%s", err, t4Script)
	}
	t4Custom, err := buildRunnerScript(ModelSpec{Runner: "vllm", Model: "Qwen/Qwen3-8B", Port: 8000, ExtraArgs: "--dtype float32"}, "T4")
	if err != nil || strings.Contains(t4Custom, "'half'") || !strings.Contains(t4Custom, "'float32'") {
		t.Fatalf("expected explicit --dtype to win on T4, got err=%v\n%s", err, t4Custom)
	}

	// Shell injection attempt in extra_args must be rejected
	bad := ModelSpec{Runner: "vllm", Model: "org/model", ExtraArgs: "--port 8000; rm -rf /"}
	if err := bad.ValidateAndNormalize(); err == nil {
		t.Fatalf("expected injection error for semicolon in extra_args")
	}

	// Ollama defaults port to 11434, installs zstd prerequisite, and fails fast if daemon exits.
	ol := ModelSpec{Runner: "ollama", Model: "gemma3:12b"}
	if err := ol.ValidateAndNormalize(); err != nil {
		t.Fatalf("ollama validation failed: %v", err)
	}
	if ol.Port != 11434 {
		t.Fatalf("expected port 11434 for ollama, got %d", ol.Port)
	}
	olScript, err := buildRunnerScript(ol, "T4")
	if err != nil {
		t.Fatalf("ollama script failed: %v", err)
	}
	if !strings.Contains(olScript, "apt-get install -y -qq zstd") ||
		!strings.Contains(olScript, `kill -0 "$OPID"`) ||
		!strings.Contains(olScript, "OLLAMA_LLM_LIBRARY=cuda_v12") {
		t.Fatalf("ollama T4 script missing zstd, fail-fast, or cuda_v12 guard:\n%s", olScript)
	}
	olA100, err := buildRunnerScript(ol, "A100")
	if err != nil || strings.Contains(olA100, "cuda_v12") {
		t.Fatalf("ollama A100 script must not force cuda_v12, got err=%v\n%s", err, olA100)
	}

	// Custom image generator server
	cu := ModelSpec{Runner: "custom", Command: "python3 flux_server.py", Model: "flux-1-dev", Modality: "image", Port: 7860}
	if err := cu.ValidateAndNormalize(); err != nil {
		t.Fatalf("custom validation failed: %v", err)
	}
	cuScript, err := buildRunnerScript(cu, "A100")
	if err != nil {
		t.Fatalf("custom script failed: %v", err)
	}
	if !strings.Contains(cuScript, "$LAUNCH sh -c 'python3 flux_server.py'") {
		t.Fatalf("unexpected custom script:\n%s", cuScript)
	}
}

type mockTunnel struct {
	mu          sync.Mutex
	port        int
	alive       bool
	closed      bool
	failNextRun bool
	modelID     string
	server      *httptest.Server
	httpClient  *http.Client
	cmds        []string
}

func newMockTunnel(initialModel string) *mockTunnel {
	mt := &mockTunnel{port: 8000, alive: true, modelID: initialModel}
	mt.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/models" {
			mt.mu.Lock()
			mid := mt.modelID
			mt.mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"object":"list","data":[{"id":"` + mid + `"}]}`))
			return
		}
		http.NotFound(w, r)
	}))
	mt.httpClient = &http.Client{
		Transport: roundTripRewrite{base: mt.server.URL, rt: mt.server.Client().Transport},
	}
	return mt
}

func (m *mockTunnel) HTTPClient() *http.Client { return m.httpClient }
func (m *mockTunnel) SetTargetPort(port int) {
	m.mu.Lock()
	m.port = port
	m.mu.Unlock()
}
func (m *mockTunnel) IsAlive() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.alive && !m.closed
}
func (m *mockTunnel) RunCommand(_ context.Context, cmd string, _ func(string)) (string, error) {
	m.mu.Lock()
	m.cmds = append(m.cmds, cmd)
	shouldFail := m.failNextRun && strings.Contains(cmd, "LAUNCH=")
	if shouldFail {
		m.failNextRun = false
	}
	m.mu.Unlock()
	if shouldFail {
		return "", errors.New("simulated OOM on model start")
	}
	return "[colab-gpu] Process started (PID 42)\n", nil
}
func (m *mockTunnel) ProbeHardware(_ context.Context) (*HardwareInfo, error) {
	return &HardwareInfo{DeviceName: "NVIDIA A100-SXM4-80GB", VRAMTotalMB: 81920, VRAMUsedMB: 1024}, nil
}
func (m *mockTunnel) Close() {
	m.mu.Lock()
	m.closed = true
	m.mu.Unlock()
	m.server.Close()
}

func waitForPhase(t *testing.T, m *RuntimeManager, want string) {
	t.Helper()
	deadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		if st := m.Status(context.Background(), false); st.Phase == want {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for phase %q (got %q, notice=%q)", want, m.Status(context.Background(), false).Phase, m.Status(context.Background(), false).Notice)
}

func TestTwoStageLifecycleHotSwitchUnloadAndFailureRecovery(t *testing.T) {
	var assignCalls, unassignCalls atomic.Int32
	var ccuBalance atomic.Int64 // stored as hundredths of CU
	ccuBalance.Store(50000)     // 500.00 CU before start
	colabSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/tun/m/assign" && r.Method == http.MethodGet:
			_, _ = w.Write([]byte(")]}'\n" + `{"token":"xsrf-1"}`))
		case r.URL.Path == "/tun/m/assign" && r.Method == http.MethodPost:
			assignCalls.Add(1)
			_, _ = w.Write([]byte(")]}'\n" + `{"accelerator":"A100","endpoint":"m-s-test123","runtimeProxyInfo":{"url":"https://proxy.example","token":"ptok","tokenExpiresInSeconds":3600}}`))
		case strings.HasPrefix(r.URL.Path, "/tun/m/unassign/") && r.Method == http.MethodGet:
			_, _ = w.Write([]byte(")]}'\n" + `{"token":"xsrf-u"}`))
		case strings.HasPrefix(r.URL.Path, "/tun/m/unassign/") && r.Method == http.MethodPost:
			unassignCalls.Add(1)
			ccuBalance.Store(49655) // 3.45 CU consumed during session
			w.WriteHeader(http.StatusOK)
		case r.URL.Path == "/tun/m/ccu-info":
			bal := float64(ccuBalance.Load()) / 100.0
			raw, _ := json.Marshal(CCUInfo{CurrentBalance: bal, ConsumptionRateHourly: 6.9, AssignmentsCount: 1, EligibleGPUs: []string{"A100", "T4"}})
			_, _ = w.Write(append([]byte(")]}'\n"), raw...))
		default:
			http.NotFound(w, r)
		}
	}))
	defer colabSrv.Close()

	mt := newMockTunnel("Qwen/Qwen3-32B")
	cfg := PluginConfig{StateDir: t.TempDir(), DefaultGPU: "A100", IdleShutdownMinutes: 20}
	m := newRuntimeManager(cfg, func(AuthSyncSnapshot) error { return nil })
	m.colab.colabBaseURL = colabSrv.URL
	m.colab.token = &OAuthToken{AccessToken: "tok", RefreshToken: "ref", ExpiresIn: 3600, ObtainedAt: float64(time.Now().Unix())}
	m.dialTunnelFn = func(_ context.Context, _, _ string, port int) (remoteRuntime, error) {
		mt.SetTargetPort(port)
		return mt, nil
	}

	// Stage 1: Start VM WITHOUT specifying any model -> reaches phaseOnline with hardware probed and 0 CPA models.
	if err := m.StartVM(VMSpec{GPU: "A100"}); err != nil {
		t.Fatalf("StartVM failed: %v", err)
	}
	waitForPhase(t, m, phaseOnline)
	st := m.Status(context.Background(), false)
	if !st.VMRunning || st.ModelRunning || st.Hardware == nil || st.Hardware.VRAMTotalMB != 81920 {
		t.Fatalf("unexpected online state: %+v", st)
	}
	if models := m.LiveModels(); len(models) != 0 {
		t.Fatalf("expected 0 CPA models when VM online without model, got %+v", models)
	}
	if assignCalls.Load() != 1 || unassignCalls.Load() != 0 {
		t.Fatalf("unexpected assign/unassign counts: %d/%d", assignCalls.Load(), unassignCalls.Load())
	}

	// Stage 2a: Load first model (vLLM on port 8000) -> reaches phaseReady with colab/Qwen/Qwen3-32B.
	if err := m.StartModel(ModelSpec{Runner: "vllm", Model: "Qwen/Qwen3-32B"}); err != nil {
		t.Fatalf("StartModel vllm failed: %v", err)
	}
	waitForPhase(t, m, phaseReady)
	if models := m.LiveModels(); len(models) != 1 || models[0].PublicID != "colab/Qwen/Qwen3-32B" {
		t.Fatalf("unexpected live models after vllm load: %+v", models)
	}

	// Stage 2b: Hot-switch to Ollama on port 11434 WITHOUT destroying or reallocating the GPU VM!
	mt.mu.Lock()
	mt.modelID = "gemma3:27b"
	mt.mu.Unlock()
	if err := m.StartModel(ModelSpec{Runner: "ollama", Model: "gemma3:27b"}); err != nil {
		t.Fatalf("hot-switch StartModel ollama failed: %v", err)
	}
	waitForPhase(t, m, phaseReady)
	mt.mu.Lock()
	gotPort := mt.port
	mt.mu.Unlock()
	if gotPort != 11434 {
		t.Fatalf("expected SSH tunnel target port to switch to 11434, got %d", gotPort)
	}
	if models := m.LiveModels(); len(models) != 1 || models[0].PublicID != "colab/gemma3:27b" {
		t.Fatalf("unexpected live models after hot-switch: %+v", models)
	}
	if assignCalls.Load() != 1 || unassignCalls.Load() != 0 {
		t.Fatalf("hot-switch must keep the same Colab VM alive! assign=%d unassign=%d", assignCalls.Load(), unassignCalls.Load())
	}

	// Stage 2c: Model load failure keeps GPU VM online (returns to phaseOnline with error, 0 CPA models).
	mt.mu.Lock()
	mt.failNextRun = true
	mt.mu.Unlock()
	if err := m.StartModel(ModelSpec{Runner: "vllm", Model: "too-big/model"}); err != nil {
		t.Fatalf("StartModel should start async: %v", err)
	}
	waitForPhase(t, m, phaseOnline)
	st = m.Status(context.Background(), false)
	if !st.VMRunning || st.ModelRunning || st.NoticeSeq == 0 || !strings.Contains(st.Notice, "simulated OOM") {
		t.Fatalf("expected VM kept online with transient notice, got %+v", st)
	}
	if unassignCalls.Load() != 0 {
		t.Fatalf("model failure must NOT destroy Colab VM; unassign=%d", unassignCalls.Load())
	}

	// Stage 2d: Reload succeeds, then StopModel unloads cleanly while keeping GPU VM online.
	mt.mu.Lock()
	mt.modelID = "Qwen/Qwen3-8B"
	mt.mu.Unlock()
	if err := m.StartModel(ModelSpec{Runner: "vllm", Model: "Qwen/Qwen3-8B"}); err != nil {
		t.Fatalf("reload StartModel failed: %v", err)
	}
	waitForPhase(t, m, phaseReady)
	if err := m.StopModel(context.Background()); err != nil {
		t.Fatalf("StopModel failed: %v", err)
	}
	if st := m.Status(context.Background(), false); st.Phase != phaseOnline || !st.VMRunning || len(m.LiveModels()) != 0 {
		t.Fatalf("StopModel should return to phaseOnline with 0 CPA models: %+v", st)
	}
	if unassignCalls.Load() != 0 {
		t.Fatalf("StopModel must keep Colab VM alive; unassign=%d", unassignCalls.Load())
	}

	// Final: StopVM destroys the Colab VM, records usage history (including all 3 hot-switched models & real CU delta), and returns to phaseIdle.
	if err := m.StopVM(context.Background(), "test done"); err != nil {
		t.Fatalf("StopVM failed: %v", err)
	}
	if st := m.Status(context.Background(), false); st.Phase != phaseIdle || st.VMRunning || unassignCalls.Load() != 1 {
		t.Fatalf("StopVM did not cleanly release VM: %+v unassign=%d", st, unassignCalls.Load())
	}

	rep := m.UsageReport(14, 0, false, SessionFilter{})
	if rep.SessionCount != 1 || len(rep.Sessions) != 1 || rep.TodayCU != 3.45 {
		t.Fatalf("expected 1 recorded session with 3.45 CU, got %+v", rep)
	}
	sess := rep.Sessions[0]
	if sess.GPU != "A100" || sess.DeviceName != "NVIDIA A100-SXM4-80GB" || sess.Estimated {
		t.Fatalf("unexpected recorded session metadata: %+v", sess)
	}
	if strings.Join(sess.Models, ",") != "Qwen/Qwen3-32B,gemma3:27b,Qwen/Qwen3-8B" {
		t.Fatalf("expected all 3 hot-switched models recorded, got %+v", sess.Models)
	}
	// Verify atomic persistence to usage_history.json survives reload.
	reloaded := newUsageStore(cfg.StateDir).Report(14, time.Now(), SessionFilter{})
	if reloaded.SessionCount != 1 || reloaded.Sessions[0].CUUsed != 3.45 {
		t.Fatalf("persisted usage history failed reload check: %+v", reloaded)
	}
}

func TestVMAllocFailureReturnsIdleWithTransientNotice(t *testing.T) {
	colabSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/tun/m/ccu-info":
			_, _ = w.Write([]byte(")]}'\n" + `{"currentBalance":1200,"consumptionRateHourly":0,"assignmentsCount":0,"eligibleGpus":["G4","A100","H100"]}`))
		case r.URL.Path == "/tun/m/assign" && r.Method == http.MethodGet:
			_, _ = w.Write([]byte(")]}'\n" + `{"token":"xsrf-503"}`))
		case r.URL.Path == "/tun/m/assign" && r.Method == http.MethodPost:
			w.WriteHeader(http.StatusServiceUnavailable)
		default:
			http.NotFound(w, r)
		}
	}))
	defer colabSrv.Close()

	cfg := PluginConfig{StateDir: t.TempDir(), DefaultGPU: "AUTO", IdleShutdownMinutes: 20}
	m := newRuntimeManager(cfg, nil)
	m.colab.colabBaseURL = colabSrv.URL
	m.colab.token = &OAuthToken{AccessToken: "tok", RefreshToken: "ref", ExpiresIn: 3600, ObtainedAt: float64(time.Now().Unix())}

	if err := m.StartVM(VMSpec{GPU: "AUTO"}); err != nil {
		t.Fatalf("StartVM failed: %v", err)
	}
	waitForPhase(t, m, phaseIdle)
	st := m.Status(context.Background(), false)
	if st.Phase != phaseIdle || st.NoticeSeq != 1 || !strings.Contains(st.Notice, "G4 → A100_HM → A100 → H100") {
		t.Fatalf("expected clean return to phaseIdle with transient notice, got %+v", st)
	}
}

func TestUsageStoreDailyDotPlotAggregation(t *testing.T) {
	store := newUsageStore(t.TempDir())
	now := time.Date(2026, 12, 3, 15, 0, 0, 0, time.UTC)

	_ = store.Record(UsageSession{StartedAt: now.AddDate(0, 0, -5).Format(time.RFC3339), EndedAt: now.AddDate(0, 0, -5).Add(time.Hour).Format(time.RFC3339), DurationSec: 3600, GPU: "L4", Models: []string{"m-old"}, CUUsed: 4.8})
	_ = store.Record(UsageSession{StartedAt: now.AddDate(0, 0, -1).Format(time.RFC3339), EndedAt: now.AddDate(0, 0, -1).Add(30 * time.Minute).Format(time.RFC3339), DurationSec: 1800, GPU: "A100", Models: []string{"m-yest"}, CUUsed: 3.45})
	_ = store.Record(UsageSession{StartedAt: now.Add(-2 * time.Hour).Format(time.RFC3339), EndedAt: now.Add(-1 * time.Hour).Format(time.RFC3339), DurationSec: 3600, GPU: "G4", Models: []string{"m-today-1"}, CUUsed: 7.0})
	_ = store.Record(UsageSession{StartedAt: now.Add(-30 * time.Minute).Format(time.RFC3339), EndedAt: now.Format(time.RFC3339), DurationSec: 1800, GPU: "H100", Models: []string{"m-today-2"}, CUUsed: 5.85})

	rep := store.Report(7, now, SessionFilter{})
	if len(rep.Daily) != 7 {
		t.Fatalf("expected 7 daily buckets, got %d", len(rep.Daily))
	}
	if rep.TodayCU != 12.85 || rep.RangeCU != 21.1 || rep.SessionCount != 4 {
		t.Fatalf("unexpected usage totals: %+v", rep)
	}
	todayBucket := rep.Daily[6]
	if todayBucket.Date != "2026-12-03" || todayBucket.CU != 12.85 || todayBucket.Sessions != 2 {
		t.Fatalf("unexpected today bucket: %+v", todayBucket)
	}
	// Verify full-year Sunday-aligned 53-week GitHub-style activity heatmap window (365..371 days).
	yearRep := store.Report(365, now, SessionFilter{})
	if len(yearRep.Daily) < 365 || len(yearRep.Daily) > 371 || yearRep.RangeCU != 21.1 {
		t.Fatalf("expected Sunday-aligned 53-week buckets (365..371) with RangeCU=21.1, got len=%d range=%v", len(yearRep.Daily), yearRep.RangeCU)
	}
	if firstDay, err := time.Parse("2006-01-02", yearRep.Daily[0].Date); err != nil || firstDay.Weekday() != time.Sunday {
		t.Fatalf("expected full-year heatmap to start on Sunday for clean left edge, got %q err=%v", yearRep.Daily[0].Date, err)
	}
}

// The session list is paged by whole days that have sessions, and can be narrowed to one day.
func TestUsageSessionPagesAndDayFilter(t *testing.T) {
	store := newUsageStore(t.TempDir())
	now := time.Date(2026, 12, 3, 15, 0, 0, 0, time.UTC)
	// 10 days with sessions (every other day, oldest first so Record keeps newest first); 2 on the newest day.
	for i := 18; i >= 0; i -= 2 {
		_ = store.Record(UsageSession{StartedAt: now.AddDate(0, 0, -i).Format(time.RFC3339), GPU: "T4", CUUsed: 1})
	}
	_ = store.Record(UsageSession{StartedAt: now.Add(time.Hour).Format(time.RFC3339), GPU: "L4", CUUsed: 2})

	first := store.Report(365, now, SessionFilter{})
	if len(first.Sessions) != 8 || first.Sessions[0].GPU != "L4" || first.Older != "2026-11-21" {
		t.Fatalf("first page should hold the 7 newest days (8 sessions), got %d older=%q", len(first.Sessions), first.Older)
	}
	rest := store.Report(365, now, SessionFilter{Before: first.Older})
	if len(rest.Sessions) != 3 || rest.Older != "" || rest.Sessions[0].StartedAt != "2026-11-19T15:00:00Z" {
		t.Fatalf("second page should hold the remaining 3 days, got %+v older=%q", rest.Sessions, rest.Older)
	}
	if rest.TotalCU != first.TotalCU || len(rest.Daily) != len(first.Daily) {
		t.Fatalf("paging must not change totals or the heatmap")
	}
	day := store.Report(365, now, SessionFilter{Date: "2026-12-03"})
	if len(day.Sessions) != 2 || day.Older != "" {
		t.Fatalf("day filter should return both sessions of 2026-12-03, got %d", len(day.Sessions))
	}

	// Malformed dates are ignored rather than emptying the list.
	m := newRuntimeManager(PluginConfig{StateDir: t.TempDir()}, nil)
	_ = m.usage.Record(UsageSession{StartedAt: time.Now().Format(time.RFC3339), GPU: "T4", CUUsed: 1})
	resp := handleManagementRequest(context.Background(), m, rpcManagementRequest{
		Method: http.MethodGet, Path: "/v0/management/colab/usage",
		Query: url.Values{"date": {"12/03"}, "before": {"x"}},
	})
	var rep UsageReport
	if err := json.Unmarshal(resp.Body, &rep); err != nil || len(rep.Sessions) != 1 {
		t.Fatalf("malformed date/before must be ignored, got %s err=%v", resp.Body, err)
	}
}

func TestDynamicModelsZeroWhenStoppedOrOnline(t *testing.T) {
	var syncMu sync.Mutex
	var snapshots []AuthSyncSnapshot

	cfg := PluginConfig{StateDir: t.TempDir(), DefaultGPU: "AUTO", IdleShutdownMinutes: 20}
	m := newRuntimeManager(cfg, func(s AuthSyncSnapshot) error {
		syncMu.Lock()
		snapshots = append(snapshots, s)
		syncMu.Unlock()
		return nil
	})

	if len(handleModelStatic().Models) != 0 {
		t.Fatalf("StaticModels must be empty")
	}

	// Stopped & Online (no model loaded): ModelsForAuth must return 0 models.
	for _, ph := range []string{phaseIdle, phaseOnline, phaseLoadingModel} {
		m.mu.Lock()
		m.phase = ph
		m.liveModels = []LiveModel{{PublicID: "colab/stale", UpstreamID: "stale", Type: modelTypeOpenAI}}
		m.mu.Unlock()
		res, err := handleModelForAuth(m, nil)
		if err != nil || len(res.Models) != 0 {
			t.Fatalf("expected 0 models in phase %s, got %d err=%v", ph, len(res.Models), err)
		}
	}

	// Ready -> returns live chat + image models; StopVM clears them.
	m.mu.Lock()
	m.phase = phaseReady
	m.assignedGPU = "A100"
	m.liveModels = []LiveModel{
		{PublicID: "colab/Qwen/Qwen3-32B", UpstreamID: "Qwen/Qwen3-32B", Type: modelTypeOpenAI},
		{PublicID: "colab/flux-1-dev", UpstreamID: "flux-1-dev", Type: modelTypeOpenAIImage},
	}
	m.mu.Unlock()
	m.SyncHostAuth()

	res, err := handleModelForAuth(m, nil)
	if err != nil || len(res.Models) != 2 || res.Models[1].Type != modelTypeOpenAIImage {
		t.Fatalf("unexpected ready models: %+v err=%v", res.Models, err)
	}

	if err := m.StopVM(context.Background(), "test"); err != nil {
		t.Fatalf("StopVM: %v", err)
	}
	res, _ = handleModelForAuth(m, nil)
	if len(res.Models) != 0 {
		t.Fatalf("expected 0 models after StopVM, got %d", len(res.Models))
	}
	syncMu.Lock()
	defer syncMu.Unlock()
	if len(snapshots) < 2 || !snapshots[0].Active || snapshots[len(snapshots)-1].Active {
		t.Fatalf("unexpected auth sync transitions: %+v", snapshots)
	}
}

func TestDiscoverModelsAndNoDoublePrefix(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/models" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"object":"list","data":[{"id":"Qwen/Qwen3-32B"},{"id":"colab/already-prefixed"}]}`))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	client := &http.Client{
		Transport: roundTripRewrite{base: srv.URL, rt: srv.Client().Transport},
	}
	models, ok := DiscoverModels(context.Background(), client, runnerVLLM, "", "chat")
	if !ok || len(models) != 2 {
		t.Fatalf("expected 2 discovered models, got ok=%v models=%+v", ok, models)
	}
	if models[0].PublicID != "colab/Qwen/Qwen3-32B" || models[1].PublicID != "colab/already-prefixed" {
		t.Fatalf("unexpected models: %+v", models)
	}

	// /health returning 404 must NEVER be treated as ready, and standard runners must require /v1/models.
	var healthCode atomic.Int32
	healthCode.Store(http.StatusNotFound)
	healthSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" {
			w.WriteHeader(int(healthCode.Load()))
			return
		}
		http.NotFound(w, r)
	}))
	defer healthSrv.Close()
	hClient := &http.Client{Transport: roundTripRewrite{base: healthSrv.URL, rt: healthSrv.Client().Transport}}

	if _, ok := DiscoverModels(context.Background(), hClient, runnerCustom, "my-model", "chat"); ok {
		t.Fatalf("custom runner must reject HTTP 404 on /health")
	}
	healthCode.Store(http.StatusOK)
	if _, ok := DiscoverModels(context.Background(), hClient, runnerVLLM, "my-model", "chat"); ok {
		t.Fatalf("vllm runner must NOT mark ready from /health alone before /v1/models responds")
	}
	if ms, ok := DiscoverModels(context.Background(), hClient, runnerCustom, "my-model", "chat"); !ok || len(ms) != 1 || ms[0].PublicID != "colab/my-model" {
		t.Fatalf("custom runner should accept HTTP 200 on /health, got ok=%v models=%+v", ok, ms)
	}
}

func TestExecutorMultimodalRoutingAndRewrite(t *testing.T) {
	cfg := PluginConfig{StateDir: t.TempDir(), DefaultGPU: "AUTO"}
	m := newRuntimeManager(cfg, nil)
	m.mu.Lock()
	m.phase = phaseReady
	m.liveModels = []LiveModel{
		{PublicID: "colab/demo-llm", UpstreamID: "demo-llm", Type: modelTypeOpenAI},
		{PublicID: "colab/flux-1", UpstreamID: "flux-1", Type: modelTypeOpenAIImage},
	}
	m.mu.Unlock()

	path, body, _, lm, err := resolveUpstreamTarget(m, rpcExecutorRequest{
		Model:   "colab/demo-llm",
		Format:  "openai",
		Stream:  false,
		Payload: []byte(`{"model":"colab/demo-llm","stream":true,"messages":[{"role":"user","content":"hi"}]}`),
	})
	if err != nil || path != "/v1/chat/completions" || lm.UpstreamID != "demo-llm" ||
		!strings.Contains(string(body), `"model":"demo-llm"`) || !strings.Contains(string(body), `"stream":false`) {
		t.Fatalf("chat route mismatch: path=%s body=%s lm=%+v err=%v", path, string(body), lm, err)
	}

	if strings.Contains(string(body), "stream_options") {
		t.Fatalf("non-stream chat must not carry stream_options: %s", body)
	}
	// Streams always ask the engine for a final usage chunk, keeping the client's other options.
	if got := string(rewriteJSONModel([]byte(`{"model":"x","stream_options":{"continuous_usage_stats":true}}`), "demo-llm", true, true)); !strings.Contains(got, `"stream_options":{"continuous_usage_stats":true,"include_usage":true}`) {
		t.Fatalf("stream must request usage: %s", got)
	}

	// Image generation prompt containing literal "image" must NOT misroute to /v1/images/edits,
	// and must NEVER have "stream" injected.
	path, body, _, lm, err = resolveUpstreamTarget(m, rpcExecutorRequest{
		Model:   "colab/flux-1",
		Format:  "openai-image",
		Stream:  false,
		Payload: []byte(`{"model":"colab/flux-1","prompt":"draw an \"image\" frame"}`),
	})
	if err != nil || path != "/v1/images/generations" || lm.UpstreamID != "flux-1" ||
		!strings.Contains(string(body), `"model":"flux-1"`) || strings.Contains(string(body), `"stream"`) {
		t.Fatalf("image route mismatch: path=%s body=%s lm=%+v err=%v", path, string(body), lm, err)
	}

	path, _, _, _, err = resolveUpstreamTarget(m, rpcExecutorRequest{
		Model:   "colab/flux-1",
		Format:  "openai-image",
		Payload: []byte(`{"model":"colab/flux-1","image":"base64data","prompt":"edit"}`),
	})
	if err != nil || path != "/v1/images/edits" {
		t.Fatalf("image edit route mismatch: path=%s err=%v", path, err)
	}
}

func TestExecuteStreamAsyncDoesNotDeadlockOnBoundedBridge(t *testing.T) {
	// Simulate an upstream SSE server producing 50 events (> CPA's 16-chunk streamBridge buffer).
	const totalEvents = 50
	sseSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)
		for i := 0; i < totalEvents; i++ {
			_, _ = w.Write([]byte("data: {\"id\":\"c\",\"choices\":[{\"delta\":{\"content\":\"tok\"}}]}\n\n"))
			if flusher != nil {
				flusher.Flush()
			}
		}
		_, _ = w.Write([]byte("data: [DONE]\n\n"))
		if flusher != nil {
			flusher.Flush()
		}
	}))
	defer sseSrv.Close()

	// Simulate CPA's bounded 16-chunk streamBridge: NOBODY reads bridgeCh until executeStream returns!
	bridgeCh := make(chan []byte, 16)
	closedCh := make(chan string, 1)
	origEmit, origClose := streamEmitFn, streamCloseFn
	defer func() {
		streamEmitFn, streamCloseFn = origEmit, origClose
	}()
	streamEmitFn = func(req rpcHostStreamEmitRequest) error {
		bridgeCh <- req.Payload
		return nil
	}
	streamCloseFn = func(req rpcHostStreamCloseRequest) {
		close(bridgeCh)
		closedCh <- req.Error
	}

	mt := newMockTunnel("gemma3:1b")
	defer mt.Close()
	mt.httpClient = &http.Client{Transport: roundTripRewrite{base: sseSrv.URL, rt: sseSrv.Client().Transport}}

	m := newRuntimeManager(PluginConfig{StateDir: t.TempDir()}, nil)
	m.mu.Lock()
	m.phase = phaseReady
	m.tunnel = mt
	m.liveModels = []LiveModel{{PublicID: "colab/gemma3:1b", UpstreamID: "gemma3:1b", Type: modelTypeOpenAI}}
	m.mu.Unlock()

	// executeStream MUST return immediately before bridgeCh is drained (otherwise >16 chunks deadlocks!).
	doneCall := make(chan struct{})
	var rpcErr *rpcError
	go func() {
		_, rpcErr = executeStream(context.Background(), m, rpcExecutorRequest{
			Model:    "colab/gemma3:1b",
			Format:   "openai",
			Stream:   true,
			StreamID: "stream-1",
			Payload:  []byte(`{"model":"colab/gemma3:1b","messages":[{"role":"user","content":"hi"}]}`),
		})
		close(doneCall)
	}()

	select {
	case <-doneCall:
	case <-time.After(2 * time.Second):
		t.Fatal("executeStream deadlocked on bounded 16-chunk bridge before returning!")
	}
	if rpcErr != nil {
		t.Fatalf("executeStream failed: %+v", rpcErr)
	}

	// Now drain bridgeCh just like CPA's ExecuteStream does AFTER callPlugin returns.
	received := 0
	for chunk := range bridgeCh {
		if len(chunk) > 0 {
			received++
		}
	}
	if closeErr := <-closedCh; closeErr != "" {
		t.Fatalf("unexpected stream close error: %s", closeErr)
	}
	if received != totalEvents+1 {
		t.Fatalf("expected %d SSE events (+[DONE]), got %d", totalEvents+1, received)
	}
	if m.inFlight.Load() != 0 {
		t.Fatalf("expected in_flight=0 after async stream completes, got %d", m.inFlight.Load())
	}
}

func TestLogSanitizerCollapsesProgressSpam(t *testing.T) {
	m := newRuntimeManager(PluginConfig{StateDir: t.TempDir()}, nil)
	m.addLog("%s", "Installing Ollama...")
	m.addLog("%s", "##########################################       62.4%")
	m.addLog("%s", "######################################################################## 100.0%")
	m.addLog("%s", "Pulling model...")
	m.addLog("%s", "\x1b[?25lpulling abc: 10% ▕█         ▏\rpulling abc: 50% ▕█████     ▏")
	m.addLog("%s", "pulling abc: 99% ▕██████████▏")
	m.addLog("%s", "Model ready")
	logs := m.snapshotLogs()
	if len(logs) != 5 {
		t.Fatalf("expected consecutive curl & ollama progress bars collapsed to 1 line each (5 total), got %d: %+v", len(logs), logs)
	}
	if !strings.Contains(logs[1], "100.0%") || !strings.Contains(logs[3], "99%") || strings.Contains(logs[3], "\x1b") {
		t.Fatalf("expected clean latest progress lines without ANSI escapes: %+v", logs)
	}
}

func TestQuotaProviderMetricsWithoutPlanField(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/tun/m/ccu-info" {
			_, _ = w.Write([]byte(")]}'\n" + `{"currentBalance":1201.12,"consumptionRateHourly":0.0,"assignmentsCount":0,"eligibleGpus":["H100","G4","A100"]}`))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	cfg := PluginConfig{StateDir: t.TempDir(), DefaultGPU: "AUTO"}
	m := newRuntimeManager(cfg, nil)
	m.colab.colabBaseURL = srv.URL
	m.colab.token = &OAuthToken{AccessToken: "tok", RefreshToken: "ref", ExpiresIn: 3600, ObtainedAt: float64(time.Now().Unix())}

	q, err := handleQuotaFetch(context.Background(), m)
	if err != nil {
		t.Fatalf("quota fetch: %v", err)
	}
	if len(q.Summary) != 3 || q.Summary[0].Value != 1201.12 {
		t.Fatalf("expected real CU metrics in Summary, got %+v", q.Summary)
	}
	raw, _ := json.Marshal(q)
	if strings.Contains(string(raw), `"subscription"`) {
		t.Fatalf("quota response must omit subscription/plan field: %s", string(raw))
	}
}

func TestAssignShapeParamsAndHTMLErrorFormatting(t *testing.T) {
	var seenQueries []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/tun/m/assign" {
			q := r.URL.Query()
			seenQueries = append(seenQueries, r.Method+":"+q.Get("accelerator")+":"+q.Get("shape"))
			if q.Get("shape") == "hm" && (q.Get("accelerator") == "G4" || q.Get("accelerator") == "H100" || q.Get("accelerator") == "L4") {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte("<!DOCTYPE html><html><head><title>Error 400 (Bad Request)!!1</title></head></html>"))
				return
			}
			if r.Method == http.MethodGet {
				_, _ = w.Write([]byte(")]}'\n" + `{"token":"xsrf-ok"}`))
				return
			}
			_, _ = w.Write([]byte(")]}'\n" + `{"accelerator":"` + q.Get("accelerator") + `","endpoint":"ep-1","runtimeProxyInfo":{"url":"https://p.example","token":"tok","tokenExpiresInSeconds":3600}}`))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	c := newColabClient(t.TempDir())
	c.colabBaseURL = srv.URL
	c.token = &OAuthToken{AccessToken: "tok", RefreshToken: "ref", ExpiresIn: 3600, ObtainedAt: float64(time.Now().Unix())}

	// Single-shape GPUs (G4, H100, L4) must NEVER pass shape=hm; A100_HM MUST pass shape=hm.
	for _, id := range []string{"G4", "A100_HM", "A100", "H100", "L4", "T4", "CPU"} {
		spec, ok := lookupGPUSpec(id)
		if !ok {
			t.Fatalf("missing gpu spec %s", id)
		}
		if _, err := c.Assign(context.Background(), spec); err != nil {
			t.Fatalf("Assign(%s) failed unexpectedly: %v", id, err)
		}
	}
	wantSubstrings := []string{"GET:G4:", "GET:H100:", "GET:L4:", "GET:A100:hm", "GET:A100:", "GET:T4:", "GET::"}
	joined := strings.Join(seenQueries, "|")
	for _, w := range wantSubstrings {
		if !strings.Contains(joined, w) {
			t.Fatalf("expected query %q in %s", w, joined)
		}
	}

	// HTML error pages must be cleanly extracted to title text instead of raw markup.
	cleaned := cleanErrorBody([]byte("<!DOCTYPE html><html lang=en><head><title>Error 400 (Bad Request)!!1</title></head></html>"), 180)
	if cleaned != "Error 400 (Bad Request)!!1" {
		t.Fatalf("unexpected cleaned HTML error: %q", cleaned)
	}
}

func TestAuthParseAndSidebarVsAuthIcons(t *testing.T) {
	// Metadata.Logo carries the official Google Colab SVG for CPA sidebar & Plugins list.
	reg := buildRegistration()
	if reg.Metadata.Logo != colabLogoDataURI {
		t.Fatalf("Metadata.Logo must carry colabLogoDataURI, got %q", reg.Metadata.Logo)
	}
	// AuthProvider entry logo MUST carry the official colored Google Colab SVG for Auth Files / OAuth / Quota.
	authID := handleAuthIdentifier()
	if len(authID.Entries) != 1 || authID.Entries[0].Logo != colabLogoDataURI {
		t.Fatalf("missing colored AuthProvider entry logo: %+v", authID)
	}

	// AuthParse sets empty Prefix (prevents colab/colab/ duplication).
	rawAuth, _ := json.Marshal(AuthSyncSnapshot{Type: "colab", Label: "Google Colab GPU", Active: false})
	parseReq, _ := json.Marshal(rpcAuthParseRequest{Provider: "colab", FileName: authFileName, RawJSON: rawAuth})
	parsed, err := handleAuthParse(parseReq)
	if err != nil || !parsed.Handled || parsed.Auth.Prefix != "" || parsed.Auth.Provider != "colab" {
		t.Fatalf("unexpected auth parse result: %+v err=%v", parsed, err)
	}
}

func TestPanelSecurityAndCPANativeIntegration(t *testing.T) {
	for _, required := range []string{
		"adoptCPAHost",
		"--colab-top-offset",
		// Every fold uses the one CPA-style collapsible (chevron on the right, no counters).
		`<details id="advDetails" class="colab-collapsible"`,
		`<details id="logsCard" class="card colab-collapsible`,
		`class="colab-sessions"`,
		// Session history is paged by day and can be narrowed by clicking a heatmap day.
		"colab-session-day",
		`id="btnUsageOlder"`,
		"selectUsageDate",
		"&before=",
		"&date=",
		".colab-modal",
		"width: 520px",
		"colab-dropdown-chevron",
		"status-badge",
		"empty-state",
		"colab/vm/start",
		"colab/vm/stop",
		"colab/model/start",
		"colab/model/stop",
		"colab/usage",
		"renderUsageHeatmap",
		"usageSessions",
		"notice_seq",
		// Reuses the CPA login ("Remember password") so another browser needs no second key.
		"'cli-proxy-auth'",
		"cli-proxy-api-webui::secure-storage",
		"enc::v2::",
		"rejectedKeys",
	} {
		if !strings.Contains(panelHTML, required) {
			t.Fatalf("panel HTML missing required integration token %q", required)
		}
	}
	if strings.Contains(panelHTML, "<select") {
		t.Fatalf("panel HTML must not use native <select> elements")
	}
	for _, forbidden := range []string{"qwen3.5-35b-a3b", "cpu-selftest", "profileSelect", "profileModal", "globalError", "btnRefresh", "jackpot", "holo", "btnPreviewCard", "topTierGPUName", "usageDetailsCount", "logsCount", "colab-details", "▸", colabOAuthClientSecret} {
		if strings.Contains(strings.ToLower(panelHTML), strings.ToLower(forbidden)) {
			t.Fatalf("panel HTML must not contain %q", forbidden)
		}
	}
}

func TestOAuthToken401SingleflightAutoRefresh(t *testing.T) {
	var refreshCalls atomic.Int32
	oauthSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		refreshCalls.Add(1)
		time.Sleep(40 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"fresh-tok","expires_in":3600}`))
	}))
	defer oauthSrv.Close()

	colabSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer fresh-tok" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"expired"}`))
			return
		}
		_, _ = w.Write([]byte(")]}'\n" + `{"currentBalance":500,"consumptionRateHourly":0,"assignmentsCount":0}`))
	}))
	defer colabSrv.Close()

	c := newColabClient(t.TempDir())
	c.oauthBaseURL = oauthSrv.URL
	c.colabBaseURL = colabSrv.URL
	c.token = &OAuthToken{AccessToken: "revoked-tok", RefreshToken: "ref-1", ExpiresIn: 3600, ObtainedAt: float64(time.Now().Unix())}

	// 5 concurrent callers hitting HTTP 401 should coalesce into exactly ONE OAuth refresh.
	var wg sync.WaitGroup
	errs := make(chan error, 5)
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ccu, err := c.GetCCUInfo(context.Background(), true)
			if err != nil {
				errs <- err
				return
			}
			if ccu.CurrentBalance != 500 {
				errs <- errors.New("unexpected balance")
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent 401 retry failed: %v", err)
	}
	if got := refreshCalls.Load(); got != 1 {
		t.Fatalf("expected exactly 1 singleflight refresh call, got %d", got)
	}
}

func TestMidCancelAssignReconciliationPreventsOrphanVM(t *testing.T) {
	postEntered := make(chan struct{})
	var unassignCalls atomic.Int32
	var provisioned atomic.Bool

	colabSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/tun/m/ccu-info":
			_, _ = w.Write([]byte(")]}'\n" + `{"currentBalance":500,"assignmentsCount":0}`))
		case r.URL.Path == "/tun/m/assign" && r.Method == http.MethodGet:
			if provisioned.Load() {
				// Independent reconciliation GET discovers VM Google finished provisioning!
				_, _ = w.Write([]byte(")]}'\n" + `{"accelerator":"T4","endpoint":"ep-orphan-caught","runtimeProxyInfo":{"url":"https://p.example","token":"ptok","tokenExpiresInSeconds":3600}}`))
				return
			}
			_, _ = w.Write([]byte(")]}'\n" + `{"token":"xsrf-1"}`))
		case r.URL.Path == "/tun/m/assign" && r.Method == http.MethodPost:
			provisioned.Store(true)
			close(postEntered)
			// Block until client cancels context mid-POST.
			<-r.Context().Done()
		case r.URL.Path == "/tun/m/unassign/ep-orphan-caught" && r.Method == http.MethodGet:
			_, _ = w.Write([]byte(")]}'\n" + `{"token":"xsrf-u"}`))
		case r.URL.Path == "/tun/m/unassign/ep-orphan-caught" && r.Method == http.MethodPost:
			unassignCalls.Add(1)
			w.WriteHeader(http.StatusOK)
		default:
			http.NotFound(w, r)
		}
	}))
	defer colabSrv.Close()

	m := newRuntimeManager(PluginConfig{StateDir: t.TempDir(), DefaultGPU: "T4"}, nil)
	m.colab.colabBaseURL = colabSrv.URL
	m.colab.token = &OAuthToken{AccessToken: "tok", RefreshToken: "ref", ExpiresIn: 3600, ObtainedAt: float64(time.Now().Unix())}

	if err := m.StartVM(VMSpec{GPU: "T4"}); err != nil {
		t.Fatalf("StartVM failed: %v", err)
	}
	<-postEntered
	// User clicks Cancel while POST /tun/m/assign is in flight.
	if err := m.StopVM(context.Background(), "manual cancel"); err != nil {
		t.Fatalf("StopVM failed: %v", err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if unassignCalls.Load() == 1 {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if unassignCalls.Load() != 1 {
		t.Fatalf("expected reconciliation to discover and unassign mid-cancel VM once, got %d", unassignCalls.Load())
	}
	if st := m.Status(context.Background(), false); st.Phase != phaseIdle {
		t.Fatalf("expected phaseIdle after mid-cancel cleanup, got %s", st.Phase)
	}
}

func TestExecuteStreamCancelsUpstreamOnClientDisconnect(t *testing.T) {
	upstreamCanceled := make(chan struct{})
	sseSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)
		for i := 0; i < 100; i++ {
			select {
			case <-r.Context().Done():
				close(upstreamCanceled)
				return
			default:
			}
			_, _ = w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"x\"}}]}\n\n"))
			if flusher != nil {
				flusher.Flush()
			}
			time.Sleep(15 * time.Millisecond)
		}
	}))
	defer sseSrv.Close()

	var emitCount atomic.Int32
	closedCh := make(chan struct{}, 1)
	origEmit, origClose := streamEmitFn, streamCloseFn
	defer func() { streamEmitFn, streamCloseFn = origEmit, origClose }()
	streamEmitFn = func(req rpcHostStreamEmitRequest) error {
		if emitCount.Add(1) >= 2 {
			return errors.New("stream 1 is not open")
		}
		return nil
	}
	streamCloseFn = func(req rpcHostStreamCloseRequest) {
		select {
		case closedCh <- struct{}{}:
		default:
		}
	}

	mt := newMockTunnel("gemma3:1b")
	defer mt.Close()
	mt.httpClient = &http.Client{Transport: roundTripRewrite{base: sseSrv.URL, rt: sseSrv.Client().Transport}}

	m := newRuntimeManager(PluginConfig{StateDir: t.TempDir()}, nil)
	m.mu.Lock()
	m.phase = phaseReady
	m.tunnel = mt
	m.liveModels = []LiveModel{{PublicID: "colab/gemma3:1b", UpstreamID: "gemma3:1b", Type: modelTypeOpenAI}}
	m.mu.Unlock()

	_, rpcErr := executeStream(context.Background(), m, rpcExecutorRequest{
		Model:    "colab/gemma3:1b",
		Format:   "openai",
		Stream:   true,
		StreamID: "stream-abort",
		Payload:  []byte(`{"model":"colab/gemma3:1b","messages":[{"role":"user","content":"long"}]}`),
	})
	if rpcErr != nil {
		t.Fatalf("executeStream failed: %+v", rpcErr)
	}

	select {
	case <-upstreamCanceled:
	case <-time.After(2 * time.Second):
		t.Fatal("expected upstream request context to cancel promptly on client disconnect")
	}
	select {
	case <-closedCh:
	case <-time.After(2 * time.Second):
		t.Fatal("expected streamCloseFn to be invoked")
	}
	if m.inFlight.Load() != 0 {
		t.Fatalf("expected in_flight=0 after aborted stream, got %d", m.inFlight.Load())
	}
}

func TestConcurrentDoubleStopVMAndReconnectAfterStop(t *testing.T) {
	unassignStarted := make(chan struct{})
	releaseUnassign := make(chan struct{})
	var unassignCalls atomic.Int32

	colabSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/tun/m/unassign/") && r.Method == http.MethodGet:
			_, _ = w.Write([]byte(")]}'\n" + `{"token":"xsrf-u"}`))
		case strings.HasPrefix(r.URL.Path, "/tun/m/unassign/") && r.Method == http.MethodPost:
			unassignCalls.Add(1)
			close(unassignStarted)
			<-releaseUnassign
			w.WriteHeader(http.StatusOK)
		case r.URL.Path == "/tun/m/ccu-info":
			_, _ = w.Write([]byte(")]}'\n" + `{"currentBalance":100,"assignmentsCount":0}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer colabSrv.Close()

	mt := newMockTunnel("demo")
	m := newRuntimeManager(PluginConfig{StateDir: t.TempDir()}, nil)
	m.colab.colabBaseURL = colabSrv.URL
	m.colab.token = &OAuthToken{AccessToken: "tok", RefreshToken: "ref", ExpiresIn: 3600, ObtainedAt: float64(time.Now().Unix())}
	m.mu.Lock()
	m.phase = phaseOnline
	m.endpoint = "ep-double-stop"
	m.tunnel = mt
	m.mu.Unlock()

	err1Ch := make(chan error, 1)
	go func() { err1Ch <- m.StopVM(context.Background(), "stop 1") }()
	<-unassignStarted

	// Second concurrent StopVM must wait until the first completes (NOT flip phaseIdle early!).
	err2Done := make(chan error, 1)
	go func() { err2Done <- m.StopVM(context.Background(), "stop 2") }()

	select {
	case err := <-err2Done:
		t.Fatalf("second concurrent StopVM returned prematurely before unassign finished: %v", err)
	case <-time.After(60 * time.Millisecond):
	}
	if st := m.Status(context.Background(), false); st.Phase != phaseStopping {
		t.Fatalf("expected phaseStopping while unassign in flight, got %s", st.Phase)
	}

	close(releaseUnassign)
	if err := <-err1Ch; err != nil {
		t.Fatalf("stop 1 failed: %v", err)
	}
	if err := <-err2Done; err != nil {
		t.Fatalf("stop 2 failed: %v", err)
	}
	if unassignCalls.Load() != 1 {
		t.Fatalf("expected exactly 1 unassign call, got %d", unassignCalls.Load())
	}
	if st := m.Status(context.Background(), false); st.Phase != phaseIdle {
		t.Fatalf("expected phaseIdle after both stops, got %s", st.Phase)
	}
}

func TestUsageReportClientTimezoneAndManagementValidation(t *testing.T) {
	m := newRuntimeManager(PluginConfig{StateDir: t.TempDir()}, nil)
	// Session started at 2026-12-02 22:00 UTC == 2026-12-03 06:00 UTC+8.
	_ = m.usage.Record(UsageSession{
		StartedAt:   "2026-12-02T22:00:00Z",
		EndedAt:     "2026-12-02T22:30:00Z",
		DurationSec: 1800,
		GPU:         "T4",
		Models:      []string{"gemma3:1b"},
		CUUsed:      0.95,
	})

	// Evaluate same session in UTC vs UTC+8.
	utcRep := m.usage.Report(7, time.Date(2026, 12, 3, 1, 0, 0, 0, time.UTC), SessionFilter{})
	if utcRep.TodayCU != 0 {
		t.Fatalf("expected 0 TodayCU in UTC for 2026-12-02T22:00Z, got %v", utcRep.TodayCU)
	}
	cst := time.FixedZone("UTC+8", 8*3600)
	cstRep := m.usage.Report(7, time.Date(2026, 12, 3, 9, 0, 0, 0, cst), SessionFilter{})
	if cstRep.TodayCU != 0.95 {
		t.Fatalf("expected 0.95 TodayCU in UTC+8 for 2026-12-02T22:00Z, got %v", cstRep.TodayCU)
	}

	// Verify management path normalization and proxy guardrails.
	for _, p := range []string{"colab/status", "/colab/status", "/v0/management/colab/status/"} {
		resp := handleManagementRequest(context.Background(), m, rpcManagementRequest{
			Method: http.MethodGet,
			Path:   p,
		})
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 for path %q, got %d", p, resp.StatusCode)
		}
	}

	mt := newMockTunnel("demo")
	defer mt.Close()
	m.mu.Lock()
	m.phase = phaseReady
	m.tunnel = mt
	m.mu.Unlock()

	badPathResp := handleManagementRequest(context.Background(), m, rpcManagementRequest{
		Method: http.MethodPost,
		Path:   "/v0/management/colab/proxy",
		Query:  url.Values{"path": {"//evil.example/x"}},
	})
	if badPathResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for protocol-relative proxy path, got %d", badPathResp.StatusCode)
	}
	badMethodResp := handleManagementRequest(context.Background(), m, rpcManagementRequest{
		Method: http.MethodPost,
		Path:   "/v0/management/colab/proxy",
		Query:  url.Values{"path": {"/v1/models"}, "method": {"TRACE"}},
	})
	if badMethodResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for unsupported proxy method, got %d", badMethodResp.StatusCode)
	}
}

type roundTripRewrite struct {
	base string
	rt   http.RoundTripper
}

func (r roundTripRewrite) RoundTrip(req *http.Request) (*http.Response, error) {
	cloned := req.Clone(req.Context())
	cloned.URL.Scheme = "http"
	cloned.URL.Host = strings.TrimPrefix(r.base, "http://")
	return r.rt.RoundTrip(cloned)
}

// ---- Ownership ledger, bounded stages, host boundary, and remote script hardening ----

func freshToken() *OAuthToken {
	return &OAuthToken{AccessToken: "tok", RefreshToken: "ref", ExpiresIn: 3600, ObtainedAt: float64(time.Now().Unix())}
}

func waitUntil(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(15 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

// colabStub is a minimal Colab control plane that records which endpoints were unassigned.
type colabStub struct {
	*httptest.Server
	mu          sync.Mutex
	unassigned  []string
	failRelease atomic.Int32 // number of upcoming unassign POSTs to fail with HTTP 500
	assignments int
}

func newColabStub(t *testing.T) *colabStub {
	st := &colabStub{}
	st.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/tun/m/unassign/") && r.Method == http.MethodGet:
			_, _ = w.Write([]byte(")]}'\n" + `{"token":"xsrf-u"}`))
		case strings.HasPrefix(r.URL.Path, "/tun/m/unassign/") && r.Method == http.MethodPost:
			if st.failRelease.Add(-1) >= 0 {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			st.mu.Lock()
			st.unassigned = append(st.unassigned, strings.TrimPrefix(r.URL.Path, "/tun/m/unassign/"))
			st.mu.Unlock()
		case r.URL.Path == "/tun/m/assign" && r.Method == http.MethodGet:
			_, _ = w.Write([]byte(")]}'\n" + `{"token":"xsrf-1"}`))
		case r.URL.Path == "/tun/m/assign" && r.Method == http.MethodPost:
			_, _ = w.Write([]byte(")]}'\n" + `{"accelerator":"T4","endpoint":"ep-new","runtimeProxyInfo":{"url":"https://p.example","token":"ptok"}}`))
		case r.URL.Path == "/tun/m/ccu-info":
			st.mu.Lock()
			n := st.assignments
			st.mu.Unlock()
			_, _ = w.Write([]byte(")]}'\n" + fmt.Sprintf(`{"currentBalance":100,"assignmentsCount":%d}`, n)))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(st.Close)
	return st
}

func (st *colabStub) released() []string {
	st.mu.Lock()
	defer st.mu.Unlock()
	return append([]string(nil), st.unassigned...)
}

func newStubManager(t *testing.T, st *colabStub, stateDir string) *RuntimeManager {
	m := newRuntimeManager(PluginConfig{StateDir: stateDir, DefaultGPU: "T4", IdleShutdownMinutes: 20}, nil)
	m.colab.colabBaseURL = st.URL
	m.colab.token = freshToken()
	t.Cleanup(m.Shutdown)
	return m
}

func TestLedgerReleasesLeftoverRuntimeAfterHostRestart(t *testing.T) {
	st := newColabStub(t)
	dir := t.TempDir()

	// A previous process allocated ep-left and died before releasing it.
	if err := newLedger(dir).Add("ep-left"); err != nil {
		t.Fatalf("seed ledger: %v", err)
	}
	st.mu.Lock()
	st.assignments = 2 // ep-left + a notebook the user opened in the browser
	st.mu.Unlock()

	m := newStubManager(t, st, dir)
	if got := m.Status(context.Background(), true); got.OrphanCount != 1 || got.ExternalVMs != 1 {
		t.Fatalf("expected 1 pending release and 1 external VM, got orphan=%d external=%d", got.OrphanCount, got.ExternalVMs)
	}
	m.kickReaper()
	waitUntil(t, "leftover runtime release", func() bool { return m.ledger.Len() == 0 })

	if got := st.released(); len(got) != 1 || got[0] != "ep-left" {
		t.Fatalf("only the owned runtime may be released, got %v", got)
	}
	if reloaded := newLedger(dir); reloaded.Len() != 0 {
		t.Fatalf("ledger must be persisted empty after release, got %v", reloaded.Except(""))
	}
	// Cleanup never touches runtimes the plugin did not start.
	if n, err := m.CleanupOrphans(context.Background()); err != nil || n != 0 || len(st.released()) != 1 {
		t.Fatalf("CleanupOrphans touched foreign runtimes: n=%d err=%v released=%v", n, err, st.released())
	}
}

func TestFailedReleaseStaysOwnedAndRetriesUntilConfirmed(t *testing.T) {
	origMin := reapBackoffMin
	reapBackoffMin = 20 * time.Millisecond
	defer func() { reapBackoffMin = origMin }()

	st := newColabStub(t)
	st.failRelease.Store(2)
	m := newStubManager(t, st, t.TempDir())
	_ = m.ledger.Add("ep-busy")
	m.mu.Lock()
	m.phase = phaseOnline
	m.endpoint = "ep-busy"
	m.mu.Unlock()

	if err := m.StopVM(context.Background(), "manual stop"); err == nil {
		t.Fatal("StopVM must report a failed release")
	}
	if m.ledger.Len() != 1 {
		t.Fatal("a runtime whose release failed must remain in the ledger")
	}
	waitUntil(t, "background release retry", func() bool { return m.ledger.Len() == 0 })
	if got := st.released(); len(got) != 1 || got[0] != "ep-busy" {
		t.Fatalf("expected exactly one confirmed release of ep-busy, got %v", got)
	}
	waitUntil(t, "reaper exit", func() bool { return !m.reaping.Load() })
}

func TestCanceledBootIsReleasedRecordedAndHandshakeIsCancelable(t *testing.T) {
	st := newColabStub(t)
	m := newStubManager(t, st, t.TempDir())
	dialing := make(chan struct{})
	m.dialTunnelFn = func(ctx context.Context, _, _ string, _ int) (remoteRuntime, error) {
		close(dialing)
		<-ctx.Done() // a stalled handshake must end as soon as the boot is canceled
		return nil, ctx.Err()
	}
	if err := m.StartVM(VMSpec{GPU: "T4"}); err != nil {
		t.Fatalf("StartVM: %v", err)
	}
	<-dialing
	if m.ledger.Len() != 1 {
		t.Fatal("an allocated runtime must be in the ledger before the tunnel is dialed")
	}
	if err := m.StopVM(context.Background(), "manual stop"); err != nil {
		t.Fatalf("StopVM: %v", err)
	}
	if got := st.released(); len(got) != 1 || got[0] != "ep-new" || m.ledger.Len() != 0 {
		t.Fatalf("expected ep-new released exactly once, got %v (ledger %d)", got, m.ledger.Len())
	}
	if rep := m.UsageReport(7, 0, false, SessionFilter{}); rep.TotalSessions != 1 || rep.Sessions[0].GPU != "T4" {
		t.Fatalf("a boot canceled after allocation must still be recorded, got %+v", rep)
	}
	waitForPhase(t, m, phaseIdle)
}

func TestModelLoadIsBoundedAndStopsTheLauncher(t *testing.T) {
	origTimeout := modelLoadTimeout
	modelLoadTimeout = 250 * time.Millisecond
	defer func() { modelLoadTimeout = origTimeout }()

	mt := newMockTunnel("never-ready")
	defer mt.Close()
	notReady := httptest.NewServer(http.NotFoundHandler())
	defer notReady.Close()
	mt.httpClient = &http.Client{Transport: roundTripRewrite{base: notReady.URL, rt: notReady.Client().Transport}}

	m := newRuntimeManager(PluginConfig{StateDir: t.TempDir()}, nil)
	m.mu.Lock()
	m.phase = phaseOnline
	m.tunnel = mt
	m.mu.Unlock()

	if err := m.StartModel(ModelSpec{Runner: "vllm", Model: "org/stuck"}); err != nil {
		t.Fatalf("StartModel: %v", err)
	}
	waitForPhase(t, m, phaseOnline)
	stt := m.Status(context.Background(), false)
	if !strings.Contains(stt.Notice, "limit") {
		t.Fatalf("expected a load-limit notice, got %q", stt.Notice)
	}
	mt.mu.Lock()
	cmds := append([]string(nil), mt.cmds...)
	mt.mu.Unlock()
	if len(cmds) < 2 || !strings.Contains(cmds[0], "setsid -w") || !strings.Contains(cmds[len(cmds)-1], "stop_group "+remoteLaunchFile) {
		t.Fatalf("expected an isolated launcher followed by a stop of launcher+server, got %d cmds", len(cmds))
	}
}

func TestIdleShutdownNeverInterleavesWithAdmittedRequest(t *testing.T) {
	mt := newMockTunnel("demo")
	defer mt.Close()
	m := newRuntimeManager(PluginConfig{StateDir: t.TempDir()}, nil)
	m.mu.Lock()
	m.phase = phaseReady
	m.tunnel = mt
	m.mu.Unlock()

	if _, _, err := m.BeginInference(); err != nil {
		t.Fatalf("BeginInference: %v", err)
	}
	idle := func() bool { return m.inFlight.Load() == 0 }
	_ = m.stopVM(context.Background(), "idle timeout", idle)
	if ph := m.Status(context.Background(), false).Phase; ph != phaseReady {
		t.Fatalf("idle shutdown must yield to an admitted request, phase=%s", ph)
	}
	m.EndInference()
	_ = m.stopVM(context.Background(), "idle timeout", idle)
	if ph := m.Status(context.Background(), false).Phase; ph != phaseIdle {
		t.Fatalf("expected idle shutdown once no request is in flight, phase=%s", ph)
	}
}

// stallingStream serves SSE headers plus n events, then goes silent until the client leaves.
func stallingStream(t *testing.T, n int) (*RuntimeManager, func()) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		for i := 0; i < n; i++ {
			_, _ = w.Write([]byte("data: {}\n\n"))
		}
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	mt := newMockTunnel("demo")
	mt.httpClient = &http.Client{Transport: roundTripRewrite{base: srv.URL, rt: srv.Client().Transport}}
	m := newRuntimeManager(PluginConfig{StateDir: t.TempDir()}, nil)
	m.mu.Lock()
	m.phase = phaseReady
	m.tunnel = mt
	m.liveModels = []LiveModel{{PublicID: "colab/demo", UpstreamID: "demo", Type: modelTypeOpenAI}}
	m.mu.Unlock()
	return m, func() { srv.CloseClientConnections(); srv.Close(); mt.Close() }
}

func TestStalledStreamIsCutAndFreesTheIdleWatchdog(t *testing.T) {
	origIdle, origEmit, origClose := streamIdleTimeout, streamEmitFn, streamCloseFn
	defer func() { streamIdleTimeout, streamEmitFn, streamCloseFn = origIdle, origEmit, origClose }()
	closed := make(chan rpcHostStreamCloseRequest, 1)
	streamIdleTimeout = 150 * time.Millisecond
	streamEmitFn = func(rpcHostStreamEmitRequest) error { return nil }
	streamCloseFn = func(req rpcHostStreamCloseRequest) { closed <- req }
	m, cleanup := stallingStream(t, 2)
	defer cleanup()

	_, rpcErr := executeStream(context.Background(), m, rpcExecutorRequest{
		Model: "colab/demo", Format: "openai", StreamID: "s-stall", Payload: []byte(`{"model":"colab/demo"}`),
	})
	if rpcErr != nil {
		t.Fatalf("executeStream: %+v", rpcErr)
	}
	select {
	case req := <-closed:
		if req.ErrorDetail == nil || !strings.Contains(req.Error, "no data") {
			t.Fatalf("expected a stall error on stream close, got %+v", req)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("a silent upstream must be cut after streamIdleTimeout")
	}
	if n := m.inFlight.Load(); n != 0 {
		t.Fatalf("expected in_flight=0 after the stalled stream was cut, got %d", n)
	}
}

func TestStreamCancelsOnHostDisconnectEvenWithoutEmits(t *testing.T) {
	origWait, origEmit, origClose := contextWaitFn, streamEmitFn, streamCloseFn
	defer func() { contextWaitFn, streamEmitFn, streamCloseFn = origWait, origEmit, origClose }()
	closed := make(chan struct{}, 1)
	disconnect := make(chan struct{})
	contextWaitFn = func(req rpcHostContextWaitRequest) (rpcHostContextWaitResponse, error) {
		<-disconnect
		return rpcHostContextWaitResponse{Done: true, Reason: "canceled"}, nil
	}
	streamEmitFn = func(rpcHostStreamEmitRequest) error { return nil }
	streamCloseFn = func(rpcHostStreamCloseRequest) { closed <- struct{}{} }
	m, cleanup := stallingStream(t, 0) // upstream never produces a token
	defer cleanup()

	if _, rpcErr := executeStream(context.Background(), m, rpcExecutorRequest{
		Model: "colab/demo", Format: "openai", StreamID: "s-gone", HostCallbackID: "cb-1", Payload: []byte(`{"model":"colab/demo"}`),
	}); rpcErr != nil {
		t.Fatalf("executeStream: %+v", rpcErr)
	}
	close(disconnect)
	select {
	case <-closed:
	case <-time.After(3 * time.Second):
		t.Fatal("client disconnect must cancel a stream that is not emitting")
	}
	if n := m.inFlight.Load(); n != 0 {
		t.Fatalf("expected in_flight=0 after disconnect, got %d", n)
	}
}

func TestHostBoundaryRecoversPanicsAndReactivates(t *testing.T) {
	defer func() {
		active.Store(true)
		mgrMu.Lock()
		mgr = nil
		mgrMu.Unlock()
	}()

	// A panic inside any handler becomes an error for the host instead of crashing it.
	mgrMu.Lock()
	mgr = &RuntimeManager{} // nil collaborators: auth.login.poll dereferences m.colab
	mgrMu.Unlock()
	if out, err := safeDispatch("auth.login.poll", nil); err == nil || out != nil || !strings.Contains(err.Error(), "plugin panic") {
		t.Fatalf("expected a recovered panic, got out=%s err=%v", out, err)
	}
	done := make(chan any, 1)
	safeGo(func() { panic("boom") }, func(r any) { done <- r })
	if r := <-done; r != "boom" {
		t.Fatalf("safeGo must hand the panic to onPanic, got %v", r)
	}

	// Shutdown retires the manager; a later register starts clean and serves again.
	mgrMu.Lock()
	mgr = newRuntimeManager(PluginConfig{StateDir: t.TempDir()}, nil)
	old := mgr
	mgrMu.Unlock()
	if _, err := safeDispatch("plugin.quiesce", nil); err != nil {
		t.Fatalf("quiesce: %v", err)
	}
	if out, _ := safeDispatch("quota.describe", nil); !strings.Contains(string(out), "plugin_quiesced") {
		t.Fatalf("a quiesced plugin must refuse work, got %s", out)
	}
	if _, err := safeDispatch("plugin.shutdown", nil); err != nil {
		t.Fatalf("shutdown: %v", err)
	}
	cfg, _ := json.Marshal(rpcLifecycleRequest{ConfigYAML: []byte("state_dir: " + t.TempDir())})
	if out, err := safeDispatch("plugin.register", cfg); err != nil || !strings.Contains(string(out), `"ok":true`) {
		t.Fatalf("register after shutdown must succeed, got %s err=%v", out, err)
	}
	if out, _ := safeDispatch("quota.describe", nil); !strings.Contains(string(out), `"ok":true`) {
		t.Fatalf("plugin must serve again after re-register, got %s", out)
	}
	if getManager() == old {
		t.Fatal("re-register must not reuse the shut-down manager")
	}
}

func TestMultipartModelRewriteAndResponseCaps(t *testing.T) {
	var form bytes.Buffer
	mw := multipart.NewWriter(&form)
	_ = mw.WriteField("model", "colab/flux-1")
	_ = mw.WriteField("prompt", "add a hat")
	fw, _ := mw.CreateFormFile("image", "in.png")
	_, _ = fw.Write([]byte{0x89, 'P', 'N', 'G', 0, 1, 2, 3})
	_ = mw.Close()

	m := newRuntimeManager(PluginConfig{StateDir: t.TempDir()}, nil)
	m.mu.Lock()
	m.phase = phaseReady
	m.liveModels = []LiveModel{{PublicID: "colab/flux-1", UpstreamID: "flux-1", Type: modelTypeOpenAIImage}}
	m.mu.Unlock()

	path, body, ct, _, err := resolveUpstreamTarget(m, rpcExecutorRequest{
		Model: "colab/flux-1", Format: "openai-image", Payload: form.Bytes(),
		Headers: http.Header{"Content-Type": {mw.FormDataContentType()}},
	})
	if err != nil || path != "/v1/images/edits" || ct != mw.FormDataContentType() {
		t.Fatalf("unexpected multipart routing: path=%s ct=%s err=%v", path, ct, err)
	}
	parsed, perr := multipart.NewReader(bytes.NewReader(body), mw.Boundary()).ReadForm(1 << 20)
	if perr != nil || parsed.Value["model"][0] != "flux-1" || parsed.Value["prompt"][0] != "add a hat" || len(parsed.File["image"]) != 1 {
		t.Fatalf("multipart rewrite must change only the model field: %+v err=%v", parsed, perr)
	}
	f, _ := parsed.File["image"][0].Open()
	if img, _ := io.ReadAll(f); !bytes.Equal(img, []byte{0x89, 'P', 'N', 'G', 0, 1, 2, 3}) {
		t.Fatalf("file part was altered: %v", img)
	}

	// Oversized responses fail loudly instead of being truncated.
	if _, err := readAllCapped(strings.NewReader("12345"), 4); !errors.Is(err, errResponseTooLarge) {
		t.Fatalf("expected errResponseTooLarge, got %v", err)
	}
	if b, err := readAllCapped(strings.NewReader("1234"), 4); err != nil || string(b) != "1234" {
		t.Fatalf("exact-size body must pass: %q %v", b, err)
	}
	// Truncation never splits a multi-byte character.
	if got := truncateStr("模型加载失败", 7); got != "模型..." {
		t.Fatalf("unexpected rune-safe truncation: %q", got)
	}
}

func TestHFTokenAndUsageTotals(t *testing.T) {
	for _, bad := range []string{"hf_a b", "hf_a\tb", "hf_a\x01"} {
		s := ModelSpec{Runner: "vllm", Model: "org/m", HFToken: bad}
		if err := s.ValidateAndNormalize(); err == nil {
			t.Fatalf("HF token %q must be rejected", bad)
		}
	}
	// Ollama takes no engine flags: extra_args are dropped rather than validated and ignored.
	ol := ModelSpec{Runner: "ollama", Model: "gemma3:1b", ExtraArgs: "--anything; goes"}
	if err := ol.ValidateAndNormalize(); err != nil || ol.ExtraArgs != "" {
		t.Fatalf("ollama extra_args must be dropped, got %q err=%v", ol.ExtraArgs, err)
	}

	store := newUsageStore(t.TempDir())
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	_ = store.Record(UsageSession{StartedAt: now.AddDate(0, 0, -30).Format(time.RFC3339), CUUsed: 2})
	_ = store.Record(UsageSession{StartedAt: now.Format(time.RFC3339), CUUsed: 1})
	if rep := store.Report(7, now, SessionFilter{}); rep.SessionCount != 1 || rep.TotalSessions != 2 || rep.TotalCU != 3 {
		t.Fatalf("TotalSessions must share TotalCU's scope: %+v", rep)
	}
}

func procAlive(pid int) bool {
	if syscall.Kill(pid, 0) != nil {
		return false
	}
	// A zombie still answers signal 0; treat it as gone.
	if raw, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid)); err == nil {
		if i := bytes.LastIndexByte(raw, ')'); i >= 0 && i+2 < len(raw) && raw[i+2] == 'Z' {
			return false
		}
	}
	return true
}

func readPIDFile(t *testing.T, path string) int {
	t.Helper()
	var pid int
	waitUntil(t, "pid file "+path, func() bool {
		raw, err := os.ReadFile(path)
		if err != nil {
			return false
		}
		pid, _ = strconv.Atoi(strings.TrimSpace(string(raw)))
		return pid > 1
	})
	return pid
}

// Runs the generated remote scripts on a real shell (Linux with util-linux setsid, i.e. the
// build container and the Colab VM itself) to prove quoting and process-group teardown.
func TestRemoteScriptsOnRealShell(t *testing.T) {
	if exec.Command("setsid", "-w", "true").Run() != nil {
		t.Skip("setsid -w unavailable on this host")
	}
	stop := func() { _ = exec.Command("sh", "-c", buildStopRunnerScript()).Run() }
	stop()
	defer stop()

	// 1. A hostile HF token reaches the engine verbatim and executes nothing.
	dir := t.TempDir()
	envOut, pwned := filepath.Join(dir, "env"), filepath.Join(dir, "pwned")
	token := "hf_x';touch${IFS}" + pwned + ";$(touch${IFS}" + pwned + ")%s\\n\""
	spec := ModelSpec{Runner: "custom", Command: "printenv HF_TOKEN > " + envOut + "; exec sleep 300", HFToken: token}
	if err := spec.ValidateAndNormalize(); err != nil {
		t.Fatalf("validate: %v", err)
	}
	script, err := buildRunnerScript(spec, "T4")
	if err != nil {
		t.Fatalf("buildRunnerScript: %v", err)
	}
	if out, err := exec.Command("sh", "-c", launchCommand(script)).CombinedOutput(); err != nil {
		t.Fatalf("launch failed: %v\n%s", err, out)
	}
	serverPID := readPIDFile(t, remotePIDFile)
	if got, _ := os.ReadFile(envOut); string(got) != token+"\n" {
		t.Fatalf("HF token was altered in transit: %q", got)
	}
	if _, err := os.Stat(pwned); err == nil {
		t.Fatal("HF token content was executed by the shell")
	}
	if _, err := os.Stat(remoteLaunchFile); err == nil {
		t.Fatal("launcher pid file must be removed once the launcher exits")
	}
	if !procAlive(serverPID) {
		t.Fatal("server must keep running after the launcher exits")
	}
	stop()
	waitUntil(t, "server process group teardown", func() bool { return !procAlive(serverPID) })

	// 2. A launcher still installing/downloading is torn down together with its children.
	launcher := exec.Command("sh", "-c", launchCommand("echo $$ > "+remoteLaunchFile+"; sleep 300 & echo $! > "+envOut+"; wait"))
	if err := launcher.Start(); err != nil {
		t.Fatalf("start launcher: %v", err)
	}
	exited := make(chan struct{})
	go func() { _ = launcher.Wait(); close(exited) }()
	launcherPID := readPIDFile(t, remoteLaunchFile)
	childPID := readPIDFile(t, envOut)
	stop()
	select {
	case <-exited:
	case <-time.After(8 * time.Second):
		t.Fatal("stop script did not terminate the running launcher")
	}
	waitUntil(t, "launcher child teardown", func() bool { return !procAlive(childPID) && !procAlive(launcherPID) })
}

func TestSSHHandshakeRespectsCancelAndTimeout(t *testing.T) {
	// Accept the WebSocket upgrade, then never send an SSH server banner.
	wsSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer c.Close(websocket.StatusNormalClosure, "")
		<-r.Context().Done()
	}))
	defer wsSrv.Close()

	// 1. Caller cancellation aborts the blocked SSH handshake promptly.
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(120*time.Millisecond, cancel)
	start := time.Now()
	if _, err := dialColabSSH(ctx, wsSrv.URL, "tok", 8000); err == nil {
		t.Fatal("expected handshake failure on cancel")
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("canceled SSH handshake took too long: %s", elapsed)
	}

	// 2. Handshake deadline bounds a silent peer even when caller ctx never cancels.
	origTimeout := sshHandshakeTimeout
	sshHandshakeTimeout = 180 * time.Millisecond
	defer func() { sshHandshakeTimeout = origTimeout }()
	start = time.Now()
	if _, err := dialColabSSH(context.Background(), wsSrv.URL, "tok", 8000); err == nil {
		t.Fatal("expected handshake failure on timeout")
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("timed-out SSH handshake took too long: %s", elapsed)
	}
}

func TestSettlingDoesNotFlashPendingAndMidAssignCancelRecordsSession(t *testing.T) {
	unassignEntered := make(chan struct{})
	unassignRelease := make(chan struct{})
	var unassignCalls atomic.Int32

	assignEntered := make(chan struct{})
	assignRelease := make(chan struct{})

	var assignPosted atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/tun/m/unassign/") && r.Method == http.MethodGet:
			_, _ = w.Write([]byte(")]}'\n" + `{"token":"xsrf-u"}`))
		case strings.HasPrefix(r.URL.Path, "/tun/m/unassign/") && r.Method == http.MethodPost:
			if unassignCalls.Add(1) == 1 {
				close(unassignEntered)
				<-unassignRelease
			}
			w.WriteHeader(http.StatusOK)
		case r.URL.Path == "/tun/m/assign" && r.Method == http.MethodGet:
			if assignPosted.Load() {
				// Reconciliation GET discovers the runtime Google provisioned during the canceled POST.
				_, _ = w.Write([]byte(")]}'\n" + `{"accelerator":"L4","endpoint":"ep-mid","runtimeProxyInfo":{"url":"https://p.example","token":"ptok"}}`))
				return
			}
			_, _ = w.Write([]byte(")]}'\n" + `{"token":"xsrf-1"}`))
		case r.URL.Path == "/tun/m/assign" && r.Method == http.MethodPost:
			assignPosted.Store(true)
			close(assignEntered)
			<-assignRelease
			_, _ = w.Write([]byte(")]}'\n" + `{"accelerator":"L4","endpoint":"ep-mid","runtimeProxyInfo":{"url":"https://p.example","token":"ptok"}}`))
		case r.URL.Path == "/tun/m/ccu-info":
			_, _ = w.Write([]byte(")]}'\n" + `{"currentBalance":80,"assignmentsCount":1}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	// 1. During normal StopVM, OrphanCount stays 0 while Unassign is in flight (no false "待释放").
	m := newRuntimeManager(PluginConfig{StateDir: t.TempDir(), DefaultGPU: "T4", IdleShutdownMinutes: 35}, nil)
	defer m.Shutdown()
	m.colab.colabBaseURL = srv.URL
	m.colab.token = freshToken()
	_ = m.ledger.Add("ep-live")
	m.mu.Lock()
	m.phase = phaseOnline
	m.endpoint = "ep-live"
	m.mu.Unlock()

	if st := m.Status(context.Background(), false); st.DefaultIdle != 35 {
		t.Fatalf("expected DefaultIdle=35 from config, got %d", st.DefaultIdle)
	}

	stopDone := make(chan error, 1)
	go func() { stopDone <- m.StopVM(context.Background(), "manual stop") }()
	<-unassignEntered
	if st := m.Status(context.Background(), false); st.OrphanCount != 0 {
		t.Fatalf("in-flight StopVM must not flash OrphanCount>0, got %d", st.OrphanCount)
	}
	close(unassignRelease)
	if err := <-stopDone; err != nil {
		t.Fatalf("StopVM: %v", err)
	}

	// 2. Canceling while POST /tun/m/assign is finishing still releases ep-mid and records usage.
	if err := m.StartVM(VMSpec{GPU: "L4"}); err != nil {
		t.Fatalf("StartVM: %v", err)
	}
	<-assignEntered
	// Cancel via StopVM right as Assign finishes provisioning on Google's side.
	cancelDone := make(chan error, 1)
	go func() { cancelDone <- m.StopVM(context.Background(), "manual cancel") }()
	time.Sleep(40 * time.Millisecond)
	close(assignRelease)
	_ = <-cancelDone

	waitUntil(t, "mid-assign canceled VM released & recorded", func() bool {
		return m.ledger.Len() == 0 && m.UsageReport(7, 0, false, SessionFilter{}).TotalSessions >= 1
	})
}

func TestStreamRejectsOversizedSingleLineWithoutNewline(t *testing.T) {
	origMax, origEmit, origClose := maxStreamEventBytes, streamEmitFn, streamCloseFn
	defer func() { maxStreamEventBytes, streamEmitFn, streamCloseFn = origMax, origEmit, origClose }()
	maxStreamEventBytes = 1024
	closed := make(chan rpcHostStreamCloseRequest, 1)
	streamEmitFn = func(rpcHostStreamEmitRequest) error { return nil }
	streamCloseFn = func(req rpcHostStreamCloseRequest) { closed <- req }

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write(bytes.Repeat([]byte("a"), 64*1024)) // no newline at all
		w.(http.Flusher).Flush()
	}))
	defer srv.Close()

	mt := newMockTunnel("demo")
	defer mt.Close()
	mt.httpClient = &http.Client{Transport: roundTripRewrite{base: srv.URL, rt: srv.Client().Transport}}
	m := newRuntimeManager(PluginConfig{StateDir: t.TempDir()}, nil)
	m.mu.Lock()
	m.phase = phaseReady
	m.tunnel = mt
	m.liveModels = []LiveModel{{PublicID: "colab/demo", UpstreamID: "demo", Type: modelTypeOpenAI}}
	m.mu.Unlock()

	if _, rpcErr := executeStream(context.Background(), m, rpcExecutorRequest{
		Model: "colab/demo", Format: "openai", StreamID: "s-huge", Payload: []byte(`{"model":"colab/demo"}`),
	}); rpcErr != nil {
		t.Fatalf("executeStream: %+v", rpcErr)
	}
	select {
	case req := <-closed:
		if req.ErrorDetail == nil || !strings.Contains(req.Error, "exceeds") {
			t.Fatalf("expected oversized SSE error, got %+v", req)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("oversized newline-free stream event must fail immediately")
	}
	if n := m.inFlight.Load(); n != 0 {
		t.Fatalf("expected in_flight=0 after oversized event rejection, got %d", n)
	}
}

func TestOAuthRefreshLogsSaveWarning(t *testing.T) {
	oauthSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"access_token":"fresh-tok","expires_in":3600}`))
	}))
	defer oauthSrv.Close()

	// Point StateDir at a regular file so saving oauth.json fails cleanly.
	blockingFile := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(blockingFile, []byte("x"), 0o600); err != nil {
		t.Fatalf("write blocking file: %v", err)
	}
	m := newRuntimeManager(PluginConfig{StateDir: blockingFile}, nil)
	defer m.Shutdown()
	m.colab.oauthBaseURL = oauthSrv.URL
	m.colab.token = &OAuthToken{AccessToken: "old", RefreshToken: "ref", ExpiresIn: 1, ObtainedAt: 1}

	tok, err := m.colab.getAccessToken(context.Background(), "")
	if err != nil || tok != "fresh-tok" {
		t.Fatalf("refresh should still return fresh token, got %q err=%v", tok, err)
	}
	logs := strings.Join(m.snapshotLogs(), "\n")
	if !strings.Contains(logs, "OAuth token save warning") {
		t.Fatalf("expected OAuth save failure to be logged, got logs:\n%s", logs)
	}
}

func TestWeightPrefetchOnlyForPlainHubRepos(t *testing.T) {
	cases := []struct {
		spec ModelSpec
		want bool
	}{
		{ModelSpec{Runner: runnerVLLM, Model: "Qwen/Qwen3-8B"}, true},
		{ModelSpec{Runner: runnerSGLang, Model: "meta-llama/Llama-3.1-8B-Instruct"}, true},
		{ModelSpec{Runner: runnerVLLM, Model: "/content/my-model"}, false},
		{ModelSpec{Runner: runnerVLLM, Model: "./weights/model"}, false},
		{ModelSpec{Runner: runnerVLLM, Model: "gpt2"}, false},
		{ModelSpec{Runner: runnerVLLM, Model: "Qwen/Qwen3-8B", ExtraArgs: "--revision v1"}, false},
		{ModelSpec{Runner: runnerVLLM, Model: "Qwen/Qwen3-8B", ExtraArgs: "--load-format gguf"}, false},
		{ModelSpec{Runner: runnerSGLang, Model: "Qwen/Qwen3-8B", ExtraArgs: "--download-dir /data"}, false},
		{ModelSpec{Runner: runnerOllama, Model: "qwen3:8b"}, false},
		{ModelSpec{Runner: runnerCustom, Model: "Qwen/Qwen3-8B", Command: "python3 serve.py"}, false},
	}
	for _, c := range cases {
		if got := shouldPrefetchWeights(c.spec); got != c.want {
			t.Errorf("shouldPrefetchWeights(%+v) = %v, want %v", c.spec, got, c.want)
		}
	}

	script, err := buildRunnerScript(ModelSpec{Runner: runnerVLLM, Model: "Qwen/Qwen3-8B", Port: 8000}, "A100")
	if err != nil {
		t.Fatalf("buildRunnerScript: %v", err)
	}
	start := strings.Index(script, "python3 -c ")
	install := strings.Index(script, "uv pip install --system -q vllm")
	wait := strings.Index(script, `wait "$PREFETCH_PID"`)
	serve := strings.Index(script, "vllm serve 'Qwen/Qwen3-8B'")
	if start < 0 || install < 0 || wait < 0 || serve < 0 || !(start < install && install < wait && wait < serve) {
		t.Fatalf("prefetch must start before the install and finish before the engine starts:\n%s", script)
	}
	if !strings.Contains(script, "export HF_XET_HIGH_PERFORMANCE=1") {
		t.Fatalf("expected Xet high-performance downloads:\n%s", script)
	}
	local, _ := buildRunnerScript(ModelSpec{Runner: runnerVLLM, Model: "/content/m", Port: 8000}, "A100")
	if strings.Contains(local, "PREFETCH_PID") {
		t.Fatalf("local model paths must not prefetch:\n%s", local)
	}
}

// Runs the vLLM launcher on a real shell with stub python3/vllm binaries: the engine must only
// start after the parallel weight download finished, and the download must belong to the
// launcher's process group so stopping a load also stops it.
func TestWeightPrefetchRunsBeforeEngineOnRealShell(t *testing.T) {
	if exec.Command("setsid", "-w", "true").Run() != nil {
		t.Skip("setsid -w unavailable on this host")
	}
	stop := func() { _ = exec.Command("sh", "-c", buildStopRunnerScript()).Run() }
	stop()
	defer stop()

	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	done, seen, args := filepath.Join(dir, "prefetched"), filepath.Join(dir, "seen"), filepath.Join(dir, "args")
	stubs := map[string]string{
		// Slow download that records the repo argument, then marks completion.
		"python3": "#!/bin/sh\nprintf '%s' \"$3\" > " + args + "\nsleep 1\necho '[colab-gpu] Weights ready'\ntouch " + done + "\n",
		// The engine records whether the weights were complete when it started.
		"vllm": "#!/bin/sh\nif [ -f " + done + " ]; then echo yes > " + seen + "; else echo no > " + seen + "; fi\nexec sleep 300\n",
	}
	for name, body := range stubs {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	spec := ModelSpec{Runner: runnerVLLM, Model: "Qwen/Qwen3-8B"}
	if err := spec.ValidateAndNormalize(); err != nil {
		t.Fatal(err)
	}
	script, err := buildRunnerScript(spec, "A100")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sh", "-c", launchCommand(script))
	cmd.Env = append(os.Environ(), "PATH="+bin+":"+os.Getenv("PATH"))
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("launch failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "Weights ready") {
		t.Fatalf("prefetch output missing from launcher log:\n%s", out)
	}
	if got, _ := os.ReadFile(args); string(got) != "Qwen/Qwen3-8B" {
		t.Fatalf("prefetch got repo %q", got)
	}
	waitUntil(t, "engine start", func() bool { _, err := os.Stat(seen); return err == nil })
	if got, _ := os.ReadFile(seen); strings.TrimSpace(string(got)) != "yes" {
		t.Fatalf("engine started before the weight download finished\n%s", out)
	}
	serverPID := readPIDFile(t, remotePIDFile)
	stop()
	waitUntil(t, "engine teardown", func() bool { return !procAlive(serverPID) })
}

func TestFormatElapsed(t *testing.T) {
	for d, want := range map[time.Duration]string{
		400 * time.Millisecond: "0s",
		48 * time.Second:       "48s",
		192 * time.Second:      "3m12s",
		61 * time.Minute:       "61m00s",
	} {
		if got := formatElapsed(d); got != want {
			t.Errorf("formatElapsed(%s) = %q, want %q", d, got, want)
		}
	}
}

func TestStartVMRefusesEmptyComputeUnits(t *testing.T) {
	var assignCalls atomic.Int32
	colabSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/tun/m/ccu-info":
			_, _ = w.Write([]byte(")]}'\n" + `{"currentBalance":0,"assignmentsCount":0}`))
		case strings.HasPrefix(r.URL.Path, "/tun/m/assign"):
			assignCalls.Add(1)
			http.NotFound(w, r)
		default:
			http.NotFound(w, r)
		}
	}))
	defer colabSrv.Close()

	m := newRuntimeManager(PluginConfig{StateDir: t.TempDir(), DefaultGPU: "T4"}, nil)
	m.colab.colabBaseURL = colabSrv.URL
	m.colab.token = &OAuthToken{AccessToken: "tok", RefreshToken: "ref", ExpiresIn: 3600, ObtainedAt: float64(time.Now().Unix())}

	if err := m.StartVM(VMSpec{GPU: "T4"}); !errors.Is(err, errNoComputeUnits) {
		t.Fatalf("expected errNoComputeUnits, got %v", err)
	}
	if got := m.Status(context.Background(), false).Phase; got != phaseIdle {
		t.Fatalf("phase must stay idle, got %q", got)
	}
	if n := assignCalls.Load(); n != 0 {
		t.Fatalf("must not request a runtime with 0 CU, got %d assign calls", n)
	}
	if !strings.Contains(panelHTML, "no Colab Compute Units left") {
		t.Fatalf("panel must localize the empty-balance error")
	}
}
