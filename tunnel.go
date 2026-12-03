package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
	"golang.org/x/crypto/ssh"
)

const (
	sshKeepaliveInterval = 20 * time.Second
	sshKeepaliveTimeout  = 5 * time.Second
	maxCmdOutputBytes    = 256 * 1024
)

var sshHandshakeTimeout = 25 * time.Second

// remoteRuntime abstracts an active encrypted control/HTTP tunnel to a Colab VM.
type remoteRuntime interface {
	HTTPClient() *http.Client
	SetTargetPort(port int)
	IsAlive() bool
	RunCommand(ctx context.Context, cmd string, onLine func(string)) (string, error)
	ProbeHardware(ctx context.Context) (*HardwareInfo, error)
	Close()
}

// HardwareInfo summarizes live GPU (or CPU) telemetry probed inside the Colab VM.
type HardwareInfo struct {
	DeviceName  string `json:"device_name,omitempty"`
	VRAMTotalMB int    `json:"vram_total_mb,omitempty"`
	VRAMUsedMB  int    `json:"vram_used_mb,omitempty"`
	UtilPct     int    `json:"util_pct,omitempty"`
	TempC       int    `json:"temp_c,omitempty"`
	CPUCores    int    `json:"cpu_cores,omitempty"`
	RAMTotalMB  int    `json:"ram_total_mb,omitempty"`
}

// SSHTunnel maintains one encrypted SSH-over-WebSocket connection to Google Colab's
// official /colab/ssh endpoint, multiplexing remote shell control and HTTP forwarding.
type SSHTunnel struct {
	mu         sync.Mutex
	client     *ssh.Client
	ws         *websocket.Conn
	connCancel context.CancelFunc
	transport  *http.Transport
	httpClient *http.Client
	targetPort int
	closed     bool
	alive      atomic.Bool
}

func dialColabSSH(ctx context.Context, proxyURL, proxyToken string, targetPort int) (*SSHTunnel, error) {
	if targetPort <= 0 {
		targetPort = 8000
	}

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate ed25519 key: %w", err)
	}
	signer, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		return nil, fmt.Errorf("create ssh signer: %w", err)
	}
	sshPub, err := ssh.NewPublicKey(pub)
	if err != nil {
		return nil, fmt.Errorf("create ssh pubkey: %w", err)
	}
	pubkeyHeader := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(sshPub)))

	parsed, err := url.Parse(proxyURL)
	if err != nil {
		return nil, fmt.Errorf("parse proxy url: %w", err)
	}
	scheme := "wss"
	if parsed.Scheme == "http" || parsed.Scheme == "ws" {
		scheme = "ws"
	}
	wsURL := fmt.Sprintf("%s://%s/colab/ssh?colab-runtime-proxy-token=%s&colab-client-agent=colab-cli&colab-client-agent=ssh-mode-proxy",
		scheme, parsed.Host, url.QueryEscape(proxyToken))

	dialCtx, dialCancel := context.WithTimeout(ctx, 30*time.Second)
	defer dialCancel()

	hdr := http.Header{}
	hdr.Set("X-Colab-Ssh-Pubkey", pubkeyHeader)
	hdr.Set("X-Colab-Client-Agent", "colab-cli")

	ws, resp, err := websocket.Dial(dialCtx, wsURL, &websocket.DialOptions{HTTPHeader: hdr})
	if err != nil {
		extra := ""
		if resp != nil {
			var body []byte
			if resp.Body != nil {
				body, _ = io.ReadAll(io.LimitReader(resp.Body, 4096))
				_ = resp.Body.Close()
			}
			extra = fmt.Sprintf(" (HTTP %d: %s)", resp.StatusCode, cleanErrorBody(body, 180))
		}
		return nil, fmt.Errorf("dial /colab/ssh%s: %w", extra, err)
	}
	// Disable default 32 KiB read limit so large SSH frames and multimodal responses flow cleanly.
	ws.SetReadLimit(-1)

	connCtx, connCancel := context.WithCancel(context.Background())
	wsNetConn := websocket.NetConn(connCtx, ws, websocket.MessageBinary)

	sshCfg := &ssh.ClientConfig{
		User:            "root",
		Auth:            []ssh.AuthMethod{ssh.PublicKeys(signer)},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), // Transport authenticated via TLS + Colab proxy token
	}

	// ssh.NewClientConn has no deadline of its own, so bound the handshake on the transport:
	// it fails after sshHandshakeTimeout or as soon as the caller cancels ctx.
	_ = wsNetConn.SetDeadline(time.Now().Add(sshHandshakeTimeout))
	stopOnCancel := context.AfterFunc(ctx, connCancel)
	c, chans, reqs, err := ssh.NewClientConn(wsNetConn, "colab-runtime:22", sshCfg)
	if !stopOnCancel() && err == nil {
		// ctx was canceled right as the handshake completed.
		_ = c.Close()
		err = ctx.Err()
	}
	if err != nil {
		connCancel()
		_ = ws.Close(websocket.StatusNormalClosure, "ssh handshake failed")
		return nil, fmt.Errorf("ssh handshake: %w", err)
	}
	_ = wsNetConn.SetDeadline(time.Time{})

	sshClient := ssh.NewClient(c, chans, reqs)
	t := &SSHTunnel{
		client:     sshClient,
		ws:         ws,
		connCancel: connCancel,
		targetPort: targetPort,
	}
	t.alive.Store(true)
	t.transport = &http.Transport{
		DialContext: func(reqCtx context.Context, _, _ string) (net.Conn, error) {
			return t.dialTarget(reqCtx)
		},
		MaxIdleConns:          32,
		MaxIdleConnsPerHost:   32,
		IdleConnTimeout:       90 * time.Second,
		ResponseHeaderTimeout: 0, // Support long reasoning / image / video generation
	}
	t.httpClient = &http.Client{Transport: t.transport}

	// Flip alive immediately when the underlying SSH/WebSocket transport closes.
	safeGo(func() {
		_ = sshClient.Wait()
		t.alive.Store(false)
	}, func(any) {
		t.alive.Store(false)
	})
	safeGo(func() { t.keepaliveLoop(connCtx) }, func(any) { t.Close() })
	return t, nil
}

func (t *SSHTunnel) keepaliveLoop(ctx context.Context) {
	ticker := time.NewTicker(sshKeepaliveInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if !t.probeAlive(sshKeepaliveTimeout) {
				t.Close()
				return
			}
		}
	}
}

// probeAlive sends an SSH keepalive bounded by timeout so a blackholed WebSocket
// cannot hang indefinitely.
func (t *SSHTunnel) probeAlive(timeout time.Duration) bool {
	t.mu.Lock()
	c := t.client
	closed := t.closed
	t.mu.Unlock()
	if closed || c == nil {
		t.alive.Store(false)
		return false
	}
	errCh := make(chan error, 1)
	safeGo(func() {
		_, _, err := c.SendRequest("keepalive@openssh.com", true, nil)
		errCh <- err
	}, func(r any) {
		errCh <- fmt.Errorf("ssh keepalive panic: %v", r)
	})
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case err := <-errCh:
		if err != nil {
			t.alive.Store(false)
			return false
		}
		return true
	case <-timer.C:
		t.alive.Store(false)
		return false
	}
}

func (t *SSHTunnel) dialTarget(ctx context.Context) (net.Conn, error) {
	t.mu.Lock()
	c := t.client
	closed := t.closed
	port := t.targetPort
	t.mu.Unlock()
	if closed || c == nil {
		return nil, fmt.Errorf("ssh tunnel closed")
	}
	return c.DialContext(ctx, "tcp", fmt.Sprintf("127.0.0.1:%d", port))
}

func (t *SSHTunnel) HTTPClient() *http.Client {
	return t.httpClient
}

// SetTargetPort switches the remote loopback port forwarded over this live SSH tunnel,
// allowing hot model/engine switches (e.g. vLLM :8000 <-> Ollama :11434) without redialing SSH.
func (t *SSHTunnel) SetTargetPort(port int) {
	if port <= 0 {
		port = 8000
	}
	t.mu.Lock()
	changed := t.targetPort != port
	t.targetPort = port
	tr := t.transport
	t.mu.Unlock()
	if changed && tr != nil {
		tr.CloseIdleConnections()
	}
}

// IsAlive reports tunnel health in O(1) without adding an SSH round-trip on hot paths;
// background ssh.Client.Wait and bounded keepaliveLoop flip alive immediately on drop.
func (t *SSHTunnel) IsAlive() bool {
	return t.alive.Load()
}

// appendTailBounded appends s to b while keeping at most maxBytes of recent output.
func appendTailBounded(b *bytes.Buffer, s string, maxBytes int) {
	b.WriteString(s)
	b.WriteByte('\n')
	if b.Len() > maxBytes {
		excess := b.Len() - maxBytes
		data := append([]byte(nil), b.Bytes()[excess:]...)
		b.Reset()
		b.Write(data)
	}
}

func (t *SSHTunnel) RunCommand(ctx context.Context, cmd string, onLine func(string)) (string, error) {
	t.mu.Lock()
	c := t.client
	closed := t.closed
	t.mu.Unlock()
	if closed || c == nil {
		return "", fmt.Errorf("ssh tunnel closed")
	}
	sess, err := c.NewSession()
	if err != nil {
		return "", fmt.Errorf("open ssh session: %w", err)
	}
	defer sess.Close()

	stdout, err := sess.StdoutPipe()
	if err != nil {
		return "", err
	}
	stderr, err := sess.StderrPipe()
	if err != nil {
		return "", err
	}
	if err := sess.Start(cmd); err != nil {
		return "", fmt.Errorf("start remote command: %w", err)
	}

	var outBuf bytes.Buffer
	var outMu sync.Mutex
	var wg sync.WaitGroup
	readPipe := func(r io.Reader) {
		defer wg.Done()
		br := bufio.NewReaderSize(r, 32*1024)
		var lineBuf bytes.Buffer
		flushLine := func() {
			trimmed := strings.TrimRight(lineBuf.String(), "\r\n")
			lineBuf.Reset()
			if trimmed == "" {
				return
			}
			outMu.Lock()
			appendTailBounded(&outBuf, trimmed, maxCmdOutputBytes)
			outMu.Unlock()
			if onLine != nil {
				onLine(trimmed)
			}
		}
		buf := make([]byte, 4096)
		for {
			n, readErr := br.Read(buf)
			for i := 0; i < n; i++ {
				ch := buf[i]
				if ch == '\n' || ch == '\r' {
					flushLine()
					continue
				}
				if lineBuf.Len() < 8192 {
					lineBuf.WriteByte(ch)
				}
			}
			if readErr != nil {
				flushLine()
				return
			}
		}
	}
	wg.Add(2)
	safeGo(func() { readPipe(stdout) }, nil)
	safeGo(func() { readPipe(stderr) }, nil)

	done := make(chan error, 1)
	safeGo(func() {
		wg.Wait()
		done <- sess.Wait()
	}, func(r any) {
		done <- fmt.Errorf("ssh session panic: %v", r)
	})

	select {
	case <-ctx.Done():
		_ = sess.Signal(ssh.SIGKILL)
		_ = sess.Close()
		select {
		case <-done:
		case <-time.After(500 * time.Millisecond):
		}
		outMu.Lock()
		out := outBuf.String()
		outMu.Unlock()
		return out, ctx.Err()
	case err := <-done:
		outMu.Lock()
		out := outBuf.String()
		outMu.Unlock()
		return out, err
	}
}

// ProbeHardware queries live GPU metrics (via nvidia-smi) or falls back to CPU/RAM metrics.
func (t *SSHTunnel) ProbeHardware(ctx context.Context) (*HardwareInfo, error) {
	probeCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()

	const cmd = `if command -v nvidia-smi >/dev/null 2>&1; then ` +
		`nvidia-smi --query-gpu=name,memory.total,memory.used,utilization.gpu,temperature.gpu --format=csv,noheader,nounits 2>/dev/null | head -n 1; ` +
		`else echo "CPU:$(nproc):$(awk '/MemTotal/{print int($2/1024)}' /proc/meminfo)"; fi`

	out, err := t.RunCommand(probeCtx, cmd, nil)
	if err != nil && strings.TrimSpace(out) == "" {
		return nil, err
	}
	line := strings.TrimSpace(out)
	if line == "" {
		return nil, fmt.Errorf("empty hardware probe output")
	}
	if strings.HasPrefix(line, "CPU:") {
		parts := strings.Split(line, ":")
		info := &HardwareInfo{DeviceName: "CPU"}
		if len(parts) >= 2 {
			info.CPUCores, _ = strconv.Atoi(strings.TrimSpace(parts[1]))
		}
		if len(parts) >= 3 {
			info.RAMTotalMB, _ = strconv.Atoi(strings.TrimSpace(parts[2]))
		}
		if info.CPUCores > 0 {
			info.DeviceName = fmt.Sprintf("CPU (%d cores · %.0f GB RAM)", info.CPUCores, float64(info.RAMTotalMB)/1024.0)
		}
		return info, nil
	}

	parts := strings.Split(line, ",")
	if len(parts) < 5 {
		return &HardwareInfo{DeviceName: line}, nil
	}
	total, _ := strconv.Atoi(strings.TrimSpace(parts[1]))
	used, _ := strconv.Atoi(strings.TrimSpace(parts[2]))
	util, _ := strconv.Atoi(strings.TrimSpace(parts[3]))
	temp, _ := strconv.Atoi(strings.TrimSpace(parts[4]))
	return &HardwareInfo{
		DeviceName:  strings.TrimSpace(parts[0]),
		VRAMTotalMB: total,
		VRAMUsedMB:  used,
		UtilPct:     util,
		TempC:       temp,
	}, nil
}

func (t *SSHTunnel) Close() {
	t.alive.Store(false)
	t.mu.Lock()
	if t.closed {
		t.mu.Unlock()
		return
	}
	t.closed = true
	c := t.client
	ws := t.ws
	tr := t.transport
	cancel := t.connCancel
	t.client = nil
	t.ws = nil
	t.mu.Unlock()

	if tr != nil {
		tr.CloseIdleConnections()
	}
	if cancel != nil {
		cancel()
	}
	if c != nil {
		_ = c.Close()
	}
	if ws != nil {
		_ = ws.Close(websocket.StatusNormalClosure, "shutdown")
	}
}
