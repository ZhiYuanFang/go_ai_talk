# Spec Delta

## ADDED Requirements

### Requirement: App 网关 chat WS 可选 Bearer 注入 wx

`gateway-app-server` MUST 继续将 `GET /voice/chat/ws`（WebSocket Upgrade）列为 Bearer 鉴权豁免：无 `Authorization` 时 MUST 允许升级。请求到达时 MUST 先剥离客户端伪造的 `X-Internal-Wx-Id`。若客户端携带合法 App access Bearer，gateway MUST 按 JWT `sub` 注入 `X-Internal-Wx-Id` 后再透传 voice-service。系统 MUST NOT 把客户端自报的内部 wx 头当作身份。

#### Scenario: 无 Bearer 仍可升级

- **WHEN** App 客户端对 `/voice/chat/ws` 发起 WebSocket Upgrade 且未携带 `Authorization`
- **THEN** gateway-app MUST 允许进入透传链
- **AND** MUST NOT 向下游注入正 `X-Internal-Wx-Id`

#### Scenario: 合法 Bearer 注入内部 wx 头

- **WHEN** App 对 `/voice/chat/ws` Upgrade 且携带有效 App access Bearer
- **THEN** gateway-app MUST 注入与该 JWT `sub` 一致的 `X-Internal-Wx-Id`
- **AND** MUST 先丢弃客户端自行携带的同名内部头
