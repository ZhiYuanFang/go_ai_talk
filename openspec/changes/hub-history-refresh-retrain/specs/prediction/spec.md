# Spec Delta

## ADDED Requirements

### Requirement: Hub 历史刷新写回 SHALL 近窗重训并覆盖 Pro 展示

当 Hub 历史刷新触发且该宝宝仍有有效 Pro 绑定时，Go MUST 以 `mutation=rebuild` 向 prediction 取数。写回开始前 MUST 按 MySQL 预热该宝宝 ML 窗。prediction 在模型可用时 MUST 当次近窗重训后再推理，MUST NOT 把这次当成 CUD 只推理。Go MUST 按既有 rebuild 写回规则裁定并写入 Pro 键与展示快照，成功后 MUST 经既有 Pro 通知通道推送。已有可用模型时展示态 MUST 先标为重训中并保留上一份数字。训推失败 MUST 保留上一份展示并标失败。该次写回失败 MUST NOT 回改已经成功的历史列表刷新结果。

#### Scenario: 刷新后先见重训中

- **WHEN** 有效 Pro 宝宝已有上一份展示，Hub 历史刷新已触发 rebuild 写回，且写回尚未完成
- **THEN** 展示态 MUST 可被 Hub 读成重训中
- **AND** MUST 仍保留上一份 Pro 数字

#### Scenario: 重训成功后覆盖数字

- **WHEN** 该次近窗重训与推理成功，且 Python 给出可用 JSON
- **THEN** Go MUST 写回新的 Pro 展示与推送键
- **AND** MUST 经既有 Pro 通知通道通知订阅方

#### Scenario: 重训失败保留上一份

- **WHEN** 该次 rebuild 写回取数失败
- **THEN** 系统 MUST 保留上一份 Pro 展示并标失败
- **AND** MUST NOT 要求历史列表刷新因此失败

### Requirement: 总览只读查询 SHALL 仍禁止因查询而训推

设备预测总览 GET 与 Hub 总览「刷新」MUST 继续只读。MUST NOT 因读取总览调用 train、infer 或 rebuild 写回。Hub 历史刷新触发的重训 MUST NOT 改变总览接口的只读契约。

#### Scenario: 总览刷新不训练

- **WHEN** 运维只点击预测总览「刷新」
- **THEN** 系统 MUST 返回当前总览
- **AND** MUST NOT 因该次总览读取启动近窗重训

## MODIFIED Requirements

### Requirement: 刷新 Pro 快照 SHALL 先回旧展示再异步写回

`GET` Pro 快照时，Go MUST 先返回当前 Redis 展示。随后 MUST 异步向 Python 取当前预测，按 1 小时规则裁定并写回，再经 SSE 通知前端。没人打开 App 且无 CUD、关推演、ensure、切轨或 Hub 历史刷新时，系统 MUST NOT 仅因满 1 小时主动重算。

#### Scenario: 刷新先看到旧缓存

- **WHEN** 已选用 Pro 的客户端请求快照且 Redis 仍有上一份展示
- **THEN** 该次 GET MUST 先返回这份旧展示
- **AND** MUST NOT 等待本次 Python 推理完成才返回

#### Scenario: 无人刷新不因满小时重算

- **WHEN** 某桶旧 `nextAt` 已超过 1 小时，且没有快照刷新、CUD、关推演、ensure、切轨或 Hub 历史刷新
- **THEN** 系统 MUST NOT 仅因墙钟满 1 小时改写 Pro 键
