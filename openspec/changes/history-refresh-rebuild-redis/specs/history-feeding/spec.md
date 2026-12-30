# Spec Delta

## ADDED Requirements

### Requirement: 显式刷新 MUST 用 MySQL 重建历史 list 与 latest

当 `GET /device/history/api/v2/list` 或 `GET /device/admin/api/history/list` 的 `rebuild` 为真时，系统 MUST 按该 `deviceNo` 直查 MySQL 全量历史（含预约），写入 `history:record:list:{deviceNo}` 与 `history:record:latest:{deviceNo}`，再按该次请求既有分页、时间或事件过滤切页。MUST NOT 先读可能过期的全量 list 缓存再写回。`deviceNo` 为空时 MUST 保持现网空分页，MUST NOT 重建。

#### Scenario: 刷新后缓存与库一致

- **WHEN** 该宝宝 Redis 全量 list 与 MySQL 不一致，调用方以 `rebuild=1` 请求 v2 list 或 admin list
- **THEN** 随后读取该宝宝全量 list 缓存 MUST 与本次 MySQL 全量一致
- **AND** 响应 `list`/`total` MUST 等于按本次请求条件对权威库切页的结果

#### Scenario: 空设备号不重建

- **WHEN** v2 list 或 admin list 的 `deviceNo` 为空且 `rebuild` 为真
- **THEN** 系统 MUST 返回空分页且 MUST NOT 写入历史 list/latest 缓存

### Requirement: 列表接口 SHALL 接受可选 rebuild 查询参数

`GET /device/history/api/v2/list` 与 `GET /device/admin/api/history/list` MUST 接受可选查询参数 `rebuild`。`1`、`true`、`yes`（大小写不敏感）MUST 视为真。未传、空串或其它值 MUST 视为假，列表行为 MUST 与本变更前该接口一致。本参数为 additive 扩展，MUST NOT 要求未升级客户端才能继续分页读取。remote/canary 模式下 MUST 把该参数透传到 history-service。

#### Scenario: 未传 rebuild 保持现网

- **WHEN** 客户端请求 v2 list 或 admin list 且不传 `rebuild`
- **THEN** 系统 MUST 仍按 Redis 优先切页
- **AND** HTTP 路径、分页字段与响应形状 MUST 保持不变

#### Scenario: 真值触发重建

- **WHEN** 已鉴权调用方以 `rebuild=true` 请求 v2 list
- **THEN** 系统 MUST 先按 MySQL 重建该宝宝 list 与 latest，再返回该次切页

#### Scenario: remote 透传 rebuild

- **WHEN** history 以 remote 或 canary 模式处理带 `rebuild=1` 的 v2 list
- **THEN** 下游 history-service MUST 收到同一 `rebuild` 语义并执行重建

### Requirement: 重建失败时列表仍以本次 MySQL 结果为准

当 `rebuild` 为真且 MySQL 查询成功、但写入 Redis 失败时，系统 MUST 记录 warning，SHOULD 删除该宝宝可能过期的 list/latest 键，并 MUST 仍用本次 MySQL 全量切页返回。MUST NOT 因缓存写入失败把已成功的库查询改成错误响应。MySQL 查询失败时 MUST 返回错误，MUST NOT 用过期缓存冒充刷新成功。

#### Scenario: 写缓存失败仍返回库结果

- **WHEN** `rebuild` 为真、MySQL 全量读取成功、Redis 写入失败
- **THEN** 响应 MUST 含按本次库结果切出的分页
- **AND** 系统 MUST 记录 warning

#### Scenario: 查库失败不回退旧缓存

- **WHEN** `rebuild` 为真且 MySQL 全量查询失败
- **THEN** 该次列表请求 MUST 失败
- **AND** MUST NOT 把刷新前的 Redis list 当作成功响应返回

### Requirement: App 显式刷新手势 MUST 携带 rebuild

App 历史页底部上拉、历史页顶部下拉且当前不能 loadMore、以及预测页下拉，调用历史列表时 MUST 携带真值 `rebuild`。历史页顶部下拉且仍能 loadMore 时 MUST 只加载更旧页，MUST NOT 携带真值 `rebuild`。预测页刷新后的展示窗口 MUST 仍为滚动 24h 合并，并可继续静默刷新预约 next/last；`rebuild` 重建的是该宝宝全量 list 与 latest。

#### Scenario: 不能 loadMore 的顶部下拉也重建

- **WHEN** 用户在历史页顶部下拉，且当前不能再 loadMore
- **THEN** 客户端 MUST 发起带真值 `rebuild` 的列表刷新

#### Scenario: 仍能 loadMore 的顶部下拉不重建

- **WHEN** 用户在历史页顶部下拉，且仍有更旧页可加载
- **THEN** 客户端 MUST 只请求更旧页
- **AND** MUST NOT 携带真值 `rebuild`

#### Scenario: 底部上拉与预测下拉重建

- **WHEN** 用户完成历史页底部上拉刷新，或完成预测页下拉刷新
- **THEN** 该次历史列表请求 MUST 携带真值 `rebuild`

### Requirement: 首页列表读路径 SHALL 改走 Redis 优先的 v2 list

App 历史分页、冷启近窗、小组件与预测预加载、以及未要求重建的 resume 滚动窗读取 MUST 调用 Redis 优先的 `GET /device/history/api/v2/list`（可带既有 `startTime`/`endTime`/`limit`/`page`）。`GET /device/history/api/filter` MUST 继续直查 MySQL，供语音查史、预约上次发生、临近探针等非上述首页列表路径使用。filter 请求 MUST NOT 因本变更改为重建 Redis。

#### Scenario: 分页不重建

- **WHEN** App 为加载更旧历史请求 v2 list 且不传 `rebuild`
- **THEN** 系统 MUST Redis 优先切页
- **AND** MUST NOT 仅因该分页请求直查 MySQL 全表（缓存命中时）

#### Scenario: filter 仍直查库

- **WHEN** 客户端调用 `GET /device/history/api/filter`
- **THEN** 系统 MUST 仍按既有 filter 契约直查 MySQL
- **AND** MUST NOT 要求该请求携带 `rebuild`

## MODIFIED Requirements

### Requirement: v1/v2 历史翻页 SHALL 优先读全量 list 缓存

`GET /device/history/api/list` 与未带真值 `rebuild` 的 `GET /device/history/api/v2/list`（含后台带 eventIds 且未带真值 `rebuild` 的分页）MUST 优先读全量 list 缓存。命中后 MUST 在服务端按既有分页、时间或事件过滤与 `id` 倒序切页。HTTP 路径、字段、分页参数与响应形状 MUST 保持不变。缓存 miss 时 MUST 回源 MySQL 回填全量后再切页。当 v2 list 或 admin list 的 `rebuild` 为真时，MUST 跳过可能过期的全量缓存命中，按「显式刷新 MUST 用 MySQL 重建历史 list 与 latest」重建后再切页。

#### Scenario: 连续翻页命中缓存

- **WHEN** 该宝宝全量 list 缓存仍有效，客户端连续请求两页未带真值 `rebuild` 的 v1 或 v2 list
- **THEN** 第二次 MUST NOT 再按页查询 MySQL
- **AND** `list`/`total`/`page`/`pageSize` MUST 与既有契约一致

#### Scenario: 翻页缓存未命中回源

- **WHEN** 全量 list 缓存不存在，客户端请求未带真值 `rebuild` 的 v1 或 v2 list
- **THEN** 系统 MUST 从 MySQL 取得权威历史并回填
- **AND** 响应 MUST 仍返回该次请求对应的分页结果

#### Scenario: rebuild 跳过旧缓存命中

- **WHEN** 全量 list 缓存仍存在但已落后于 MySQL，客户端以 `rebuild=1` 请求 v2 list
- **THEN** 系统 MUST NOT 按旧缓存切页作为刷新结果
- **AND** MUST 先按 MySQL 重建后再返回切页
