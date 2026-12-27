# Spec Delta

## ADDED Requirements

### Requirement: chat WS 意图请求 MUST 携带握手得到的 wx

`voice-service` 处理 `/voice/chat/ws` 时，MUST 从握手头 `X-Internal-Wx-Id` 读取 wx。值为正整数时，该连接上的意图分析请求 MUST 携带该 `wx_id`。头缺失或非正时，意图请求 MUST 省略 `wx_id`。系统 MUST NOT 在该路径按 `deviceNo` 反查 wx 来补身份。`start` 帧中的自报 `wxId` MUST NOT 作为选轨身份。

#### Scenario: 握手带正 wx 则意图带 wx_id

- **WHEN** `/voice/chat/ws` 握手头含正 `X-Internal-Wx-Id`，随后完成一轮意图分析
- **THEN** 发往 Python 的意图请求 MUST 含该 `wx_id`

#### Scenario: 无握手 wx 则意图不带 wx_id

- **WHEN** `/voice/chat/ws` 握手未带正 `X-Internal-Wx-Id`
- **THEN** 发往 Python 的意图请求 MUST 省略 `wx_id`
- **AND** MUST NOT 按 `deviceNo` 反查 wx 填入
