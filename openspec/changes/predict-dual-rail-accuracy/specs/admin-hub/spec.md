# Spec Delta

## MODIFIED Requirements

### Requirement: Hub SHALL expose admin read-only 7-day predict accuracy by event root

history-service MUST 提供 Admin 鉴权只读 API：按 `deviceNo` 返回近 7 个上海自然日、按事件根聚合的准确率。MUST 接受可选 `rail=basic|pro`，省略则为基础轨。日 % MUST 为当日合成分均值四舍五入；无样本日 MUST 为 null。读路径 MUST NOT 重放伪造缺失预计。

#### Scenario: Day with samples returns percent

- **WHEN** Admin 查询某 `deviceNo` 的基础轨，且某根在某上海自然日有合格样本，其合成分均值四舍五入为 50
- **THEN** 该日对该根的 `dailyPercents` MUST 为 `50`（或等价整数 50）

#### Scenario: Day without samples omits percent

- **WHEN** 某根在窗口某日零合格样本
- **THEN** 该日 percent MUST 为 null/省略
- **AND** MUST NOT 返回 `0` 冒充有样本

#### Scenario: Row without expectStartTime is not scored

- **WHEN** 基础轨查询中 history 行缺少正 `expectStartTime`
- **THEN** 该行 MUST NOT 计入任何日的基础样本

#### Scenario: Pro rail ignores basic expect

- **WHEN** Admin 以 `rail=pro` 查询，某行仅有基础 `expectStartTime`、没有正 `proExpectStartTime`
- **THEN** 该行 MUST NOT 计入 Pro 日样本

#### Scenario: Omitted rail stays basic

- **WHEN** Admin 查询准确率总览且未传 `rail`
- **THEN** 系统 MUST 按基础轨已存 `expectStartTime` 计分
- **AND** MUST NOT 改读 Pro 列

#### Scenario: Composite scoring replaces hit-rate

- **WHEN** 某根某日仅有一条合格样本，|实际开始−预计开始|≤1800 秒且无量维
- **THEN** 该日 `dailyPercents` MUST 为 `100`
- **AND** MUST NOT 再按 1800 秒命中条数占比计日 %

#### Scenario: Quantity uses weighted composite

- **WHEN** 某合格行同时有开始时刻与用量维
- **THEN** 该行合成分 MUST 为 `0.7*S_time+0.3*S_qty`
- **AND** `S_qty` 在相对误差为 0 时 MUST 为 100，相对误差 ≥0.5 时 MUST 为 0

### Requirement: Hub SHALL expose admin day summary of expect vs actual samples

history-service MUST 提供 Admin 鉴权只读 API，列出某 `deviceNo`、某事件根、某上海自然日的合格准确率样本。MUST 接受可选 `rail=basic|pro`，省略则为基础轨。每条 MUST 含预计开始、实际开始与合成分 `score`。空日 MUST 返回空列表。

#### Scenario: Day summary lists hit and miss

- **WHEN** 某日某根有一条时间对齐满分与一条时间对齐零分的合格样本
- **THEN** 响应列表 MUST 含两条
- **AND** 各条 MUST 带对应的 expect/actual 开始时刻与合成分 `score`

#### Scenario: Pro day summary uses Pro columns

- **WHEN** Admin 以 `rail=pro` 查询某日明细，且合格行已存 Pro 预计
- **THEN** 样本中的预计开始 MUST 等于该行 `proExpectStartTime`
- **AND** MUST NOT 改用该行基础 `expectStartTime`

#### Scenario: Quantity fields appear when present

- **WHEN** 某合格样本同时有预计用量与实际用量
- **THEN** 该条 MUST 带回对应预计量与实际量字段

### Requirement: Device history Hub page SHALL show a vertical accuracy card list like the App prediction list

设备运维页 `history.html` MUST 提供与 Redis「预测上报」分开的「预测准确率」区，并用 Admin 准确率 API 画出事件根近 7 日柱。该区 MUST 同时展示基础轨与 Pro 轨。有样本日 MUST 显示柱与整数 %，null 日 MUST NOT 画柱或 `0%`。宽屏 MUST 左右分栏（卡列表 + 日小结）。日 % MUST 跟合成分，MUST NOT 再按 30 分钟命中率展示。

#### Scenario: Bars mirror API null days

- **WHEN** API 某日 percent 为 null
- **THEN** Hub 该日槽位 MUST 不显示柱与 `0%`

#### Scenario: Tap bar shows summary columns

- **WHEN** 运维点击某卡有样本的日柱
- **THEN** 小结区 MUST 列出预计开始、实际开始与合成分
- **AND** MUST NOT 仅依赖跳转其它路由作为主呈现

#### Scenario: Hub shows both rails

- **WHEN** 运维打开某设备运维页的预测准确率区
- **THEN** 页面 MUST 能分别展示基础轨与 Pro 轨的近 7 日柱
- **AND** MUST NOT 把基础轨日 % 标成 Pro 准确率
