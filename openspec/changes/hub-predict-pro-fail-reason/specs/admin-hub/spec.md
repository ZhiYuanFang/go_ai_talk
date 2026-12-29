# Spec Delta

## ADDED Requirements

### Requirement: 设备运维页 Pro 失败 MUST 展示 Hub 专用原因与 detail

设备数据运维页 Pro 结果区在展示态为失败时 MUST 展示 `displayFailMessage` 与 `displayFailDetail`。中文说明 MUST 能区分预测服务未配置、调用失败、HTTP 错误、响应无法解析、推送键写入失败、展示快照写入失败。关闭推演集合读不到 MUST NOT 再作为写回失败原因展示。页面 MUST NOT 只显示机器码或既有通用失败句作为唯一失败说明。有 detail 时 MUST 同时可见。非失败态 MUST NOT 继续展示上一轮失败定位。页面 MUST 仍经 Admin JWT 读取总览与 Hub SSE，MUST NOT 在浏览器持有 internal secret。

#### Scenario: 失败时看到中文原因和 Python detail

- **WHEN** 运维打开某宝宝运维页，总览展示态为失败，且带中文原因与 Python detail
- **THEN** Pro 结果区 MUST 显示该中文原因
- **AND** MUST 显示该 detail
- **AND** MUST NOT 只显示「这次预测更新失败，暂时仍显示上一份结果」

#### Scenario: Hub SSE 更新失败定位

- **WHEN** 运维页已打开且 Hub Pro SSE 已连接，随后该宝宝写回失败并推送带定位字段的 Hub 帧
- **THEN** Pro 结果区 MUST 更新为该次失败的中文原因与 detail
- **AND** MUST NOT 要求运维整页刷新才看到这次失败定位

#### Scenario: 恢复就绪后去掉失败定位

- **WHEN** Pro 结果区正在显示失败原因，随后 Hub SSE 推送就绪
- **THEN** 页面 MUST 停止展示该次失败的原因与 detail
