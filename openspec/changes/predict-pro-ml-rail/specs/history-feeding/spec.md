# Spec Delta

## ADDED Requirements

### Requirement: 历史 CUD 后 SHALL 作废双轨待办并驱动 Pro 重算

当 history 对某 `deviceNo` 的 create/update/delete 成功提交后，系统 MUST 立刻删除或清空该宝宝基础 imminent 与 Pro imminent 权威键。若该宝宝存在至少一名绑定 wx 持有有效 `predict_capability_pro`，系统 MUST 通知 prediction 按该宝宝最近 30 条非预约历史推理，并在推理成功后由 Go 重写 Pro imminent / active-eta。距上次成功训练又新增满 30 条非预约时的重训 MUST 由 prediction 后台静默执行；Go MUST NOT 等待该次重训完成才重写 Pro 待办。重训 MUST NOT 阻塞 history 写入或本次推理。重训成功后 MUST NOT 仅因重训完成而再次要求 Go 重写 Pro 待办。预约事件变更 MUST NOT 被当作间隔模型样本。无任何有效 Pro 绑定时 MUST NOT 要求为该次 CUD 调用 prediction。CUD MUST NOT 触发 Live Activity Refresh。Pro 待办重写成功后 MUST 触发 Refresh，供当前选用 Pro 的 wx 按 Pro 轨投影。既有 Redis 历史通知契约 MUST 保持。CUD 作废双轨待办属于历史事实耦合；作废后各轨 MUST 自行恢复，MUST NOT 用另一轨结果回填。

#### Scenario: 有 Pro 绑定则重算

- **WHEN** 宝宝仍有有效 Pro wx，且新增一条非预约喂养历史成功
- **THEN** 系统 MUST 立刻作废该宝宝基础与 Pro imminent 待办
- **AND** MUST 触发 prediction 按最近 30 条非预约推理
- **AND** 推理成功后 Pro 待办 MUST 反映新历史
- **AND** MUST NOT 等待可能同时启动的后台重训完成
- **AND** MUST NOT 因该次 CUD 刷新 Live Activity
- **AND** Pro 待办重写成功后 MUST Refresh Live Activity

#### Scenario: 满 30 条仍先写推理结果

- **WHEN** 该次新增后距上次成功训练新增非预约样本达到 30 条，且 prediction 已返回本次推理结果
- **THEN** Go MUST 用该次推理结果重写 Pro 待办
- **AND** MUST NOT 等待后台重训结束
- **AND** 重训成功后 MUST NOT 仅因此再次重写 Pro 待办

#### Scenario: 无 Pro 不调模型

- **WHEN** 该宝宝全部绑定 wx 均无有效 Pro，history 写入成功
- **THEN** 系统 MUST 仍立刻作废基础 imminent
- **AND** MUST NOT 仅为该次 CUD 调用 prediction 训练或推理

#### Scenario: 推理失败保持空 Pro 待办

- **WHEN** CUD 已作废 Pro imminent，随后 prediction 推理失败
- **THEN** Pro imminent MUST 保持空或缺失
- **AND** MUST NOT 用基础轨结果回填 Pro 键
- **AND** 基础轨在随后基础 PUT 写回后 MUST 仍可独立恢复提醒
