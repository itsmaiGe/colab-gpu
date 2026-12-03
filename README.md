# cpa-plugin-colab-gpu

Native [CLIProxyAPI v8](https://github.com/router-for-me/CLIProxyAPI) plugin that turns on-demand Google Colab GPU runtimes (G4 / A100 / H100 / L4 / T4 / CPU) into first-class OpenAI-compatible endpoints inside CPA — over Google's official `/colab/ssh` WebSocket tunnel, with **zero ngrok**, **zero third-party tunnels**, and **zero ghost models when stopped**.

## Features

- **Two-Stage Lifecycle (Boot GPU First → Load / Hot-Switch Models)**:
  1. **Start Instance** (`POST /v0/management/colab/vm/start`): Pick a GPU tier (or `AUTO`) and boot the Colab VM immediately to confirm real allocated GPU hardware & VRAM — no model required upfront.
  2. **Load / Hot-Switch / Unload Model** (`POST /v0/management/colab/model/start` & `model/stop`): Launch `vLLM`, `SGLang`, `Ollama`, or `Custom` commands on the live VM, hot-switch between models/engines without releasing your GPU allocation, and keep your GPU online if a model fails to load.
- **100% Dynamic Model Catalog**: Automatically discovers real running models from `GET /v1/models` and registers them in CPA as `colab/<model>`. When unloaded or stopped (manual or idle auto-shutdown), every `colab/*` model disappears immediately from `/v1/models` and CPA System Info.
- **Official `/colab/ssh` Tunnel**: Uses ephemeral `ed25519` keys over Colab's encrypted SSH-over-WebSocket transport (`direct-tcpip` multiplexing) with dynamic port switching, auto-reconnect, and zero exposed ports.
- **Idle Auto-Shutdown & Orphan Cleanup**: Lock-free activity tracking with in-flight request protection automatically destroys idle Colab VMs to protect Compute Units.
- **Usage Analytics & Session History**: Automatically records each completed VM session (GPU hardware, all models loaded/switched, runtime duration, and CU consumed) to `state_dir/usage_history.json` (`0600`) and renders a zero-dependency full-year GitHub-style daily Compute Units heatmap alongside collapsible per-session details.
- **Native CPA Design System & Quota Integration**: Adopts CPA's live stylesheet, themes, and native component classes directly for a lightweight, bilingual (`zh-CN` / `en`) panel, publishes the official Colab SVG logo across CPA menus and Auth/Quota views, reports live Compute Units balance directly to CPA Quota Management, and includes an embedded holographic GPU card easter egg for top-tier allocations (`G4` / `A100` / `H100`).
- **Authenticated Generic Proxy**: `POST /v0/management/colab/proxy?path=/v1/audio/speech` forwards any non-chat HTTP path directly to the active Colab runtime.

## Build

Requires Go 1.24+ with `CGO_ENABLED=1` matching the target CPA host architecture (e.g. `linux/amd64`):

```bash
CGO_ENABLED=1 go build -buildmode=c-shared -trimpath -ldflags="-s -w" -o colab-gpu.so .
rm -f colab-gpu.h
```

Copy `colab-gpu.so` into CPA's `plugins/` directory and enable it in `config.yaml`:

```yaml
plugins:
  enabled: true
  dir: ./plugins
  configs:
    colab-gpu:
      enabled: true
      priority: 20
      config:
        default_gpu: AUTO
        idle_shutdown_minutes: 20
        state_dir: /CLIProxyAPI/plugins/.colab-gpu
```

## Security

- Google OAuth tokens are stored exclusively under `state_dir/oauth.json` (`0700` dir, `0600` file) and never written into CPA's `auths/` directory or rendered into the browser panel.
- HuggingFace tokens passed per launch are injected via a transient `0600` env file inside the Colab VM and unlinked immediately after process startup.
- All management actions require CPA's Management API Bearer key.

## License

MIT
