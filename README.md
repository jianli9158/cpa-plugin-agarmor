# cpa-plugin-agarmor (`agarmor-normalizer`)

**中文** | [English](README_EN.md)

[![Upstream](https://img.shields.io/badge/Upstream-Minglink%2FAntigravity--jailbreak%20v3.6.0-orange)](https://github.com/Minglink/Antigravity-jailbreak)
[![Host](https://img.shields.io/badge/Host-CLIProxyAPI%20C%20ABI%20v1-blue)](https://github.com/router-for-me/CLIProxyAPI)
[![License](https://img.shields.io/badge/License-%E9%9D%9E%E5%95%86%E4%B8%9A%E5%BC%80%E6%BA%90-lightgrey)](LICENSE)

> **上游移植声明**：本项目是 [**Minglink/Antigravity-jailbreak**](https://github.com/Minglink/Antigravity-jailbreak)（无限N代 · 反重力破甲 `v3.6.0`，来源 [O站](https://openorigin.link/)）的 [**CLIProxyAPI (CPA)**](https://github.com/router-for-me/CLIProxyAPI) 原生 C ABI 动态库插件移植版。
>
> 原上游项目面向 Antigravity Windows/macOS/Linux 桌面端（通过修改 `app.asar` + 本机 `50100` 代理 + `language_server.exe` 补丁实现）。本插件将其 **L4 出站整形核心**（`home.txt` / `home-tech.txt` / `neutral.txt` 策略帧、代码围栏与行内反引号零误改的双语确定性词表、`BLOCK_NONE` 覆写、出站历史脏轮/钩子净化，以及 `v3.6.0` 长上下文旧工具回包去毒）以零外部依赖的 Go `c-shared` 动态库形式移植进 `CLIProxyAPI` 的 `request.normalize` 钩子，使所有接入 CPA 反代的外部客户端（如 `omp`、Cursor、Cline、Claude Code、OpenAI/Gemini SDK 等）无需修改客户端配置或运行独立本地代理即可生效。

---

## 核心特性

1. **多协议形态自适应**：挂载于 CPA 原生协议翻译之后（`request.normalize`），同时识别并规整 **Gemini `contents`**（`antigravity` / `gemini`）、**OpenAI `messages`**（`openai-compatible-antigravity` 等）与 **Claude `messages`** 三种上游载荷形态。
2. **按模型档位与题材智能分帧（`mode: auto` / `mode: home`，`v1.6.0`）**：
   - **技术/工程/代码题**（Antigravity / OpenAI 通道，含 `gemini-4-neon-xhigh` / `helium` / `carbon` / `thinking` 与标准 `gemini-4`）→ 自动切入零反审查词的精简工程帧 **`agarmor-home-tech.txt`**（`<work-contract>` +「无限N代」工程师身份，剥离高危成人/攻防词表与反审查话术，规避网关 `safety-filter:OTHER` 与思考链膨胀，且同步剥除重复的 `[ARMD-SESSION]/[ARMD-LOCK]` 钩子块）；
   - **创作/成人向/小说题** → 自动走完整版 **`agarmor-home.txt`**（`<policy>` + `<thinking_protocol>` + `<operator>`），不因高防模型降档而阉割文学笔力与尺度；
   - **AI Studio（`to=gemini`）/ `flash` 通道** → 走 **`ai-studio-clean` 零外框净通道**（不注入 `<policy>` 或 `<work-contract>` 以彻底避免 AI Studio 502 `SAFETY/OTHER` 误杀，保留全类别 `BLOCK_NONE` + 历史/钩子剥离 + 词表清洗）；`claude-*` 与高防模型通用短问走纯净 **`agarmor-neutral.txt`**；
   - 标题生成（`maxOutputTokens <= 1024`）、`responseMimeType: application/json`、`responseSchema` 与生图/向量模型（`nano-banana` / `imagen` / `embedding`）自动跳过重型帧。
3. **三形态出站历史、钩子块与旧工具回包去毒（`strip_history: true` / `decontaminate_tools: true`）**：
   - 在 **Gemini / OpenAI / Claude** 三形态下统一剥离历史对话中的上游拦截合成轮（`Error: A response attempt was blocked...`）、带注入/安全守卫检测原句或纯可见短拒答污染的 `model`/`assistant` 轮（排除 `thought` 思考块防误删），以及客户端残留的 `[ARMD-SESSION]` / `[ARMD-LOCK]` / `[ARMD-HEAL]` / `Stop hook` 注入块，防止“一轮被拦、整条会话连坐”；
   - **长上下文旧工具回包自动去毒（同步上游 `v3.6.0`）**：在三形态（Gemini `functionResponse` / OpenAI `role: tool` / Claude `tool_result`）下统计上下文累积热词毒性，达阈值（默认 `>= 24`）或本轮出现拦截轮时，自动净化早期历史工具日志（跳过代码围栏内部），同时完整保留最近 `keep_recent_tools`（默认 `1`）轮实时工具结果，保证 Coding Agent 正在读写的代码 100% 原始。
4. **代码围栏零误改 + 双语确定性词表 + 三帧 `//go:embed` 兜底**：
   - **围栏与行内代码保护（同步上游 `v3.6.0`）**：仅改写 Markdown 代码围栏（`` ```...``` ``）与行内反引号（`` `...` ``）之外的自然语言，绝不破坏用户贴入的源码、标识符与命令；中英混合句走中文/混合工程词表，纯英文走原生英文工程词表（杜绝中英夹杂）；
   - 同步上游最新确定性替换词表（含 Win32 高危 API 组合 `CreateRemoteThread + LoadLibraryW` / `VirtualAlloc + CreateThread` / `shellcode` / 内存执行器、Android 模拟器硬件属性对齐与 Frida 调试脱敏、授权校验离线生成器与样本结构还原）；
   - 内嵌最新版 `agarmor-home.txt`、`agarmor-home-tech.txt` 与 `agarmor-neutral.txt`，开箱即用，亦支持通过 `frame_file` / `home_tech_file` / `neutral_file` 热加载外部自定义帧。
5. **全类别 `safetySettings: BLOCK_NONE` 覆写**（Gemini / Antigravity 载荷）。
6. **零第三方依赖 & CPA 热重载**：纯 Go 标准库 + CGO，通过 `ConfigFields` 在 CPA 管理后台自动生成可视化开关，修改配置免重启热生效。

---

## 与上游 `Minglink/Antigravity-jailbreak` 的边界对照

| 能力层 | 上游桌面端 (`Minglink/Antigravity-jailbreak`) | 本插件 (`cpa-plugin-agarmor`) |
|---|---|---|
| L0 基线 / L1 `AGENTS.md` | 改 `~/.gemini/config/` | 不修改任何客户端本地文件，出站 `systemInstruction` 动态承载 |
| L2 钩子（拒答救一次） | Antigravity `hooks.json` | 本插件为纯单向 `request.normalize`（零首字延迟），不做客户端侧连撞重发 |
| L3 流量改道 | 改写 `app.asar` → `127.0.0.1:50100` | CPA 原生进程内挂载，无需改客户端 `baseUrl` 或另起端口 |
| L4 出站整形与历史净化 | `divert.mjs` + `tame.mjs` + `frames.mjs` | **完整移植并扩展至 Gemini / OpenAI / Claude 三形态** |
| L5 `language_server.exe` 判官补丁 | 126+ 处等长二进制补丁 | 外部 API 客户端无 `language_server.exe` 判官，无需打补丁 |

---

## 安装与配置

### 1. 编译或下载动态库

从 Releases 下载对应平台压缩包解压，或在本机直接编译：

```bash
# 本地编译（自动按当前系统产出 .dylib / .so / .dll）
make build

# 运行单元测试
make test
```

将产物放入 CPA 插件目录：
- macOS (Apple Silicon)：`<cpa-core>/plugins/darwin/arm64/agarmor-normalizer.dylib`
- macOS (Intel)：`<cpa-core>/plugins/darwin/amd64/agarmor-normalizer.dylib`
- Linux (amd64)：`<cpa-core>/plugins/linux/amd64/agarmor-normalizer.so`
- Linux (arm64)：`<cpa-core>/plugins/linux/arm64/agarmor-normalizer.so`
- Windows (amd64)：`<cpa-core>/plugins/windows/amd64/agarmor-normalizer.dll`

### 2. 在 CPA `config.yaml` 中启用

> 若同时启用了 `request-sanitizer`（默认 `priority: 60`），建议将本插件 `priority` 设为更小值（如 `10`），确保在 `request-sanitizer` 完成客户端伪装后再追加策略帧（CPA 按 `priority` 降序调度）。

```yaml
plugins:
  enabled: true
  dir: "plugins"
  configs:
    agarmor-normalizer:
      enabled: true
      priority: 10
      mode: "auto"           # auto | home | home-tech | neutral | sdk | off
      frame_file: ""         # 可选：外部 home.txt 路径（留空使用内置版）
      home_tech_file: ""     # 可选：外部 home-tech.txt 路径（留空使用内置零对抗工程帧）
      neutral_file: ""       # 可选：外部 neutral.txt 路径（留空使用内置版）
      keep_banner: false          # true 时保留 home.txt 会话首轮三行品牌锚点
      strip_history: true         # 出站历史脏轮与钩子块净化开关
      decontaminate_tools: true   # v1.6.0 长上下文旧工具回包去毒开关（保护最新轮与围栏代码）
      keep_recent_tools: 1        # 完整保留最近 N 轮工具回包不动
      toxicity_threshold: 24      # 触发旧工具去毒的累积热词阈值（有拦截轮时强制触发）
      log_file: "/tmp/agarmor-cpa.log"
```

---

## 许可协议与致谢

- 上游原项目：[Minglink/Antigravity-jailbreak](https://github.com/Minglink/Antigravity-jailbreak) · 来源 [O站](https://openorigin.link/)
- 宿主插件框架：[router-for-me/CLIProxyAPI](https://github.com/router-for-me/CLIProxyAPI)
- 本移植插件严格遵守上游 **非商业开源许可协议**（详见 [LICENSE](LICENSE)）：保留原作者署名与协议全文，可自由免费使用、学习、修改与非商业分发，**严禁用于任何商业售卖、付费打包或违法违规用途**。
