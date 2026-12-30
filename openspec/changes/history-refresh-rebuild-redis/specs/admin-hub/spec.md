# Spec Delta

## ADDED Requirements

### Requirement: 设备运维页历史刷新 SHALL 重建 Redis 后再展示

Hub 设备数据运维页（`history.html`）历史事件「刷新」MUST 经既有 Admin JWT 调用 `GET /device/admin/api/history/list` 并携带真值 `rebuild`。系统 MUST 先按 MySQL 重建该宝宝全量 list 与 latest，再返回当前页、当前 `eventIds` 过滤结果。翻页、改筛选、添加/编辑/删除成功后的自动重载 MUST NOT 携带真值 `rebuild`。刷新 MUST 保持当前勾选的事件筛选。

#### Scenario: 点击刷新带 rebuild

- **WHEN** 运维点击历史事件「刷新」
- **THEN** list 请求 MUST 含真值 `rebuild`
- **AND** 表格 MUST 展示重建后的当前页结果

#### Scenario: 翻页不重建

- **WHEN** 运维只翻到下一页历史
- **THEN** list 请求 MUST NOT 携带真值 `rebuild`

#### Scenario: 刷新保持事件筛选

- **WHEN** 运维已勾选若干事件后点击刷新
- **THEN** 请求 MUST 仍带展开后的 `eventIds`
- **AND** MUST 仍带真值 `rebuild`

### Requirement: 使用统计历史 Tab SHALL 不因本变更加 rebuild

`api-usage-stats` 与 `client-usage-stats` 右侧历史 Tab 请求 `GET /device/admin/api/history/list` 时 MUST 仍只传 `deviceNo`、`page`、`pageSize`。MUST NOT 传 `rebuild`、`eventIds` 或时间窗。

#### Scenario: 使用统计历史请求不含 rebuild

- **WHEN** 运维在使用统计页打开某用户的历史 Tab
- **THEN** list 请求 MUST NOT 携带 `rebuild`
- **AND** MUST 仍含 `deviceNo` 与 `pageSize=50`
