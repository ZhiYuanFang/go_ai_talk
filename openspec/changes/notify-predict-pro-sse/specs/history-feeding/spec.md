# Spec Delta

## ADDED Requirements

### Requirement: 历史 CUD 后 MUST 保留 Pro 展示快照并驱动重算展示态

当 history 对某 `deviceNo` 的 create/update/delete 成功提交后，系统 MUST 立刻作废基础与 Pro 推送待办，且 MUST 保留 Pro 展示快照。若该宝宝存在至少一名有效 Pro 绑定，系统 MUST 将展示态标为更新中，MUST 触发按桶窗口的 Pro 推理；成功后 MUST 重写 Pro 推送键与展示快照。本次 CUD 推理 MUST NOT 等待后台重训完成。重训成功后 MUST 再 infer 并改写数字。无有效 Pro 绑定 MUST NOT 仅为该次 CUD 调用 prediction。CUD MUST NOT Refresh Live Activity。推理失败 MUST 保持推送键为空，MUST 保留上一份展示并标失败，MUST NOT 用基础轨回填。

#### Scenario: 有 Pro 绑定则重算并保留展示

- **WHEN** 宝宝仍有有效 Pro wx，且新增一条非预约喂养历史成功，此前展示快照非空
- **THEN** 系统 MUST 立刻作废该宝宝基础与 Pro imminent 待办
- **AND** MUST 保留 Pro 展示快照并标为更新中
- **AND** MUST 触发 prediction 推理
- **AND** MUST NOT 等待可能同时启动的后台重训完成
- **AND** MUST NOT 因该次 CUD 刷新 Live Activity

#### Scenario: 推理成功覆盖展示

- **WHEN** 上述 CUD 后的 infer 成功
- **THEN** Pro 待办与展示快照 MUST 反映新历史
- **AND** Pro 待办重写成功后 MUST Refresh Live Activity

#### Scenario: 无 Pro 不调模型

- **WHEN** 该宝宝全部绑定 wx 均无有效 Pro，history 写入成功
- **THEN** 系统 MUST 仍立刻作废基础 imminent
- **AND** MUST NOT 仅为该次 CUD 调用 prediction 训练或推理

#### Scenario: 推理失败保留上一份展示

- **WHEN** CUD 已作废 Pro imminent，随后 prediction 推理失败，且此前展示快照非空
- **THEN** Pro imminent MUST 保持空或缺失
- **AND** MUST NOT 用基础轨结果回填 Pro 键
- **AND** 展示快照 MUST 仍保留上一份数字
- **AND** 展示态 MUST 为失败并带中文说明

### Requirement: 历史 CUD 后 MUST 经 Pro 展示通道通知更新中

当某宝宝因历史 CUD 进入 Pro 重算时，系统 MUST 在作废推送键之后通知选用 Pro 的展示端：展示数字仍为上一份，展示态为更新中。推理成功或失败后 MUST 再通知最终展示态与数字。该通知 MUST 走 Go 侧 Pro 展示通知，MUST NOT 改写既有 history Redis 通知的 `device_no`/`action`/`payload` 契约。无选用 Pro 的展示连接 MUST NOT 因此收到 Pro 训练态。

#### Scenario: CUD 后 SSE 先报更新中

- **WHEN** 选用 Pro 的 App 已连接 Pro SSE，随后该宝宝 history CUD 成功且将触发 Pro 重算
- **THEN** 该连接 MUST 能收到更新中状态
- **AND** 所附展示数字 MUST 仍为上一份（若此前有）

#### Scenario: history 通知契约不变

- **WHEN** history CUD 成功并发布既有历史 Redis 通知
- **THEN** 该消息 MUST 仍含 `device_no`、`action` 与 `payload`
- **AND** MUST NOT 为适配 Pro SSE 而删除这些顶层字段
