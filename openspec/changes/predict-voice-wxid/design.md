# Design

## Context

见 `proposal.md`。`/voice/chat/ws` 握手已读取 `X-Internal-Wx-Id` 并写入对话上下文；意图客户端已把上下文 wx 填进 Python `wx_id`。gateway-app 对豁免路径会先剥伪造内部头，有合法 Bearer 再注入。缺口是：MCP 直连 voice 时 Dial 头为空；Flutter 语音当前不带 Bearer。

## Goals / Non-Goals

**Goals:**
- 小智用绑定 wx 作为内网握手身份。
- App 语音用 Bearer，由 gateway 换成内部 wx 头。
- voice 把该身份送进 intent。

**Non-Goals:**
- 不把 chat WS 改成强制 JWT 升级。
- 不按 `deviceNo` 反查 wx。
- 不改 asr WS，不改选轨存储与 Pro 写入。
- 不在本变更核对「wx 是否仍绑定该 deviceNo」。

## Decisions

1. **小智走内部头，不走 start 帧**  
   MCP 默认 `VOICE_SERVICE_URL` 指向集群内 voice-service，不经公网 gateway。握手头与现有 voice 读头对齐。把 `wxId` 放进公开 `start` 可被任意调用方伪造，否决。若把 `VOICE_CHAT_WS_URL` 指到公网 gateway，无 Bearer 的内部头会被剥掉，部署 MUST 保持直连 voice-service。

2. **Flutter 走 Bearer，不走自报 wx**  
   App 只连 gateway。客户端自填内部头会被剥离。Bearer 由网关换成 `X-Internal-Wx-Id`。chat WS 继续免升级鉴权，无 token 仍可对话，只是无选轨身份。

3. **身份是绑定/登录 wx，不是宝宝反查**  
   选用按人存储。小智用绑定账号；App 用当前登录账号。同一宝宝的其他家长不影响这一路回答。

4. **voice 不在本路径反查**  
   `ResolveVoiceWxID` 的 deviceNo 回落不用于 chat WS 选轨，避免多家长歧义。

## Risks / Trade-offs

- [MCP 误连公网 gateway] → 部署约束写进规格与 runbook：MCP chat WS 必须直连 voice-service。
- [Flutter 长连接身份过期] → 身份在握手固定；换账号或 token 变化由 Flutter 重连。
- [voice 直接暴露内网头] → 与现网一致：公网经 gateway 剥头；MCP 仅内网可达。

## Migration Plan

1. 先发 Go：MCP 握手带绑定 wx；确认 gateway 可选 Bearer 注入；voice 把 wx 传给 Python。
2. 再发 Flutter 登录语音 Bearer。
3. 回滚：MCP 恢复空头、Flutter 停止带 Bearer，语音回到基础轨。需重部署：`xiaozhi-mcp-service`；若 voice 或 gateway 有代码改动则一并重部署对应进程。
