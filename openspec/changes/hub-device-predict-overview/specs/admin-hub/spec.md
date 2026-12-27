# Spec Delta

## ADDED Requirements

### Requirement: 设备运维页 SHALL 列出对应账号的在用版本与 Pro 开通

Hub 设备数据运维页（`/device/admin/history/{deviceNo}` 的 `history.html`）MUST 列出该宝宝对应的全部 wx。每行 MUST 展示 `wxId`、当前在用版本（有效轨 `basic` 或 `pro`）以及是否开通 Pro。已开通但仍在用基础 MUST 同时显示开通为是、在用为基础。页面 MUST 经 Admin JWT 调用本变更新增的 voice Admin 只读聚合，MUST NOT 在浏览器持有 internal secret。空绑定 MUST 明示暂无账号。列表被截断时 MUST 明示未列全。

#### Scenario: 打开详情看到账号表

- **WHEN** 运维打开某 `deviceNo` 运维页且 Admin 已登录，该宝宝有绑定 wx
- **THEN** 页面 MUST 列出这些 wxId，并展示每人在用版本与是否开通 Pro

#### Scenario: 已开通未选用仍显示基础

- **WHEN** 某 wx 持有有效 Pro 但当前有效轨为基础
- **THEN** 该行 MUST 显示已开通 Pro，且在用版本 MUST 为基础

#### Scenario: 无绑定

- **WHEN** 该 `deviceNo` 没有任何对应 wx
- **THEN** 账号区 MUST 明示暂无账号，MUST NOT 表现为系统故障

### Requirement: 设备运维页 SHALL 按宝宝展示两轨预测与 Pro 预警及训练态

同一运维页 MUST 按宝宝展示基础版下次预测与 Pro 版下次预测，MUST NOT 按每个 wx 拆成多套预测表。两轨条目 MUST 至少含 `eventId`、`nextAt`、`title`，有则展示 expect 字段；时间 MUST 可读。Pro 结果区 MUST 展示 Python 预警（`level`/`eventId`/`code`/`message`）以及这台宝宝机器学习是否完成；未完成或 prediction 不可达时 MUST 展示可区分的未完成/不可达态，MUST NOT 把空 Pro 列表说成基础结果。空列表 MUST 明示暂无。页面 MUST 提供刷新；Admin 已登录进入时 MUST 自动拉取。MUST NOT 提供改写 Redis、改选用、触发训练或推理的操作。既有「预测上报」「预测准确率」卡片 MUST 保留。

#### Scenario: 两轨结果并列

- **WHEN** 基础待办与 Pro 待办均有数据
- **THEN** 页面 MUST 分别列出基础版与 Pro 版各事件下次预测
- **AND** MUST NOT 只展示其中一轨

#### Scenario: Pro 区显示训练完成

- **WHEN** prediction 只读状态表明该宝宝已有可用在线模型
- **THEN** Pro 结果区 MUST 显示机器学习已完成

#### Scenario: Pro 空不得用基础回填

- **WHEN** Pro 待办为空且基础待办非空
- **THEN** Pro 预测区 MUST 显示暂无
- **AND** MUST NOT 把基础待办填进 Pro 区

### Requirement: 设备运维预测账号与双轨区宽屏 SHALL 左右分栏

上述新区块在宽屏 MUST 将基础版预测与 Pro 版预测（含预警与训练态）左右并列，账号表可置于两轨上方或左侧。窄屏 MAY 上下堆叠且功能仍可用。

#### Scenario: 宽屏两轨分栏

- **WHEN** 运维在宽屏打开设备数据运维页
- **THEN** 基础版预测与 Pro 版预测 MUST 左右可见，MUST NOT 只能靠整页长滚才能看到另一轨
