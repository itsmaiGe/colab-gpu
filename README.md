# colab-gpu

[CLIProxyAPI](https://github.com/router-for-me/CLIProxyAPI)（下称 CPA）v8 的原生插件。它按需申请 Google Colab 的 GPU 运行时，在上面启动 vLLM、SGLang、Ollama 或自定义的模型服务，再把模型注册到 CPA，作为 OpenAI 兼容接口使用。

本项目不是 Google 的官方产品，与 Google 没有关联。

## 功能

- 分两步使用：先开机（申请 GPU），确认实际分配到的显卡和显存后，再加载模型；不关机也可以换模型或卸载模型。
- 支持的显卡选项：`G4`、`A100_HM`、`A100`、`H100`、`L4`、`T4`、`CPU`，以及 `AUTO`（依次尝试 G4 → A100_HM → A100 → H100）。
- 支持的引擎：`vllm`、`sglang`、`ollama`、`custom`（自定义启动命令）。
- 模型列表来自运行中服务的 `/v1/models`，以 `colab/<模型名>` 注册到 CPA；关机、卸载或插件重启后立即注销。
- 闲置自动关机（默认 20 分钟无请求）。
- 记录每次开机的显卡、模型、时长和实际消耗的计算单元（CU），面板按天显示。
- CPA 管理页左侧菜单「Colab GPU」提供中英双语控制面板。

## 实现方式

### 1. 登录 Google

- 使用与 Google 官方命令行工具 [google-colab-cli](https://github.com/googlecolab/google-colab-cli) 相同的 OAuth 客户端和授权方式：插件生成授权链接，用户在浏览器登录后，把 Google 页面显示的授权码粘贴回面板。
- 申请的权限与官方 CLI 相同（Colab、基本资料、`drive.file` 等）。
- 令牌只保存在 CPA 服务器的 `state_dir/oauth.json`（目录 `0700`，文件 `0600`），不写入 CPA 的 `auths/` 目录，也不发送到浏览器。令牌过期时自动刷新。

### 2. 申请运行时

- 调用 Colab 的运行时分配接口 `/tun/m/assign`，与官方 CLI 申请运行时用的是同一组接口；请求头标明 `X-Colab-Client-Agent: colab-cli`。
- 分配成功后，立即把实例写入台账 `state_dir/assignments.json`。台账是「这个实例由本插件开启」的唯一依据：
  - CPA 重启或崩溃后，插件启动时释放台账里遗留的实例，避免无人使用时继续计费；
  - 释放失败时保留台账记录，后台按退避间隔重试，直到 Google 确认释放；
  - 「清理残留」只处理台账里的实例。同一 Google 账号下其他方式开启的 Colab 实例只显示数量，插件不会关闭它们。

### 3. 连接到运行时

- 使用 Colab 官方的 `/colab/ssh` WebSocket 通道（即 `colab ssh` 命令使用的通道），在其上建立 SSH 连接。每次连接生成新的临时 `ed25519` 密钥，不复用。
- 发往模型的 HTTP 请求通过这条 SSH 连接转发到运行时的 `127.0.0.1:<端口>`。
- 运行时上不开放任何对外端口，也不使用 ngrok、cloudflared 等第三方隧道。
- SSH 保活每 20 秒一次；连接断开后，下一次请求自动重新连接。

### 4. 加载模型

- 在运行时上执行启动脚本：安装所选引擎（已安装则跳过），在后台启动模型服务。
- `vllm` / `sglang` 加载 Hugging Face 上的模型时，模型权重与引擎安装同时下载，以缩短等待时间。下载失败时，由引擎自己下载。
- 安装、下载和启动在独立的进程组中运行，取消或超时（总时限 45 分钟）时整组结束，GPU 实例保持开机。
- HF Token 只作为环境变量传给引擎进程，不写入运行时的磁盘。
- 加载完成后，插件读取 `/v1/models`，把模型注册到 CPA。

### 5. 转发请求

- CPA 收到 `colab/<模型名>` 的请求后交给插件，插件把模型名改回上游名称并转发；支持流式和非流式、聊天和图片接口（含 `multipart/form-data` 上传）。
- 客户端断开时立即取消上游请求；流式响应 5 分钟没有新数据则中断，避免 GPU 被一直占用。

### 6. 关机

- 手动关机、闲置超时或插件停用时，插件调用 Colab 的释放接口，并记录本次用量。
- 有请求正在处理时，闲置检查不会关机。

## 关于账号风险

先说结论：**本插件不能保证你的账号不会被 Google 限制或封禁。** Google 没有公开它的滥用检测方式，规则也可能随时变化。下面说明 Colab 的现行规则，以及本插件为了不违反这些规则做了什么。

### Colab 的规则（摘自 [Colab FAQ](https://research.google.com/colaboratory/faq.html) 和[付费服务条款](https://colab.research.google.com/pro/terms/v1)）

所有运行时都禁止：网页托管、媒体分发或与交互式计算无关的网络服务；种子下载和 P2P 文件共享；连接远程代理；挖矿；拒绝服务攻击；破解密码；用多个账号绕过限制；制作深度伪造内容；用容器等手段规避反滥用策略。

**免费使用、或付费但计算单元余额为零时**，额外禁止以下行为，相关运行时可能被随时终止，且不另行通知：SSH 等远程控制；绕过笔记本界面、主要通过网页界面使用；国际象棋训练；运行分布式计算节点。购买付费计划并保持计算单元余额为正数后，这几项限制取消。

### 本插件的做法

| Colab 规则关注的点 | 本插件 |
|---|---|
| 登录方式 | 与 Google 官方 CLI 相同的 OAuth 客户端和授权流程 |
| 申请与释放运行时 | 使用官方 CLI 同一组接口，请求头标明 `colab-cli` |
| 远程连接 | 只用 Colab 官方 `/colab/ssh` 通道，不用第三方隧道，不连接远程代理 |
| 对外服务 | 运行时上不开放端口；模型只能通过你自己的 CPA（需要 CPA 的密钥）访问 |
| 资源占用 | 闲置自动关机；CPA 重启后释放遗留实例；释放失败自动重试 |
| 多账号 | 不支持多账号轮换 |
| 其他账号内实例 | 只管理本插件开启的实例，不关闭其他实例 |

### 使用前请确认

1. **使用付费计划（Colab Pro、Pro+ 或 Pay As You Go），并保持计算单元余额为正数。** 免费用户或余额为零时，通过 SSH 远程使用属于上面列出的受限行为，运行时可能被终止。插件面板会显示当前余额。
2. **只供自己使用。** 不要把接入了本插件的 CPA 开放给他人，作为公共的模型接口服务；这可能被视为「与交互式计算无关的网络服务」。
3. 不要用它运行规则中禁止的任务（挖矿、P2P、深度伪造等），也不要用多个账号轮换。
4. 用完关机，或依赖闲置自动关机，不要让 GPU 长时间空闲占用。

根据 Colab 的说明，违反规则时常见的处理方式是终止运行时或降低可用额度。即便遵守上述规则，也无法完全排除风险。

## 构建

需要 Go 1.24 及以上版本，并开启 `CGO_ENABLED=1`；目标平台要与 CPA 所在主机一致（例如 `linux/amd64`）：

```bash
go vet ./...
go test -race ./...
CGO_ENABLED=1 go build -buildmode=c-shared -trimpath -ldflags="-s -w" -o colab-gpu.so .
rm -f colab-gpu.h
```

## 安装与配置

把 `colab-gpu.so` 放进 CPA 的 `plugins/` 目录，并在 `config.yaml` 中启用：

```yaml
plugins:
  enabled: true
  dir: ./plugins
  configs:
    colab-gpu:
      enabled: true
      priority: 20
      config:
        default_gpu: AUTO          # 默认显卡选项
        idle_shutdown_minutes: 20  # 闲置多少分钟后关机，0 表示不自动关机
        state_dir: /CLIProxyAPI/plugins/.colab-gpu  # 令牌、台账、用量记录的存放目录
```

重启 CPA 后，在管理页左侧菜单打开「Colab GPU」。面板需要 CPA 管理密钥：如果登录 CPA 时勾选了「记住密码」，面板会自动使用该密钥；否则在面板中手动输入一次，密钥只保存在当前浏览器。

## 管理接口

所有接口都需要 CPA 管理密钥（`Authorization: Bearer <管理密钥>`），路径前缀为 `/v0/management/`。

| 方法 | 路径 | 用途 |
|---|---|---|
| GET | `colab/status` | 状态、显卡信息、已注册模型、计算单元余额 |
| GET | `colab/usage` | 按天汇总的用量与每次开机记录 |
| POST | `colab/vm/start` | 开机（申请运行时并建立连接） |
| POST | `colab/vm/stop` | 关机并释放运行时 |
| POST | `colab/model/start` | 加载或切换模型 |
| POST | `colab/model/stop` | 卸载模型，保持开机 |
| POST | `colab/sync-models` | 重新读取 `/v1/models` 并同步到 CPA |
| POST | `colab/cleanup` | 释放本插件开启、尚未确认释放的实例 |
| POST | `colab/oauth/start` | 生成 Google 授权链接 |
| POST | `colab/oauth/exchange` | 用授权码换取令牌 |
| POST | `colab/oauth/disconnect` | 删除服务器上保存的令牌 |
| POST | `colab/proxy?path=<路径>&method=<方法>` | 把任意 HTTP 请求转发到运行中的服务（例如 `/v1/audio/speech`） |

## 文件说明

| 文件 | 内容 |
|---|---|
| `abi.go` | CPA 插件 C ABI 入口与 RPC 分发，所有入口与后台任务都有 panic 保护 |
| `colab.go` | Google OAuth 与 Colab 运行时接口（申请、查询、释放、计算单元余额） |
| `tunnel.go` | `/colab/ssh` 连接、SSH 端口转发、保活 |
| `runner.go` | 各引擎的远端启动脚本、权重预下载、模型发现 |
| `manager.go` | 开机、加载、关机的状态管理，闲置关机，释放重试 |
| `executor.go` | 推理请求转发（流式与非流式） |
| `ledger.go` | 实例台账 |
| `history.go` | 用量记录与按天汇总 |
| `provider.go` | 向 CPA 提供认证、模型列表、额度信息 |
| `management.go` | 管理接口 |
| `panel_ui.go` | 内嵌控制面板 |
| `plugin_test.go` | 单元测试（`go test -race`） |

## 许可证

MIT
