# Proposal

## Why

Hub 历史表「刷新」和 App 手动刷新目前只是再读一次现有结果：Hub `list` 命中 Redis 全量缓存时可能继续展示与 MySQL 不一致的快照；App 首页冷启、分页、预加载和预测下拉主要打 MySQL-direct 的 `GET /device/history/api/filter`，刷新也不会把 `history:record:list` / `latest` 按库对齐。用户要求手动刷新时用 MySQL 重建 Redis，分页与预加载改走 Redis；历史页顶部下拉在不能 loadMore 时现在也会刷新，这条手势同样必须重建 Redis。

## What Changes

- 显式刷新时，history-service MUST 直查 MySQL 全量历史（含预约），重建 `history:record:list:{deviceNo}` 与 `history:record:latest:{deviceNo}`，再按该次请求切页返回。MUST NOT 走 cache-first 的 `ListDeviceHistory` 再写回。
- 覆盖的手动刷新：Hub `history.html` 历史「刷新」；App 历史页底部上拉；App 历史页顶部下拉且当前不能 loadMore；App 预测页下拉。预测页刷新后的展示仍按滚动 24h 合并与预约 next/last，重建范围是该宝宝全量 list/latest。
- 未带刷新重建语义的 `list` / `v2/list`（含 App 分页、冷启近窗、小组件与预测预加载、App resume 滚动窗、Hub 翻页与使用统计历史 Tab）MUST 继续 Redis 优先；miss 时回源 MySQL 回填。
- 既有 `GET /device/history/api/v2/list` 与 `GET /device/admin/api/history/list` 增加可选 `rebuild` 查询参数。未传或为假时行为与现网一致。本变更不新增 App HTTP 路径，usage denylist 保持现状。
- `GET /device/history/api/filter` 仍直查 MySQL，继续服务语音查史、预约上次发生、临近探针等非首页列表路径。
- 兄弟仓 `flutter_ai_talk` 需同步：上述手势带 `rebuild` 刷新；首页分页/冷启/预加载/resume 改打 `v2/list` 读 Redis。本仓实现服务端与 Hub。

## Capabilities

### New Capabilities

（无。刷新重建与读路径归入既有域。）

### Modified Capabilities

- `history-feeding`：显式刷新按 MySQL 重建全量 list/latest；v2/list 与 admin list 接受可选 `rebuild`；未重建请求仍 Redis 优先；filter 保持 MySQL 直查。
- `admin-hub`：设备运维页历史「刷新」携带 `rebuild`；翻页与筛选重载不重建；使用统计历史 Tab 仍只传既有分页参数。

## Impact

- `internal/services/history`：`RebuildHistoryCacheByDevice` 改为直查 MySQL；v2/admin 列表在 `rebuild` 为真时先重建再切页。
- `GET /device/history/api/v2/list`、`GET /device/admin/api/history/list`：可选 `rebuild`。
- `resource/public/history.html`：刷新按钮带 `rebuild`。
- gateway-app 继续反代既有 `/device/history/api/*` 与 `/device/admin/api/history/*`；不新增 App 路由，不改 `maintenance_skip`。
- 兄弟仓 Flutter：手势刷新、分页与预加载调用约定。
- 需重部署：history-service、gateway-app（Hub 静态页）。App 需发版后手势才会重建。
