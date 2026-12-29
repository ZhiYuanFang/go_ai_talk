# Spec Delta

## ADDED Requirements

### Requirement: Pro 写回失败 MUST 写入 Hub 专用失败定位字段

Pro 写回将展示态标为失败时，Go MUST 在展示快照写入 Hub 专用字段：`displayFailReason`、`displayFailMessage`、`displayFailDetail`。`displayFailReason` MUST 能区分：预测服务未配置、预测服务不可达、预测服务 HTTP 非成功、预测响应无法解析、Pro 推送待办写入失败、展示快照写入失败。关闭推演集合读取失败 MUST NOT 单独把写回标为失败。`displayFailMessage` MUST 为对应的粗粒度中文，MUST NOT 把机器码当作唯一说明。`displayFailDetail` MUST 带上写回现场细节并截断；预测 HTTP 非成功时 MUST 尽量包含 Python 返回正文中的失败说明。App 用户可见的 `message` MUST 仍为既有通用失败说明。失败后 MUST 仍保留上一份展示数字，推送键 MUST 仍保持空。非失败展示态 MUST 清空上述 Hub 字段。

#### Scenario: 预测 HTTP 失败带 Python detail

- **WHEN** 写回调用 prediction 得到非成功 HTTP，且响应正文含失败说明
- **THEN** 展示快照 MUST 为失败
- **AND** `displayFailReason` MUST 标明预测服务 HTTP 非成功
- **AND** `displayFailDetail` MUST 含该 Python 失败说明的截断文本
- **AND** App 可见 `message` MUST 仍为通用失败说明

#### Scenario: 预测服务连不上

- **WHEN** 写回调用 prediction 超时或无法建立连接
- **THEN** `displayFailReason` MUST 标明预测服务不可达
- **AND** `displayFailMessage` MUST 为预测服务调用失败一类中文
- **AND** `displayFailDetail` MUST 含该次调用错误的截断文本

#### Scenario: 成功后清空定位字段

- **WHEN** 上次展示为失败且带 Hub 定位字段，随后写回成功
- **THEN** 展示态 MUST 为就绪
- **AND** Hub 定位字段 MUST 为空或缺失

### Requirement: 设备预测总览 MUST 透传 Hub 失败定位字段

`GET /voice/admin/api/predict/device-overview` 在展示态为失败时 MUST 返回快照中的 `displayFailReason`、`displayFailMessage`、`displayFailDetail`。非失败时这些字段 MUST 为空或省略。总览 MUST 仍只读，MUST NOT 因返回这些字段改写选用或触发训练。

#### Scenario: 总览失败带定位字段

- **WHEN** 运维请求总览且该宝宝展示快照为失败并已写入 Hub 定位字段
- **THEN** 总览 MUST 含失败展示态
- **AND** MUST 含对应的中文说明与 detail

#### Scenario: 就绪总览不带失败定位

- **WHEN** 运维请求总览且展示态为就绪
- **THEN** 总览 MUST NOT 把上一轮失败 detail 当作当前失败原因返回

### Requirement: App Pro 快照 MUST NOT 返回 Hub 失败定位字段

`GET /device/api/predict/pro/snapshot` MUST 继续返回展示态与用户可见 `message`。响应 MUST NOT 包含 `displayFailReason`、`displayFailMessage`、`displayFailDetail`。

#### Scenario: App 快照失败仍只有通用说明

- **WHEN** 选用 Pro 的用户在写回失败后 GET 快照
- **THEN** 响应 MUST 含失败展示态与通用中文说明
- **AND** MUST NOT 含 Hub 失败定位字段
