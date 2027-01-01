# Spec Delta

## ADDED Requirements

### Requirement: Pro 预警写回与读出 SHALL 保留判断时刻

Python 进度预警在带判断时刻时 MUST 继续给出 unix 秒 `judgedAt`。Go 作为 Pro alerts 与展示快照的唯一写者，写回 MUST 把该 `judgedAt` 一并写入 Redis。已登录客户端读取 Pro 快照、Hub 读取设备预测总览、以及 App / Hub Pro SSE 帧 MUST 能读到同一 `judgedAt`。系统 MUST NOT 把 `judgedAt` 改写成相对日词后再入库。缺 `judgedAt` 的旧预警 MUST 仍能返回其余字段，MUST NOT 因此整表失败。

#### Scenario: 写回后快照带 judgedAt

- **WHEN** Python 返回一条带正 `judgedAt` 的进度预警并完成写回
- **THEN** App Pro 快照与 Hub 总览中的对应预警 MUST 含同一 unix 秒 `judgedAt`

#### Scenario: 旧预警缺 judgedAt 仍可读

- **WHEN** Redis 中一条旧预警没有 `judgedAt`
- **THEN** 快照与总览 MUST 仍返回该条 `level`、`eventId`、`code`、`message`
- **AND** MUST NOT 把该次读取当成失败

### Requirement: 客户端展示 Pro 原因与预警 SHALL 按观看时刻译钟点

已登录客户端在选用 Pro 并展示预测原因时，MUST 用原因对象里的结构化 unix 时刻按设备本地自然日拼相对日时分：今日只显示 `HH:mm` 且 MUST NOT 写出「今天」，MUST NOT 显示秒；前天 / 昨天 / 明天 / 后天按日差取词。客户端 MUST NOT 把服务端 `summary` 里的 `MM-dd HH:mm` 当作最终可读钟点。展示预警时，MUST 把判断时刻译成同一套相对日时分；有正 `judgedAt` 时 MUST 用该值，缺省时 MAY 从 `message` 中的 `MM-dd HH:mm` 回退解析。卡面既有 `nextAt` 相对日展示 MUST 保持。存储与接口中的这些时刻 MUST 仍为 unix 秒。

#### Scenario: 原因摘要不再露出数字月日

- **WHEN** Pro 卡原因的本来预计落在本地明天 15:00，且服务端 `summary` 仍含 `MM-dd HH:mm`
- **THEN** 卡面原因 MUST 能读到「明天 15:00」
- **AND** MUST NOT 把该 `MM-dd HH:mm` 作为最终钟点展示

#### Scenario: 告警弹窗译出判断时刻

- **WHEN** 客户端展示一条带正 `judgedAt` 的预警，且该时刻落在本地昨天 21:05
- **THEN** 告警文案中的判断时刻 MUST 显示为「昨天 21:05」
- **AND** MUST NOT 仍只显示数字月日时分
