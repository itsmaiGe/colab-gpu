package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

const (
	runnerVLLM   = "vllm"
	runnerSGLang = "sglang"
	runnerOllama = "ollama"
	runnerCustom = "custom"

	modalityChat  = "chat"
	modalityImage = "image"

	remotePIDFile    = "/tmp/colab_runner.pid" // process group of the serving engine
	remoteLaunchFile = "/tmp/colab_launch.pid" // process group of the launcher (install / download)
	remoteLogFile    = "/tmp/colab_runner.log"
	remotePrefetch   = "/tmp/colab_prefetch.log" // stderr of the parallel weight download
)

// VMSpec describes a Stage-1 Colab GPU/CPU instance allocation request.
type VMSpec struct {
	GPU         string `json:"gpu"`
	IdleMinutes *int   `json:"idle_minutes,omitempty"`
}

// ValidateAndNormalize validates VMSpec and applies default GPU selection.
func (s *VMSpec) ValidateAndNormalize(defaultGPU string) error {
	s.GPU = strings.ToUpper(strings.TrimSpace(s.GPU))
	if s.GPU == "" {
		s.GPU = strings.ToUpper(strings.TrimSpace(defaultGPU))
	}
	if s.GPU == "" {
		s.GPU = "AUTO"
	}
	if _, ok := lookupGPUSpec(s.GPU); !ok {
		return fmt.Errorf("unsupported gpu target %q", s.GPU)
	}
	if s.IdleMinutes != nil && *s.IdleMinutes < 0 {
		return errors.New("idle_minutes must be >= 0")
	}
	return nil
}

// ModelSpec describes a Stage-2 model/workload launch or hot-switch request on a live Colab VM.
type ModelSpec struct {
	Runner    string `json:"runner"`
	Model     string `json:"model,omitempty"`
	Command   string `json:"command,omitempty"`
	Port      int    `json:"port,omitempty"`
	Modality  string `json:"modality,omitempty"`
	ExtraArgs string `json:"extra_args,omitempty"`
	HFToken   string `json:"hf_token,omitempty"`
}

// LiveModel represents one real running model discovered on the Colab server.
type LiveModel struct {
	PublicID   string `json:"id"`          // e.g. "colab/Qwen/Qwen3-32B"
	UpstreamID string `json:"upstream_id"` // e.g. "Qwen/Qwen3-32B"
	Type       string `json:"type"`        // "openai" or "openai-image"
}

func normalizeRunner(r string) string {
	switch r = strings.ToLower(strings.TrimSpace(r)); r {
	case "":
		return runnerVLLM
	case runnerVLLM, runnerSGLang, runnerOllama, runnerCustom:
		return r
	default:
		return ""
	}
}

func normalizeModality(m string) string {
	switch strings.ToLower(strings.TrimSpace(m)) {
	case modalityImage, modelTypeOpenAIImage:
		return modalityImage
	default:
		return modalityChat
	}
}

func modelTypeForModality(modality string) string {
	if normalizeModality(modality) == modalityImage {
		return modelTypeOpenAIImage
	}
	return modelTypeOpenAI
}

func defaultPortForRunner(runner string) int {
	if runner == runnerOllama {
		return 11434
	}
	return 8000
}

// ValidateAndNormalize validates ModelSpec and fills safe defaults.
func (s *ModelSpec) ValidateAndNormalize() error {
	s.Runner = normalizeRunner(s.Runner)
	if s.Runner == "" {
		return errors.New("runner must be one of: vllm, sglang, ollama, custom")
	}
	s.Modality = normalizeModality(s.Modality)
	s.Model = strings.TrimSpace(s.Model)
	s.Command = strings.TrimSpace(s.Command)
	s.ExtraArgs = strings.TrimSpace(s.ExtraArgs)
	s.HFToken = strings.TrimSpace(s.HFToken)

	if s.Port <= 0 {
		s.Port = defaultPortForRunner(s.Runner)
	}
	if s.Port < 1 || s.Port > 65535 {
		return errors.New("port must be between 1 and 65535")
	}
	if strings.ContainsFunc(s.HFToken, func(r rune) bool { return r <= ' ' || r == 0x7f }) {
		return errors.New("HF token must not contain whitespace or control characters")
	}

	switch s.Runner {
	case runnerVLLM, runnerSGLang, runnerOllama:
		if s.Model == "" {
			return fmt.Errorf("model ID is required for %s runner", s.Runner)
		}
		if strings.ContainsAny(s.Model, "\r\n\x00") {
			return errors.New("model ID contains invalid control characters")
		}
		if s.Runner == runnerOllama {
			s.ExtraArgs = "" // `ollama serve` takes no model flags
		}
		if s.ExtraArgs != "" {
			if _, err := splitSafeArgs(s.ExtraArgs); err != nil {
				return fmt.Errorf("invalid extra_args: %w", err)
			}
		}
	case runnerCustom:
		if s.Command == "" {
			return errors.New("startup command is required for custom runner")
		}
		if strings.ContainsRune(s.Command, '\x00') {
			return errors.New("startup command contains null byte")
		}
	}
	return nil
}

// buildStopRunnerScript terminates the launcher (a still-running install or download) and the
// managed model server, each with its entire process group (including vLLM/SGLang GPU workers),
// so VRAM is cleanly reclaimed and nothing started by a canceled load can come up later.
func buildStopRunnerScript() string {
	return fmt.Sprintf(`stop_group() {
  [ -f "$1" ] || return 0
  OLD=$(tr -dc '0-9' < "$1" 2>/dev/null || true)
  if [ -n "$OLD" ] && [ "$OLD" -gt 1 ] 2>/dev/null && [ "$OLD" != "$$" ]; then
    kill -TERM -"$OLD" 2>/dev/null || true
    kill -TERM "$OLD" 2>/dev/null || true
    for _ in 1 2 3 4 5 6 7 8 9 10; do
      kill -0 "$OLD" 2>/dev/null || break
      sleep 0.5
    done
    kill -KILL -"$OLD" 2>/dev/null || true
    kill -KILL "$OLD" 2>/dev/null || true
    sleep 1
  fi
  rm -f "$1"
}
stop_group %s
stop_group %s
`, remoteLaunchFile, remotePIDFile)
}

// hfRepoIDPattern matches a Hugging Face "org/name" repo ID (not a local path or URL).
var hfRepoIDPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*/[A-Za-z0-9][A-Za-z0-9._-]*$`)

// shouldPrefetchWeights reports whether the model weights can be downloaded in parallel with
// the engine install. Only plain Hub repos on the default revision qualify: when the user
// overrides where or how weights are loaded, the engine is left to download them itself.
func shouldPrefetchWeights(spec ModelSpec) bool {
	if spec.Runner != runnerVLLM && spec.Runner != runnerSGLang {
		return false
	}
	if !hfRepoIDPattern.MatchString(spec.Model) {
		return false
	}
	for _, flag := range []string{"--revision", "--load-format", "--load_format", "--download-dir", "--download_dir"} {
		if strings.Contains(spec.ExtraArgs, flag) {
			return false
		}
	}
	return true
}

// prefetchWeightsPy downloads exactly the weight shards listed in the safetensors index (or the
// root *.safetensors files) plus small root config/tokenizer files into the default Hugging Face
// cache, which vLLM and SGLang reuse without downloading again. It never fetches more than the
// engine would (no original/ checkpoints, no duplicate consolidated files, no *.bin), and it
// always exits 0: anything it misses is simply downloaded by the engine as before.
const prefetchWeightsPy = `import json, os, sys, time
t0 = time.time()
repo = sys.argv[1]
try:
    import huggingface_hub.file_download, huggingface_hub.hf_api, huggingface_hub._snapshot_download
    try:
        import hf_xet
    except Exception:
        pass
    from huggingface_hub import HfApi, hf_hub_download, snapshot_download
    root = [f for f in HfApi().list_repo_files(repo) if "/" not in f]
    if "model.safetensors.index.json" in root:
        with open(hf_hub_download(repo, "model.safetensors.index.json")) as fh:
            weights = sorted(set(json.load(fh).get("weight_map", {}).values()))
    else:
        weights = [f for f in root if f.endswith(".safetensors")]
        if len(weights) > 1:
            weights = [f for f in weights if not f.startswith("consolidated")] or weights
    if not weights:
        print("[colab-gpu] Weight prefetch skipped (no safetensors); the engine downloads the model itself", flush=True)
        sys.exit(0)
    small = (".json", ".model", ".txt", ".tiktoken", ".jinja", ".py")
    path = snapshot_download(repo, allow_patterns=weights + [f for f in root if f.endswith(small)], max_workers=16)
    size = sum(os.path.getsize(os.path.join(path, f)) for f in weights if os.path.exists(os.path.join(path, f)))
    print("[colab-gpu] Weights ready: %d files, %.1f GB in %ds" % (len(weights), size / 1e9, time.time() - t0), flush=True)
except SystemExit:
    raise
except BaseException as e:
    msg = (str(e).strip().splitlines() or [type(e).__name__])[0][:160]
    print("[colab-gpu] Weight prefetch incomplete (%s); the engine downloads the rest itself" % msg, flush=True)
`

// writePrefetchStart starts the parallel weight download in the launcher's process group, so
// stopping the launcher also stops the download. writePrefetchWait joins it before the engine
// starts, so the engine finds the weights in the cache and two writers never share one file.
func writePrefetchStart(b *strings.Builder, spec ModelSpec) {
	if !shouldPrefetchWeights(spec) {
		return
	}
	fmt.Fprintf(b, ": > %s\n", remotePrefetch)
	b.WriteString("PREFETCH_PID=''\n")
	b.WriteString("if command -v python3 >/dev/null 2>&1; then\n")
	b.WriteString("  echo '[colab-gpu] Downloading weights in parallel with engine setup...'\n")
	fmt.Fprintf(b, "  HF_HUB_DISABLE_PROGRESS_BARS=1 python3 -c %s %s 2>>%s < /dev/null &\n",
		shellQuote(prefetchWeightsPy), shellQuote(spec.Model), remotePrefetch)
	b.WriteString("  PREFETCH_PID=$!\n")
	b.WriteString("fi\n")
}

func writePrefetchWait(b *strings.Builder, spec ModelSpec) {
	if !shouldPrefetchWeights(spec) {
		return
	}
	b.WriteString("if [ -n \"$PREFETCH_PID\" ]; then wait \"$PREFETCH_PID\" || true; fi\n")
}

// launchCommand wraps a runner script so the whole launcher runs in its own session and
// process group (when setsid is available). Stopping that group ends a canceled or timed-out
// load together with every installer or download it spawned.
func launchCommand(script string) string {
	run := `"${SHELL:-sh}" -c ` + shellQuote(script)
	return "if setsid -w true 2>/dev/null; then exec setsid -w " + run + "; else exec " + run + "; fi"
}

// buildRunnerScript constructs an idempotent, session-isolated, PID-tracked remote shell script
// that stops any prior launcher and model process, installs the chosen engine (if absent), and
// launches the new workload in the background inside its own process group.
// The HuggingFace token is only exported into the launcher's environment (inherited by the
// engine); it is never written to disk on the VM.
func buildRunnerScript(spec ModelSpec, assignedGPU string) (string, error) {
	var b strings.Builder
	b.WriteString("set -e\n")
	b.WriteString(buildStopRunnerScript())
	fmt.Fprintf(&b, "echo $$ > %s; trap 'rm -f %s' EXIT\n", remoteLaunchFile, remoteLaunchFile)
	fmt.Fprintf(&b, ": > %s\n", remoteLogFile)

	if spec.HFToken != "" {
		q := shellQuote(spec.HFToken)
		fmt.Fprintf(&b, "export HF_TOKEN=%s HUGGING_FACE_HUB_TOKEN=%s\n", q, q)
	}

	b.WriteString("LAUNCH=nohup; command -v setsid >/dev/null 2>&1 && LAUNCH=setsid\n")
	// Xet high-performance mode raises Hub download concurrency for the prefetch and the engine.
	b.WriteString("export HF_XET_HIGH_PERFORMANCE=1\n")
	writePrefetchStart(&b, spec)

	switch spec.Runner {
	case runnerVLLM:
		// Report prefix-cache hits in usage.prompt_tokens_details so CPA/Keeper can show cache rates.
		extraRaw := withDefaultFlag(spec.ExtraArgs, "--enable-prompt-tokens-details")
		// Tesla T4 (Turing SM 7.5) lacks bfloat16; auto-default to float16 unless user overrides --dtype.
		if strings.EqualFold(strings.TrimSpace(assignedGPU), "T4") {
			extraRaw = withDefaultFlag(extraRaw, "--dtype", "half")
		}
		extra, err := quoteSafeArgs(extraRaw)
		if err != nil {
			return "", err
		}
		b.WriteString("if ! command -v vllm >/dev/null 2>&1; then\n")
		b.WriteString("  echo '[colab-gpu] Installing vLLM...'\n")
		b.WriteString("  if ! command -v uv >/dev/null 2>&1; then pip install -q uv; fi\n")
		b.WriteString("  uv pip install --system -q vllm\n")
		b.WriteString("fi\n")
		writePrefetchWait(&b, spec)
		fmt.Fprintf(&b, "$LAUNCH vllm serve %s --host 127.0.0.1 --port %d %s > %s 2>&1 < /dev/null &\n",
			shellQuote(spec.Model), spec.Port, extra, remoteLogFile)
		fmt.Fprintf(&b, "echo $! > %s\n", remotePIDFile)

	case runnerSGLang:
		extra, err := quoteSafeArgs(withDefaultFlag(spec.ExtraArgs, "--enable-cache-report"))
		if err != nil {
			return "", err
		}
		b.WriteString("if ! python3 -c 'import sglang' >/dev/null 2>&1; then\n")
		b.WriteString("  echo '[colab-gpu] Installing SGLang...'\n")
		b.WriteString("  if ! command -v uv >/dev/null 2>&1; then pip install -q uv; fi\n")
		b.WriteString("  uv pip install --system -q 'sglang[all]'\n")
		b.WriteString("fi\n")
		writePrefetchWait(&b, spec)
		fmt.Fprintf(&b, "$LAUNCH python3 -m sglang.launch_server --model-path %s --host 127.0.0.1 --port %d %s > %s 2>&1 < /dev/null &\n",
			shellQuote(spec.Model), spec.Port, extra, remoteLogFile)
		fmt.Fprintf(&b, "echo $! > %s\n", remotePIDFile)

	case runnerOllama:
		b.WriteString("if ! command -v ollama >/dev/null 2>&1; then\n")
		b.WriteString("  if ! command -v zstd >/dev/null 2>&1; then\n")
		b.WriteString("    echo '[colab-gpu] Installing zstd...'\n")
		b.WriteString("    SUDO=''; [ \"$(id -u)\" -ne 0 ] && command -v sudo >/dev/null 2>&1 && SUDO=sudo\n")
		b.WriteString("    $SUDO apt-get update -qq && DEBIAN_FRONTEND=noninteractive $SUDO apt-get install -y -qq zstd\n")
		b.WriteString("  fi\n")
		b.WriteString("  echo '[colab-gpu] Installing Ollama...'\n")
		b.WriteString("  curl -fsSL https://ollama.com/install.sh | sh\n")
		b.WriteString("fi\n")
		b.WriteString("OLLAMA_LIB_ENV=''\n")
		// On Tesla T4 (Turing SM 7.5) with CUDA 13 drivers (e.g. Google Colab), Ollama's cuda_v13
		// llama-server backend hangs during warmup; cuda_v12 runs natively at full GPU speed.
		if strings.EqualFold(strings.TrimSpace(assignedGPU), "T4") {
			b.WriteString("if [ -d /usr/local/lib/ollama/cuda_v12 ]; then OLLAMA_LIB_ENV='OLLAMA_LLM_LIBRARY=cuda_v12'; fi\n")
		}
		fmt.Fprintf(&b, "env $OLLAMA_LIB_ENV OLLAMA_HOST=127.0.0.1:%d $LAUNCH ollama serve > %s 2>&1 < /dev/null &\n", spec.Port, remoteLogFile)
		fmt.Fprintf(&b, "OPID=$!; echo \"$OPID\" > %s\n", remotePIDFile)
		fmt.Fprintf(&b, "READY=0; for _ in $(seq 1 30); do kill -0 \"$OPID\" 2>/dev/null || { tail -n 30 %s; exit 1; }; if curl -sf http://127.0.0.1:%d/api/tags >/dev/null; then READY=1; break; fi; sleep 1; done\n", remoteLogFile, spec.Port)
		fmt.Fprintf(&b, "if [ \"$READY\" -ne 1 ]; then echo '[colab-gpu] Ollama server failed to become ready'; tail -n 30 %s; exit 1; fi\n", remoteLogFile)
		fmt.Fprintf(&b, "echo '[colab-gpu] Pulling Ollama model...'\n")
		fmt.Fprintf(&b, "OLLAMA_HOST=127.0.0.1:%d ollama pull %s\n", spec.Port, shellQuote(spec.Model))

	case runnerCustom:
		fmt.Fprintf(&b, "$LAUNCH sh -c %s > %s 2>&1 < /dev/null &\n", shellQuote(spec.Command), remoteLogFile)
		fmt.Fprintf(&b, "echo $! > %s\n", remotePIDFile)

	default:
		return "", fmt.Errorf("unsupported runner %q", spec.Runner)
	}

	b.WriteString("sleep 1\n")
	fmt.Fprintf(&b, "PID=$(cat %s 2>/dev/null || true)\n", remotePIDFile)
	fmt.Fprintf(&b, "if [ -z \"$PID\" ] || ! kill -0 \"$PID\" 2>/dev/null; then tail -n 30 %s; exit 1; fi\n", remoteLogFile)
	b.WriteString("echo \"[colab-gpu] Process started (PID $PID)\"\n")
	return b.String(), nil
}

// withDefaultFlag appends flag (and its value, if any) unless the user already set it in extra.
func withDefaultFlag(extra, flag string, value ...string) string {
	if strings.Contains(extra, flag) {
		return extra
	}
	return strings.TrimSpace(strings.Join(append([]string{extra, flag}, value...), " "))
}

// DiscoverModels queries the running OpenAI-compatible server inside Colab via /v1/models
// and maps every real model ID to CPA's public "colab/<id>" namespace.
// For custom runners without /v1/models, falls back to GET /health requiring HTTP 2xx.
func DiscoverModels(ctx context.Context, client *http.Client, runner, fallbackModel, modality string) ([]LiveModel, bool) {
	modelType := modelTypeForModality(modality)
	probeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// 1. Query OpenAI-standard GET /v1/models.
	req, err := http.NewRequestWithContext(probeCtx, http.MethodGet, "http://colab.local/v1/models", nil)
	if err == nil {
		resp, err := client.Do(req)
		if err == nil {
			body, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
			_ = resp.Body.Close()
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				var parsed struct {
					Data []struct {
						ID string `json:"id"`
					} `json:"data"`
				}
				if json.Unmarshal(body, &parsed) == nil && len(parsed.Data) > 0 {
					models := make([]LiveModel, 0, len(parsed.Data))
					seen := make(map[string]struct{}, len(parsed.Data))
					for _, item := range parsed.Data {
						id := strings.TrimSpace(item.ID)
						if id == "" {
							continue
						}
						pub := publicModelID(id)
						if _, dup := seen[pub]; dup {
							continue
						}
						seen[pub] = struct{}{}
						models = append(models, LiveModel{
							PublicID:   pub,
							UpstreamID: id,
							Type:       modelType,
						})
					}
					if len(models) > 0 {
						return models, true
					}
				}
			}
		}
	}

	// 2. Strict 2xx /health fallback ONLY for custom servers that do not expose /v1/models.
	if normalizeRunner(runner) == runnerCustom {
		hReq, err := http.NewRequestWithContext(probeCtx, http.MethodGet, "http://colab.local/health", nil)
		if err == nil {
			resp, err := client.Do(hReq)
			if err == nil {
				_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
				_ = resp.Body.Close()
				if resp.StatusCode >= 200 && resp.StatusCode < 300 {
					return fallbackLiveModels(fallbackModel, modelType), true
				}
			}
		}
	}
	return nil, false
}

func fallbackLiveModels(declared, modelType string) []LiveModel {
	declared = strings.TrimSpace(declared)
	if declared == "" {
		return nil
	}
	parts := strings.Split(declared, ",")
	out := make([]LiveModel, 0, len(parts))
	seen := make(map[string]struct{}, len(parts))
	for _, p := range parts {
		id := strings.TrimSpace(p)
		if id == "" {
			continue
		}
		pub := publicModelID(id)
		if _, dup := seen[pub]; dup {
			continue
		}
		seen[pub] = struct{}{}
		out = append(out, LiveModel{
			PublicID:   pub,
			UpstreamID: strings.TrimPrefix(id, providerID+"/"),
			Type:       modelType,
		})
	}
	return out
}

// publicModelID ensures exactly one "colab/" prefix.
func publicModelID(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if strings.HasPrefix(strings.ToLower(raw), providerID+"/") {
		return providerID + "/" + strings.TrimPrefix(raw[len(providerID)+1:], "/")
	}
	return providerID + "/" + raw
}

// shellQuote wraps s in POSIX single quotes so it cannot be interpreted by sh.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// splitSafeArgs parses whitespace/quoted CLI flags and rejects shell control operators.
func splitSafeArgs(input string) ([]string, error) {
	if strings.ContainsAny(input, "\r\n\x00`|;&<>") || strings.Contains(input, "$(") {
		return nil, errors.New("shell operators are not allowed in extra_args; use the custom runner for shell commands")
	}
	var args []string
	var cur strings.Builder
	var quote rune
	inToken := false

	for _, r := range input {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				cur.WriteRune(r)
			}
		case r == '\'' || r == '"':
			quote = r
			inToken = true
		case r == ' ' || r == '\t':
			if inToken {
				args = append(args, cur.String())
				cur.Reset()
				inToken = false
			}
		default:
			cur.WriteRune(r)
			inToken = true
		}
	}
	if quote != 0 {
		return nil, errors.New("unterminated quote in extra_args")
	}
	if inToken {
		args = append(args, cur.String())
	}
	return args, nil
}

func quoteSafeArgs(input string) (string, error) {
	if strings.TrimSpace(input) == "" {
		return "", nil
	}
	args, err := splitSafeArgs(input)
	if err != nil {
		return "", err
	}
	quoted := make([]string, len(args))
	for i, a := range args {
		quoted[i] = shellQuote(a)
	}
	return strings.Join(quoted, " "), nil
}
