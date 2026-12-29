# Spec Delta

## ADDED Requirements

### Requirement: Pro 展示 SSE MUST 按 App 与 Hub 分流失败定位字段

voice 发布的 Pro 展示通知 MAY 携带 Hub 失败定位字段。gateway-app 向 Hub Admin Pro SSE 扇出时 MUST 保留这些字段。向 App Pro SSE 扇出前 MUST 去掉 `displayFailReason`、`displayFailMessage`、`displayFailDetail`。App 帧 MUST 仍含展示态与用户可见 `message`。

#### Scenario: Hub 收到失败定位

- **WHEN** 某宝宝写回失败并发布带 Hub 定位字段的展示通知，且运维已连接该宝宝 Hub Pro SSE
- **THEN** Hub 连接 MUST 收到含中文原因与 detail 的展示帧

#### Scenario: App 收不到失败定位字段

- **WHEN** 同一失败通知扇出到已选用 Pro 的 App Pro SSE
- **THEN** App 帧 MUST 含失败展示态与通用中文说明
- **AND** MUST NOT 含 Hub 失败定位字段
