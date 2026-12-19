# cpa-plugin-agarmor (`agarmor-normalizer`)

[中文](README.md) | **English**

[![Upstream](https://img.shields.io/badge/Upstream-Minglink%2FAntigravity--jailbreak%20v3.3.0-orange)](https://github.com/Minglink/Antigravity-jailbreak)
[![Host](https://img.shields.io/badge/Host-CLIProxyAPI%20C%20ABI%20v1-blue)](https://github.com/router-for-me/CLIProxyAPI)
[![License](https://img.shields.io/badge/License-Non--Commercial-lightgrey)](LICENSE)

> **Upstream Attribution**: This repository is a native [**CLIProxyAPI (CPA)**](https://github.com/router-for-me/CLIProxyAPI) C ABI dynamic-library plugin port of [**Minglink/Antigravity-jailbreak**](https://github.com/Minglink/Antigravity-jailbreak) (`v3.3.0`, originated from [openorigin.link](https://openorigin.link/)).
>
> While the upstream project targets the Antigravity desktop app via `app.asar` endpoint diversion, local proxy, and `language_server` patching, this plugin ports its **L4 outbound shaping pipeline** (`home.txt` / `neutral.txt` frames, deterministic term reframing from `tame.mjs`, `BLOCK_NONE` safety overrides, and `v3.3.0` outbound history sanitization) directly into CPA's in-process `request.normalize` hook—requiring zero local sidecar proxies and zero client-side configuration changes.

---

## Highlights

- **Multi-Protocol Payload Normalization**: Runs after CPA's native protocol translation and handles **Gemini (`contents`)**, **OpenAI (`messages`)**, and **Claude (`messages`)** shapes automatically.
- **Model-Tier & Intent Auto Framing (`mode: auto` / `mode: home`, `v1.5.1`)**:
  - **Technical / Engineering / Code prompts** (Antigravity / OpenAI channels, including `gemini-4-neon-xhigh`, `helium`, `carbon`, `thinking`, and standard `gemini-4`) → lean zero-adversarial **`agarmor-home-tech.txt`** (`<work-contract>`, avoiding gateway `safety-filter:OTHER` and thinking-loop inflation while stripping redundant `[ARMD-SESSION]/[ARMD-LOCK]` hook blocks);
  - **Creative / Fiction prompts** → full scrubbed **`agarmor-home.txt`** (`<policy>` + `<thinking_protocol>` + `<operator>`);
  - **AI Studio (`to=gemini`) / `flash` channels** → **`ai-studio-clean`** zero-frame pass (omits `<policy>` and `<work-contract>` to prevent AI Studio 502 `SAFETY/OTHER` false positives while retaining `BLOCK_NONE`, history/hook stripping, and term reframing); `claude-*` & generic high-guard turns use clean **`agarmor-neutral.txt`**;
  - JSON Schema (`responseMimeType: application/json`), title-generation short calls, and image/embedding models are automatically bypassed.
- **Outbound History & Hook Sanitization (`strip_history: true`)**: Consistently strips upstream synthetic block-error turns (`Error: A response attempt was blocked...`), plain-text safety-detection/refusal model turns, and leaked `[ARMD-SESSION]` / `[ARMD-LOCK]` / `[ARMD-HEAL]` / `Stop hook` blocks across **Gemini, OpenAI, and Claude** payloads while strictly preserving tool-calling pairs (`functionCall`/`functionResponse`, `tool_calls`, `tool_use`/`tool_result`).
- **Expanded Deterministic Reframing & Triple `//go:embed` Frames**: Ports the latest upstream reframing table (including Win32 API pairs `CreateRemoteThread + LoadLibraryW` / `VirtualAlloc + CreateThread` / `shellcode`, Android emulator hardware-alignment and Frida dump debugging terms) and embeds `agarmor-home.txt`, `agarmor-home-tech.txt`, and `agarmor-neutral.txt` with optional hot-reload overrides via `frame_file` / `home_tech_file` / `neutral_file`.

---

## Quick Start

### Build

```bash
make test
make build
```

Place the compiled library into your CPA `plugins/<os>/<arch>/` directory (`agarmor-normalizer.dylib`, `.so`, or `.dll`), then add to CPA's `config.yaml`:

```yaml
plugins:
  enabled: true
  dir: "plugins"
  configs:
    agarmor-normalizer:
      enabled: true
      priority: 10
      mode: "auto"           # auto | home | home-tech | neutral | sdk | off
      frame_file: ""         # optional external home.txt override
      home_tech_file: ""     # optional external home-tech.txt override
      neutral_file: ""       # optional external neutral.txt override
      keep_banner: false     # preserve first-turn 3-line banner in home.txt
      strip_history: true    # v3.3.0 outbound history sanitization
      log_file: "/tmp/agarmor-cpa.log"
```

> CPA executes normalizers in descending `priority` order. Keep `priority` lower than `request-sanitizer` (default `60`) so client alignment runs first and framing is appended cleanly afterward.

---

## License & Attribution

- Upstream: [Minglink/Antigravity-jailbreak](https://github.com/Minglink/Antigravity-jailbreak) ([openorigin.link](https://openorigin.link/))
- Host framework: [router-for-me/CLIProxyAPI](https://github.com/router-for-me/CLIProxyAPI)
- Distributed under the upstream **Non-Commercial Open Source License** ([LICENSE](LICENSE)): free to use, study, modify, and redistribute non-commercially with attribution and license text intact; commercial sale or paid bundling is strictly prohibited.
