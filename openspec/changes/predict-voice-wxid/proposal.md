# Proposal

## Why

预测问答按 wx 已存选用读基础轨或 Pro 轨，但 `/voice/chat/ws` 进 intent 时经常拿不到这个 wx。小智 MCP 绑定已经保存归属 `wxId`，对话却只带 `deviceNo`；Flutter 预测语音走公网 gateway，当前也不带登录态。选用 Pro 的账号用小智或 App 语音问「下次几点」，会听到基础轨。需要把人送到 voice，再送给 Python。

## What Changes

- 小智 `baby_feeding_advisor` 每轮调用 `/voice/chat/ws` 时，MUST 用该 Bridge 绑定的正 `wxId` 作为握手头 `X-Internal-Wx-Id`。MUST 直连 voice-service，MUST NOT 把 `wxId` 写入公开 `start` 帧，MUST NOT 按 `deviceNo` 反查 wx。
- Flutter 经 gateway-app 连接 `/voice/chat/ws` 且携带合法 App Bearer 时，gateway MUST 注入 `X-Internal-Wx-Id`。无 Bearer 的升级仍豁免，身份为空。
- voice 处理 `/voice/chat/ws` 时 MUST 把握手得到的正 wx 写入意图请求 `wx_id`。无正 wx 时 MUST 省略该字段，intent 读基础轨。
- 选轨仍由 Go 按该 wx 已存选用决定。开通 Pro 或开通小智 MCP 都不自动改选用。Pro 格子为空时 MUST NOT 用基础轨回填。

跨仓同名变更：`python_ai_talk` / `flutter_ai_talk` 的 `predict-voice-wxid`。发版顺序：Go（MCP 头、gateway 可选 Bearer、voice 传 wx）→ Flutter 语音带 Bearer。归档顺序：先归档 `predict-pro-ml-rail`、`predict-pro-bucket-ml`，再归档本变更。

## Capabilities

### New Capabilities

（无。）

### Modified Capabilities

- `xiaozhi-mcp`：喂养工具对话 MUST 把绑定 `wxId` 送进 voice chat 握手。
- `voice-chat`：`/voice/chat/ws` 意图请求 MUST 携带握手得到的正 wx。
- `gateway-edge`：`/voice/chat/ws` 保持升级豁免，合法 Bearer 仍注入内部 wx 头。
- `prediction`：带正 wx 的语音预测问答按该 wx 选用读轨；无 wx 仍基础轨。

## Impact

- `internal/services/mcpbridge/voice_chat_ws.go`、`tools.go`：Dial 时带绑定 wx。
- `internal/controller/voice/voice_ws.go` 与意图客户端：握手头进入 `AnalyzeIntent*` 的 `wx_id`。现有读头逻辑若已接通，只需把 MCP/Flutter 身份送进来。
- gateway-app 对豁免 chat WS 的可选 Bearer 注入若已存在，补规格与核对即可。
- 依赖 Flutter 登录语音带 Bearer；talk 在收到正 `wx_id` 后按既有规则传给内部 GET。
