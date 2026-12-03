<p align="center">
  <img src="docs/logo.svg" width="72" alt="Colab GPU">
</p>

<h1 align="center">Colab GPU</h1>

<p align="center">
  把 Google Colab 的 GPU 变成 CLIProxyAPI 里的模型<br>
  <sub>Run models on Google Colab GPUs as OpenAI-compatible endpoints in CLIProxyAPI</sub>
</p>

<p align="center">
  <img alt="CLIProxyAPI" src="https://img.shields.io/badge/CLIProxyAPI-v8-F9AB00?style=flat-square">
  <img alt="Size" src="https://img.shields.io/badge/size-8%20MB-8A7F72?style=flat-square">
  <img alt="License" src="https://img.shields.io/badge/license-MIT-5B6F9A?style=flat-square">
</p>

<p align="center">
  <a href="#安装">安装</a> · <a href="#使用">使用</a> · <a href="#账号风险">账号风险</a> · <a href="#english">English</a>
</p>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/panel-dark.webp">
    <img src="docs/panel-light.webp" alt="控制面板" width="100%">
  </picture>
</p>

## 简介

Colab GPU 是 [CLIProxyAPI](https://github.com/router-for-me/CLIProxyAPI)（下称 CPA）的插件。在 CPA 管理页里点一下就能开一台 Colab GPU，加载模型后，模型会出现在 CPA 的模型列表里，和其他模型一样调用。

| | 常见做法 | Colab GPU |
| --- | --- | --- |
| 连接 | 在笔记本里装 ngrok、cloudflared 等第三方隧道 | Colab 官方的 `/colab/ssh` 通道，运行时不开放端口 |
| 登录 | 每次在浏览器里打开笔记本 | 授权一次，与 Google 官方 [colab CLI](https://github.com/googlecolab/google-colab-cli) 方式相同 |
| 开关机 | 手动操作，容易忘记关 | 闲置自动关机；CPA 重启后自动释放遗留实例 |
| 模型 | 手动填写接口地址 | 自动注册为 `colab/<模型名>`，关机后自动移除 |
| 用量 | 去 Colab 页面查询 | 面板显示余额和每天的消耗 |

本项目不是 Google 官方产品。

## 功能

- **先开机，再加载模型**：确认分配到的显卡和显存后再选模型；不关机也能切换或卸载模型
- **显卡**：G4、A100、H100、L4、T4、CPU；`AUTO` 依次尝试 G4 → A100 → H100
- **引擎**：vLLM、SGLang、Ollama，或自定义启动命令
- **自动关机**：默认 20 分钟没有请求就关机，有请求在处理时不会关
- **余额保护**：计算单元余额为 0 时不开机，面板直接提示
- **用量记录**：记录每次开机的显卡、模型、时长和消耗的计算单元；热力图看每天消耗，点某一天只看那天的记录，明细默认显示最近 7 个有记录的日子，可继续加载更早的
- **控制面板**：嵌在 CPA 管理页里，跟随 CPA 的深浅色和语言

## 要求

| | |
| --- | --- |
| CPA | v8（在 v8.1.11 上测试） |
| 服务器 | Linux x86_64，无需 GPU；插件约占 8 MB 内存，空闲时不占 CPU |
| 网络 | 能访问 Google，不需要开放入站端口 |
| Colab 账号 | **付费计划（Pro、Pro+ 或 Pay As You Go），计算单元余额大于 0**，原因见[账号风险](#账号风险) |

## 安装

1. 下载插件：[colab-gpu-linux-amd64.so](https://github.com/itsmaiGe/colab-gpu/releases/latest/download/colab-gpu-linux-amd64.so)，改名为 `colab-gpu.so`，放进 CPA 的 `plugins/` 目录
2. 在 CPA 的 `config.yaml` 中加入：

   ```yaml
   plugins:
     enabled: true
     dir: ./plugins
     configs:
       colab-gpu:
         enabled: true
         config:
           default_gpu: AUTO          # 默认显卡
           idle_shutdown_minutes: 20  # 闲置几分钟后关机，0 为不自动关机
           state_dir: /CLIProxyAPI/plugins/.colab-gpu
   ```

3. 重启 CPA，打开管理页左侧的 **Colab GPU**，点击 **OAuth**，按提示登录 Google 并粘贴授权码

<details>
<summary><b>从源码编译</b></summary>

<br>

需要 Go 1.24+，并开启 cgo。编译环境的 glibc 不能比 CPA 运行环境新；CPA 官方镜像基于 Debian 12，用 `golang:1.24-bookworm` 编译即可：

```sh
go test -race ./...
CGO_ENABLED=1 go build -buildmode=c-shared -trimpath -ldflags="-s -w" -o colab-gpu.so .
```
</details>

## 使用

| 操作 | 位置 |
| --- | --- |
| 开机 | 面板「GPU 实例」→ 选择显卡 → **启动实例** |
| 加载模型 | 开机后在「模型服务」选择引擎，填写模型 ID（如 `Qwen/Qwen3-8B`） |
| 调用模型 | 在 CPA 中使用模型名 `colab/<模型名>` |
| 关机 | 面板 **关闭实例**，或等待闲置自动关机 |
| 查看用量 | 面板「算力消耗」 |

登录 CPA 时勾选「记住密码」，面板会自动使用 CPA 的管理密钥；否则需要在面板「密钥」中输入一次。

<details>
<summary><b>显卡怎么选</b></summary>

<br>

| 显卡 | 显存 | 约耗 CU/小时 | 可运行的模型（不量化） |
| --- | --- | --- | --- |
| T4 | 16 GB | 1.9 | 3B 左右；7B–8B 需要量化 |
| L4 | 24 GB | 4.8 | 8B 左右 |
| A100 | 40–80 GB | 6.9 | 14B–32B |
| H100 | 80 GB | 11.7 | 32B 左右 |
| G4 | 96 GB | 7.0 | 40B 左右 |

按每 10 亿参数约占 2 GB 显存粗略估算，上下文越长，能运行的模型越小。CU 为估算值，以 Colab 实际扣费为准。
</details>

## 账号风险

**插件无法保证账号不会被限制。** Google 没有公开检测方式，规则也可能变化。

[Colab 的规则](https://research.google.com/colaboratory/faq.html)规定：免费用户，或付费但余额为零时，不允许通过 SSH 等方式远程使用运行时，这类运行时可能被直接终止。插件正是通过 SSH 连接运行时，所以：

1. **使用付费计划，并保持计算单元余额大于 0**（余额为 0 时插件会拒绝开机）
2. **只供自己使用**，不要把接口开放给他人
3. 不用多个账号轮换，不运行挖矿、P2P 等规则禁止的任务

插件为了符合规则，只使用 Google 官方的方式：登录和申请运行时与官方 colab CLI 相同，远程连接只走 Colab 官方通道，不用第三方隧道；闲置自动关机，只管理自己开启的实例。

<details>
<summary><b>工作原理</b></summary>

<br>

1. **登录**：使用官方 colab CLI 的 OAuth 客户端。令牌只存在服务器的 `state_dir/oauth.json`（权限 600），不发送到浏览器
2. **开机**：调用 Colab 分配运行时的接口，成功后写入台账 `assignments.json`。CPA 重启后释放台账里遗留的实例；释放失败会自动重试
3. **连接**：通过 `/colab/ssh` 建立 SSH 连接，每次使用新的临时密钥。请求经这条连接转发到运行时本机的模型端口
4. **加载模型**：安装引擎的同时下载模型权重，启动后读取 `/v1/models` 注册到 CPA。超过 45 分钟未完成则取消，GPU 保持开机
5. **转发**：支持流式和非流式；客户端断开时立即取消，流式 5 分钟无输出则中断
6. **关机**：释放运行时，记录本次用量
</details>

<details>
<summary><b>资源开销（实测）</b></summary>

<br>

在 4 核、8 GB 内存的 x86_64 VPS 上，未开启 Colab 实例时：

| 项目 | 结果 |
| --- | --- |
| 内存 | 约 8 MB |
| 空闲 CPU | 0% |
| 一次普通调用 | 约 2 微秒 |
| 解析一次 8 KB 请求 | 约 53 微秒 |

开机后每 20 秒发送一次连接保活。模型输出经 CPA 服务器转发，流量与输出量相当。非流式响应会完整读入内存，单个最多 64 MB。请求速度主要取决于 Colab 的显卡和网络延迟。
</details>

## 卸载

- **暂时停用**：先在面板关机，再在 `config.yaml` 中设置 `enabled: false`
- **完全卸载**：停用后删除 `plugins/colab-gpu.so`，再删除 `state_dir` 目录（其中有 Google 登录令牌）

## 兼容性

| | |
| --- | --- |
| CPA | v8，插件接口 C ABI v1 / RPC Schema v11 |
| 系统 | Linux + glibc；x86_64 已测试，arm64 需自行编译 |
| 已测试 | CLIProxyAPI v8.1.11 · Debian 12 · Colab T4 + Ollama |

## 目录结构

```
abi.go          插件入口
colab.go        Google 登录与 Colab 接口
tunnel.go       /colab/ssh 连接与端口转发
runner.go       引擎启动脚本
manager.go      开关机与模型加载
executor.go     请求转发
ledger.go       实例台账
history.go      用量记录
panel_ui.go     控制面板
docs/           图标、截图
scripts/        面板截图检查（开发用，不参与编译）
```

## English

**Colab GPU** is a [CLIProxyAPI](https://github.com/router-for-me/CLIProxyAPI) v8 plugin. Start a Google Colab GPU from the CPA admin page, load a model with vLLM, SGLang, Ollama or your own command, and it shows up as `colab/<model>` alongside your other models.

- Connects through Colab's official `/colab/ssh` channel, signs in the same way as Google's [colab CLI](https://github.com/googlecolab/google-colab-cli); no ngrok, no open ports
- Boot first, then load, switch or unload models without releasing the GPU
- Refuses to start when the Compute Unit balance is 0
- Idle auto-shutdown, and leftover runtimes are released after a CPA restart
- Daily Compute Unit usage in a built-in panel that follows CPA's theme

**Requires** a paid Colab plan with a positive Compute Unit balance: Colab may terminate SSH-based use on the free tier. Not affiliated with Google; no guarantee against account restrictions.

**Install**: put [colab-gpu-linux-amd64.so](https://github.com/itsmaiGe/colab-gpu/releases/latest/download/colab-gpu-linux-amd64.so) into CPA's `plugins/` as `colab-gpu.so`, enable `plugins.configs.colab-gpu` in `config.yaml`, restart CPA, then open **Colab GPU** in the admin page.

## License

[MIT](LICENSE)
