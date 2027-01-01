# Spec Delta

## ADDED Requirements

### Requirement: Pro 快照 GET SHALL 只读返回当前展示

已登录且当前选用为 Pro、权益仍有效时，`GET /device/api/predict/pro/snapshot` MUST 返回该宝宝当前 Redis 展示中的桶级事件、预警、进行中 ETA、机器学习展示态与中文说明。未选用 Pro 或无有效权益时 MUST NOT 返回该正文。更新中、重训中或失败时 MUST 仍可返回上一份桶级数字。该次 GET MUST 只读当前展示，MUST NOT 启动 Pro 写回，MUST NOT 向 prediction 取数，MUST NOT 因本次读取近窗重训或改写 Pro 键。展示缺失时 MUST 仍只返回当前空或缺省展示，MUST NOT 因这次读取补做首训或写回。

#### Scenario: 选用 Pro 拉到当前展示

- **WHEN** 有效 Pro 且当前选用为 Pro 的用户请求当前宝宝 Pro 快照，且 Redis 仍有上一份展示
- **THEN** 该次 GET MUST 返回这份展示中的事件、`alerts`、进行中 ETA、展示态与中文说明
- **AND** MUST NOT 等待任何 Python 推理或重训完成才返回

#### Scenario: 读取快照不写回

- **WHEN** 已选用 Pro 的客户端请求 Pro 快照
- **THEN** 系统 MUST 返回当前展示
- **AND** MUST NOT 因该次 GET 启动近窗重训或 Pro 写回
- **AND** MUST NOT 因该次 GET 改写 Pro 展示、pending、alerts 或进行中 ETA

#### Scenario: 空展示也不因读取补训

- **WHEN** 已选用 Pro 的宝宝当前没有可用 Pro 展示，客户端请求 Pro 快照
- **THEN** 该次 GET MUST 返回当前空或缺省展示
- **AND** MUST NOT 因该次读取启动首训或写回

#### Scenario: 未选用不返回快照正文

- **WHEN** 用户持有有效 Pro，但当前选用为基础
- **THEN** 系统 MUST NOT 返回 Pro 轨预测正文作为展示轨数据

### Requirement: 历史 CUD 与运维刷新 SHALL 仍可写回 Pro

历史非预约 CUD、关推演上报、Pro 开通 ensure、切到 Pro 且当时展示为空的补写回、满 24 小时 CUD 后的重训完成回调，以及 Hub 设备详情页历史「刷新」，MUST 仍可按既有路径异步写回 Pro。模型可用时 CUD MUST 仍只推理。App 历史 `GET /device/history/api/v2/list` 即使带真值 `rebuild` MUST NOT 因该次列表请求启动 Pro 近窗重训。Hub 总览 GET 与总览「刷新」MUST 仍只读。

#### Scenario: CUD 后仍写回

- **WHEN** 有效 Pro 宝宝成功新增、修改或删除一条非预约历史
- **THEN** 系统 MUST 仍异步取数并写回 Pro
- **AND** MUST NOT 把这次 CUD 当成 App 快照 GET

#### Scenario: Hub 历史刷新仍可重训

- **WHEN** 运维对有效 Pro 宝宝点击设备详情页历史「刷新」，且该次历史 Redis 重建成功
- **THEN** 系统 MUST 仍可异步近窗重训并写回 Pro
- **AND** MUST NOT 要求 App 再 GET 快照才开始这次重训

#### Scenario: App 历史 rebuild 不重训

- **WHEN** App 以真值 `rebuild` 请求 `GET /device/history/api/v2/list`
- **THEN** 系统 MUST 仍按既有契约重建历史 list 与 latest
- **AND** MUST NOT 仅因该次 v2 请求通知 Pro 近窗重训

## MODIFIED Requirements

### Requirement: 刷新 Pro 快照 SHALL 先回旧展示再异步写回

`GET` Pro 快照时，Go MUST 只返回当前 Redis 展示，MUST NOT 随后异步向 Python 取数、裁定或写回。没人发生 CUD、关推演、ensure、切轨、Hub 历史刷新或重训完成回调时，系统 MUST NOT 仅因打开 App、拉快照或满 1 小时主动重算。

#### Scenario: 刷新先看到旧缓存

- **WHEN** 已选用 Pro 的客户端请求快照且 Redis 仍有上一份展示
- **THEN** 该次 GET MUST 返回这份旧展示
- **AND** MUST NOT 等待本次 Python 推理完成才返回
- **AND** MUST NOT 因该次 GET 启动写回

#### Scenario: 无人刷新不因满小时重算

- **WHEN** 某桶旧 `nextAt` 已超过 1 小时，且没有 CUD、关推演、ensure、切轨、Hub 历史刷新或重训完成回调
- **THEN** 系统 MUST NOT 仅因墙钟满 1 小时或客户端 GET 快照改写 Pro 键
- **AND** 打开 App 或下拉刷新 MUST NOT 单独触发这次改写
