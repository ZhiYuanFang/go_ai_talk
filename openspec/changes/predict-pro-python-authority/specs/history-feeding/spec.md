# Spec Delta

## ADDED Requirements

### Requirement: 历史 CUD 后 MUST 作废 Pro 推送键并通知 Python

当 history 对某 `deviceNo` 的 create/update/delete 成功提交后，系统 MUST 立刻作废基础与 Pro 推送待办及 Pro active-eta，且 MUST 保留 Pro 展示快照。系统 MUST NOT 因该次 CUD 刷新 Live Activity。若该宝宝存在至少一名有效 Pro 绑定，作废后 MUST 通知 `python-prediction` 由 Python 学习、预测并覆盖 Pro 键；无绑定 MUST NOT 仅为该次 CUD 训推。通知 MUST NOT 等待 Python 完成。history MUST NOT 再要求 Go 拉取 infer 后回写 Pro 键。

#### Scenario: 有 Pro 绑定则作废并通知 Python

- **WHEN** 宝宝仍有有效 Pro wx，且新增一条非预约喂养历史成功，此前展示快照非空
- **THEN** 系统 MUST 立刻作废该宝宝基础与 Pro imminent 待办以及 Pro ETA
- **AND** MUST 保留 Pro 展示快照
- **AND** MUST 通知 Python
- **AND** MUST NOT 因该次 CUD 刷新 Live Activity

#### Scenario: 无 Pro 不通知模型

- **WHEN** 该宝宝全部绑定 wx 均无有效 Pro，history 写入成功
- **THEN** 系统 MUST 仍立刻作废基础 imminent
- **AND** MUST NOT 仅为该次 CUD 调用 prediction 训练或推理

### Requirement: 历史 CUD 通知契约 MUST 保持稳定

history CUD 成功后发布的既有 Redis 历史通知 MUST 仍含 `device_no`、`action` 与 `payload`。系统 MUST NOT 为适配 Pro 权威迁移而改写这些顶层字段，MUST NOT 把 Pro 展示通知混进该历史频道。

#### Scenario: history 通知契约不变

- **WHEN** history CUD 成功并发布既有历史 Redis 通知
- **THEN** 该消息 MUST 仍含 `device_no`、`action` 与 `payload`
- **AND** MUST NOT 为适配 Pro SSE 而删除这些顶层字段
