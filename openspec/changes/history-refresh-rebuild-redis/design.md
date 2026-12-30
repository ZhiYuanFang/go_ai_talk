# Design

## Context

见 `proposal.md`。当前 Hub 历史表 `loadHistory` 只打 `GET /device/admin/api/history/list`，该接口经 `ListDeviceHistoryPageFiltered` → cache-first `ListDeviceHistory`。缓存命中时刷新看不到 MySQL 新行。`RebuildHistoryCacheByDevice` 同样先走 `ListDeviceHistory`，不能当刷新重建用。

App 首页现网几乎不走 Redis 列表：冷启近 7 日、loadMore 游标、预测 7 日 ensure、滚动 24h、小组件预加载都打 `GET /device/history/api/filter`（MySQL-direct）。Flutter 已有 `tryLoadHistoryPageV2`，首页未用。历史页顶部 `_handleRefresh` 在触顶且 `hasMore` 时 loadMore，否则调用 `onRefresh`；底部上拉与预测下拉也是刷新。这些手势目前都不重建 Redis。

## Goals / Non-Goals

**Goals:**
- 手动刷新用 MySQL 覆盖 `history:record:list` 与 `latest`，再返回本次窗口。
- 分页、冷启、预加载、resume 读 Redis 优先的 `v2/list`。
- Hub 刷新重建；翻页与使用统计 Tab 不重建。
- filter 保持 MySQL 直查。

**Non-Goals:**
- 不新增 App HTTP 路径，不改 usage denylist。
- 不把 filter 改成 Redis。
- 不在本仓改 Flutter 规格文件；兄弟仓按本设计改调用。
- 不重建 Pro ML 窗、piece 缓存或事件字典。
- resume 自动刷新不重建 Redis。

## Decisions

1. **既有 list 加可选 `rebuild`，不新增路由**  
   App 用 `GET /device/history/api/v2/list?rebuild=1`，Hub 用 admin list 同名参数。未传兼容旧客户端。备选独立 `POST .../rebuild` 否决：会新增 App 路由，必须再问 usage；刷新还要第二次拉列表。备选每次刷新都直打 filter 否决：对不齐 Redis，分页也无法切到缓存。

2. **重建必须直查 MySQL**  
   新增或改写重建函数：按 `deviceNo` 全量查 `history`（含预约、`id` 倒序），`setHistoryList`（TTL 6h），有行则写 latest（TTL 30s），无行则删除或清空 latest。禁止调用 cache-first `ListDeviceHistory`。切页复用现有 `pageCachedHistory` / 时间或 `eventIds` 过滤。

3. **`rebuild` 真值与透传对齐 `ignoreTimeRange`**  
   `1`/`true`/`yes` 为真。remote/canary 的 v2 客户端把 `rebuild` 放进 query。admin list 仅 Hub 刷新传真。

4. **重建失败降级**  
   MySQL 成功但 Redis 写失败：warning，best-effort 删 stale 键，仍用本次库结果切页返回。MySQL 失败：请求失败，不回放过期缓存。与既有「list patch 失败删键」同向。

5. **App 窗口与重建解耦**  
   刷新手势先 `rebuild=1` 拉当前展示窗口（首页最新近窗或预测 24h）。全量对齐发生在服务端重建，客户端不必一次拉全表。随后分页/预加载不带 `rebuild`。顶部仍能 loadMore 时只 loadMore。预测下拉展示仍 24h 合并 + 预约 next/last，不 force 近 7 日种子。

6. **resume 只读 Redis**  
   回前台滚动 24h 改为 `v2/list` 时间窗且不带 `rebuild`。自动路径避免每次回前台打全表重建。用户要强对齐时用上述手动刷新。

7. **Hub 仅「刷新」按钮重建**  
   `refreshHistoryBtn` 给当前 `loadHistory` 加 `rebuild=1`。翻页、筛选变更、增删改后的 `loadHistory` 不带。使用统计 Tab 不改参数。

## Risks / Trade-offs

- [全量重建打 MySQL] → 仅手动刷新触发；分页仍走 6h list 缓存。  
- [旧 App 不传 rebuild] → 未发版客户端行为与现网 filter 路径并存，直到 Flutter 发版。服务端先上线兼容。  
- [latest TTL 仅 30s] → 刷新仍重写 latest，避免短 TTL 内读到旧最新条。  
- [list 很大] → 与现网 miss 回填相同全量读写；不在本次做分片。  
- [Flutter 规格在兄弟仓] → 本仓 delta 约束调用约定；apply 时需同步 `flutter_ai_talk` 的 home-feeding / history-sync / prediction。

## Migration Plan

1. 先发 history-service（识别 `rebuild` 并直查重建）。  
2. 再发 gateway-app（Hub 静态页刷新带参）。  
3. Flutter 发版后 App 手势才重建；旧包继续 filter。  
回滚：去掉 `rebuild` 处理与 Hub/App 传参即可；未传该参数的列表契约不变。

## Open Questions

无。resume 不重建、重建失败仍返回库结果，已按上文默认写入规格与任务。
