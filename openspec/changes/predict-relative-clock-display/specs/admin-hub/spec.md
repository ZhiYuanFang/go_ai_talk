# Spec Delta

## MODIFIED Requirements

### Requirement: 设备数据运维预测上报卡片

Hub 设备数据运维页（`resource/public/history.html`）SHALL 提供一张「预测上报」卡片，内含两段：临近待办与进行中 ETA。页面 MUST 使用既有 Admin JWT（`AdminCommon.adminFetch`）调用上述 voice Admin 只读接口，MUST NOT 在浏览器持有或发送 internal secret。卡片 MUST 完整展示各段全部契约字段。时间类字段 MUST 按浏览器本地自然日展示为相对日时分：今日只显示 `HH:mm` 且 MUST NOT 写出「今天」，MUST NOT 显示秒；页面 MAY 在 `title` 保留 unix 秒。词表与总览预测时刻相同。空列表 MUST 明示暂无上报。卡片 MUST 提供刷新；进入页面且 Admin 已登录时 MUST 自动拉取当前页 `deviceNo` 的两段数据。卡片 MUST NOT 提供清空或改写 Redis 的操作。

#### Scenario: 一张卡两段展示

- **WHEN** 运维打开 `/device/admin/history/{deviceNo}` 且 Admin 已登录
- **THEN** 页面展示一张预测上报卡片，内含临近待办与进行中 ETA 两段，并自动请求对应 Admin GET

#### Scenario: 空列表提示

- **WHEN** 任一 Admin GET 返回空 `events` 或空 `items`
- **THEN** 对应段 MUST 显示暂无上报类提示，且 MUST NOT 将空列表表现为系统故障

#### Scenario: 刷新两段

- **WHEN** 运维点击预测上报卡片的刷新
- **THEN** 页面 MUST 重新请求临近待办与进行中 ETA 两段数据并更新展示

#### Scenario: 今日下次预测只显示时分

- **WHEN** 临近待办某条 `nextAt` 落在浏览器本地今天 16:24
- **THEN** 该单元格 MUST 显示「16:24」
- **AND** MUST NOT 含「今天」或秒

#### Scenario: 明天 ETA 带日词

- **WHEN** 进行中 ETA 的预计结束落在浏览器本地明天 08:05
- **THEN** 该单元格 MUST 显示「明天 08:05」

## ADDED Requirements

### Requirement: 设备运维页预测总览时刻 SHALL 按相对自然日展示

设备数据运维页预测上报、基础版与 Pro 版下次预测、进行中 ETA、以及机器学习「最近学习」时刻 MUST 按本地自然日展示相对日时分。与今天相差 −2…+2 日时日词 MUST 为前天 / 昨天 / 今天 / 明天 / 后天；今日 MUST 只显示 `HH:mm` 且 MUST NOT 写出「今天」；MUST NOT 显示秒。更远同年 MUST 为 `M月d日 HH:mm`，跨年 MUST 带年。页面 MAY 在 `title` 保留 unix 秒。接口时刻 MUST 仍为 unix 秒。历史事件表 MUST NOT 因本需求改格式。

#### Scenario: Pro 下次预测是明天

- **WHEN** 总览某条 Pro `nextAt` 落在浏览器本地明天 16:24
- **THEN** Pro 表该格 MUST 显示「明天 16:24」
- **AND** MUST NOT 显示完整年月日时分秒

#### Scenario: 最近学习在今天

- **WHEN** 机器学习已完成且 `trainedAt` 落在浏览器本地今天 09:10
- **THEN** 「最近学习」MUST 显示「09:10」
- **AND** MUST NOT 含「今天」或秒

### Requirement: 设备运维页预测原因与预警钟点 SHALL 按观看时刻翻译

Hub 展开 Pro 预测原因时，本来预计、其它事件开始、调整后 `nextAt` 与预计结束 MUST 用与总览相同的相对自然日时分规则现算。页面 MUST NOT 把原因摘要里的 `MM-dd HH:mm` 当作最终可读钟点。Pro 预警句子 MUST 把判断时刻译成同一套相对日时分；有正 `judgedAt` 时 MUST 用该 unix 重排，缺省时 MAY 从句子中的 `MM-dd HH:mm` 回退解析。展示 MUST 按打开或刷新页面时的本地自然日计算，MUST NOT 依赖 Redis 里预先写好的相对日词。

#### Scenario: 展开原因看到明天

- **WHEN** 运维展开一条 Pro 原因，本来预计落在本地明天 15:00，调整后落在本地明天 16:24
- **THEN** 展开区 MUST 能读到「明天 15:00」与「明天 16:24」
- **AND** MUST NOT 把「01-02 15:00」一类数字日期当作最终钟点

#### Scenario: 预警句子译出判断时刻

- **WHEN** Pro 预警带正 `judgedAt`，且该时刻落在本地今天 12:22
- **THEN** 预警句子中的判断时刻 MUST 显示为「12:22」
- **AND** MUST NOT 仍只显示「01-01 12:22」
- **AND** MUST NOT 含「今天」或秒
