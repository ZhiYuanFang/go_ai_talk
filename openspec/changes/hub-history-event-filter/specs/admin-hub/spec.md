# Spec Delta

## ADDED Requirements

### Requirement: 设备运维页历史表 SHALL 支持多选事件筛选

Hub 设备数据运维页（`/device/admin/history/{deviceNo}` 的 `history.html`）历史事件区 MUST 提供多选事件筛选。运维 MUST 能同时勾选多个事件。未勾选任何事件时 MUST 视为全部事件。勾选变更后 MUST 请求服务端过滤后的分页结果，MUST NOT 只过滤当前已加载页。勾选有子节点的根事件时，请求 MUST 包含该根及其全部子孙 `eventId`，再与其它勾选项求并集。筛选 MUST 经既有 Admin JWT 调用 `GET /device/admin/api/history/list` 并携带 `eventIds`。

#### Scenario: 多选两个事件后只看到这些事件

- **WHEN** 运维同时勾选两个叶子事件并查看历史表
- **THEN** 表中每一行的 `eventId` MUST 属于这两个事件
- **AND** 分页总数 MUST 等于该过滤条件下的记录数

#### Scenario: 未勾选保持全部事件

- **WHEN** 运维未勾选任何事件
- **THEN** 历史表 MUST 仍按该宝宝全部事件分页展示

#### Scenario: 勾选有子的根展开子孙

- **WHEN** 运维只勾选一个有子节点的根事件，且该宝宝存在子孙事件的历史行
- **THEN** 列表 MUST 能包含这些子孙事件行
- **AND** MUST NOT 因根 `eventId` 与叶子行不一致而得到空表（在确有子孙记录时）

#### Scenario: 变更筛选回到第一页

- **WHEN** 运维已翻到第 2 页后更改事件勾选
- **THEN** 页面 MUST 从第 1 页重新加载过滤结果

### Requirement: 设备运维页历史筛选 SHALL 在刷新与增删改后保持

历史表的事件勾选 MUST 在刷新、添加、编辑、删除成功后保持。重新加载 MUST 继续带上当前展开后的 `eventIds`。MUST NOT 因一次写操作自动清空筛选。

#### Scenario: 删除后仍保持筛选

- **WHEN** 运维已勾选若干事件，随后删除其中一条历史成功
- **THEN** 表格 MUST 仍按原勾选事件过滤
- **AND** MUST 仍停留在过滤后的分页语义中

## MODIFIED Requirements

### Requirement: History tab SHALL load device history via existing admin list without time filter

When the history tab is active for a selected user row that has a non-empty `deviceNo`, the page MUST fetch via existing `GET /device/admin/api/history/list` using only `deviceNo`, `page`, and `pageSize` (MUST NOT send `startTime`/`endTime` or `eventIds`). History pagination page size MUST be fixed at **50**. The table MUST present columns aligned with the Hub device history page list (at least: ID, 事件名, 数量/时长, 开始时间, 结束时间, 备注) in read-only form.

#### Scenario: Fetch without time bounds

- **WHEN** 选中一带 `deviceNo` 的用户且历史 Tab 激活
- **THEN** list 请求 MUST 含 `deviceNo` 与 `pageSize=50`，MUST NOT 依赖 startTime/endTime 查询参数
- **AND** MUST NOT 携带 `eventIds`

#### Scenario: Columns match history page

- **WHEN** 历史列表有数据
- **THEN** 表头 MUST 含事件名、数量/时长、开始时间、结束时间、备注（或与 history.html 历史表等价列集合，不含操作）

#### Scenario: No device number

- **WHEN** 选中行 `deviceNo` 为空
- **THEN** 历史 Tab MUST 显示无设备提示且 MUST NOT 发起有效 list 拉取
