# Spec Delta

## ADDED Requirements

### Requirement: 设备运维页历史刷新 SHALL 触发有效 Pro 宝宝近窗重训

Hub 设备数据运维页（`history.html`）历史事件「刷新」MUST 继续经既有 Admin JWT 调用 `GET /device/admin/api/history/list` 并携带真值 `rebuild`。该次刷新在历史 Redis 按库对齐后，若该宝宝仍有有效 Pro 绑定，系统 MUST 异步触发近窗重训与 Pro 写回。页面 MUST NOT 等待重训完成才更新历史表。翻页、改筛选、添加/编辑/删除成功后的自动重载 MUST NOT 因本需求额外触发重训。使用统计两页历史 Tab MUST NOT 触发重训。总览「刷新」MUST 仍只读。已连接的 Hub Pro SSE MUST 能展示随后的重训中与写回后的 Pro 数字，MUST NOT 要求运维再点总览刷新才能看到这次重训结果。

#### Scenario: 历史刷新后 SSE 见重训态

- **WHEN** 运维已打开有效 Pro 宝宝运维页并连上 Hub Pro SSE，随后点击历史「刷新」
- **THEN** 历史表 MUST 先展示重建后的当前页
- **AND** Pro 结果区随后 MUST 能经 SSE 看到重训中或写回后的结果
- **AND** MUST NOT 要求运维再次点击总览刷新才看到这次变更

#### Scenario: 翻页与筛选不触发重训

- **WHEN** 运维只翻页或只改历史事件筛选
- **THEN** 页面 MUST NOT 发起带真值 `rebuild` 的历史列表请求
- **AND** 系统 MUST NOT 因该次操作触发近窗重训

#### Scenario: 使用统计历史 Tab 不重训

- **WHEN** 运维在使用统计页打开某用户的历史 Tab
- **THEN** 该次历史列表请求 MUST NOT 携带 `rebuild`
- **AND** MUST NOT 触发 Pro 近窗重训

#### Scenario: 无 Pro 仍能刷新历史

- **WHEN** 该宝宝没有有效 Pro 绑定，运维点击历史「刷新」
- **THEN** 历史表 MUST 仍展示重建后的当前页
- **AND** 页面 MUST NOT 把这次刷新表现为预测训推失败
