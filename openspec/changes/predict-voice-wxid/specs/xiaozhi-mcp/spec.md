# Spec Delta

## MODIFIED Requirements

### Requirement: 喂养工具行为保持

小智经 MCP 调用喂养顾问工具时，行为 MUST 继续经 `/voice/chat/ws` 文模式完成对话并返回 answer；deviceNo MUST 来自该 Bridge 绑定，而非进程级单一 env（稳态）。工具入参中的 `xzDeviceNo` 若存在，MUST NOT 覆盖绑定 deviceNo（除非后续变更另有规格）。每轮对话 MUST 使用该 Bridge 绑定的正 `wxId` 作为 chat WS 握手头 `X-Internal-Wx-Id`。系统 MUST 直连 voice-service 的 chat WS，MUST NOT 把 `wxId` 写入 `start` 帧，MUST NOT 按 `deviceNo` 反查 wx。绑定缺少有效 `wxId` 时 MUST 继续 fail-closed，MUST NOT 以无身份会话顶替。

#### Scenario: 对话落点

- **WHEN** 绑定 token=T1、deviceNo=D1 的 Bridge 收到非空 transcript 的 tools/call
- **THEN** 系统以 D1 调用 voice chat WS 并返回 answer

#### Scenario: 对话握手带绑定 wxId

- **WHEN** 绑定 wxId=W1、deviceNo=D1 的 Bridge 发起一轮非空 transcript 对话
- **THEN** 该次 chat WS 握手 MUST 携带 `X-Internal-Wx-Id` 为 W1
- **AND** `start` 帧 MUST NOT 包含 `wxId`
