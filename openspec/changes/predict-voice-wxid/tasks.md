# Tasks

## 1. 小智把绑定 wx 送进 chat WS

- [x] 1.1 改 `ChatViaVoiceWS` / `ChatHandler`：每轮直连 voice-service 的 chat WS 握手带绑定正 `wxId` 的 `X-Internal-Wx-Id`；`start` 仍只含 `deviceNo` 与文模式占位。用一次 tools/call 日志或抓握手确认头存在且 `start` 无 `wxId`
- [x] 1.2 核对 MCP 的 `VOICE_SERVICE_URL` / `VOICE_CHAT_WS_URL` 指向 voice-service 而非公网 gateway；必要时更新 runbook 说明。确认 compose/kustomize 默认基址仍是集群内 voice
- [x] 1.3 绑定缺少有效 `wxId` 时 tools/call 仍 fail-closed，MUST NOT 以无身份 chat 会话顶替。用缺 wx 的 handler 路径确认仍拒绝

## 2. gateway 与 voice 把身份送进 intent

- [x] 2.1 核对 gateway-app：`/voice/chat/ws` 无 Bearer 仍可升级且不注入正内部 wx 头；带合法 App Bearer 时先剥伪造头再注入与 JWT `sub` 一致的 `X-Internal-Wx-Id`。用两次 Upgrade 对照
- [x] 2.2 核对 voice `/voice/chat/ws`：握手正 wx 进入该连接意图请求的 `wx_id`；无正头则省略 `wx_id`，且不按 `deviceNo` 反查。对照一次有头、一次无头的 intent 请求日志
- [x] 2.3 带正 wx 的语音预测问答按该 wx 已存选用读内部 GET；选用 Pro 且 Pro 格子为空时不得回填基础列表。用选用 Pro 与选用基础各一次语音/内部读对照

## 3. 部署核对

- [x] 3.1 列出需重部署进程：MUST 重部署 `xiaozhi-mcp-service`；若改了 gateway 注入或 voice 传参，则同时重部署 `gateway-app-server` / `voice-service`

## Workflow follow-up

- 发版顺序：本仓先于 Flutter 语音带 Bearer。
- 先归档 `predict-pro-ml-rail`、`predict-pro-bucket-ml`，再归档本变更。
