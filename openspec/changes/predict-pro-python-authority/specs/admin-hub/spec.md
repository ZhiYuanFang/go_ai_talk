# Spec Delta

## MODIFIED Requirements

### Requirement: 设备运维页 SHALL 展示机器学习门槛进度与中文说明

设备数据运维页 Pro 结果区 MUST 展示该宝宝机器学习完成态、门槛进度、学习健康与给运维看的中文说明。未完成时 MUST NOT 把 `no_model` 等机器码直接当作运维文案。进度未知 MUST 可区分于 0 条。prediction 不可达时 MUST 用中文说明不可达。页面 MUST 仍经 Admin JWT 读取总览，MUST NOT 在浏览器持有 internal secret。进入页面拉取总览之后，Pro 结果区 MUST 经 Hub Admin Pro SSE 动态更新训练中 / 重训中 / 更新中 / 就绪 / 失败 / 未完成及中文说明，MUST NOT 要求运维反复手动刷新才能看到训练态变化。Pro 数字 MUST 来自 Python 写入的展示快照，MUST NOT 要求页面或 Go 再拉 infer。

#### Scenario: 未满门槛显示进度与中文

- **WHEN** 总览返回机器学习未完成，且门槛进度为 18/30，并带中文说明
- **THEN** Pro 结果区 MUST 显示未完成、18/30 与该中文说明
- **AND** MUST NOT 只展示 `insufficient_samples` 或 `no_model`

#### Scenario: 已完成展示学习健康

- **WHEN** 总览返回机器学习已完成，并带间隔/用时/用量更新次数
- **THEN** Pro 结果区 MUST 显示已完成与这些健康数字

#### Scenario: 进度未知不显示成 0 条

- **WHEN** 总览标明门槛进度未知
- **THEN** 页面 MUST 明示进度暂时未知
- **AND** MUST NOT 把它展示成当前 0 条

#### Scenario: SSE 更新训练态

- **WHEN** 运维已打开某宝宝运维页且 Hub Pro SSE 已连接，随后该宝宝展示态从更新中变为就绪
- **THEN** Pro 结果区 MUST 改为就绪
- **AND** MUST NOT 仍停留在更新中直到整页刷新

## ADDED Requirements

### Requirement: 设备运维页 Pro 区 MUST 经 SSE 动态更新预测数字

设备数据运维页进入后 MUST 订阅 Hub Admin Pro SSE，使 Pro 预测、预警、ETA 与训练态随后续 Python 覆盖的结果动态变更。更新中或失败时 MUST 继续显示上一份 Pro 数字并标明状态，MUST NOT 因推送键暂时为空而改显示暂无。Pro 展示与推送皆空时 MUST 明示暂无，MUST NOT 用基础轨回填。MUST NOT 提供改写 Redis、改选用、触发训练或推理的操作。

#### Scenario: SSE 动态改写 Pro 预测

- **WHEN** 运维页已展示某宝宝上一份 Pro 预测，随后 Python 写入成功并经 Hub SSE 推送新数字
- **THEN** Pro 结果区 MUST 改为新数字与预警
- **AND** MUST NOT 要求运维再次点击刷新才看到这次变更

#### Scenario: 更新中保留上一份

- **WHEN** 运维页已有 Pro 数字，随后该宝宝 history CUD 进入重算
- **THEN** Pro 结果区 MUST 仍显示上一份数字
- **AND** MUST 标明更新中

#### Scenario: Pro 空不得用基础回填

- **WHEN** Pro 展示快照与 Pro 待办均为空且基础待办非空
- **THEN** Pro 预测区 MUST 显示暂无
- **AND** MUST NOT 把基础待办填进 Pro 区

### Requirement: 设备运维页离开或切换宝宝 MUST 结束旧的 Pro SSE

运维离开设备数据运维页，或切换到另一 `deviceNo` 时，页面 MUST 关闭旧的 Hub Admin Pro SSE。MUST NOT 在后台继续用旧连接改写当前页。重连后 MUST 再拉一次总览作为基线，再继续听 SSE。基础轨预测区 MUST NOT 因 Pro SSE 帧被改写。

#### Scenario: 切换宝宝关闭旧流

- **WHEN** 运维从宝宝 A 的运维页进入宝宝 B
- **THEN** 针对 A 的 Hub Pro SSE MUST 被关闭
- **AND** 页面 MUST 按 B 重新拉总览并订阅 B 的 SSE

#### Scenario: Pro 帧不改基础区

- **WHEN** Hub SSE 推送新的 Pro 预测帧
- **THEN** 页面 MUST 只更新 Pro 结果区
- **AND** 基础版预测列表 MUST 保持原基础数据
