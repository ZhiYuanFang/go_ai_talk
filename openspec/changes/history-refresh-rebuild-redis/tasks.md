# Tasks

## 1. MySQL 直查重建历史读模型

- [x] 1.1 将按设备重建改为直查 MySQL 全量历史（含预约）后写入 list（TTL 6h）与 latest；禁止先走 cache-first 全量列表再写回。用「先写入过期 Redis 快照、再改 MySQL、再重建」核对：重建后 list 缓存与库一致
- [x] 1.2 重建在 MySQL 成功但 Redis 写入失败时记 warning、尽量删除 stale 键，并把本次库结果交给调用方切页。用模拟写缓存失败核对：列表仍返回库结果而非错误
- [x] 1.3 为重建补单测：缓存与库不一致时重建覆盖缓存；空设备不写键；无历史时 latest 不残留旧条

## 2. 列表接口可选 rebuild

- [x] 2.1 `GET /device/history/api/v2/list` 与 `GET /device/admin/api/history/list` 接受可选 `rebuild`；`1`/`true`/`yes` 为真。未传时分页与现网一致。用带/不带 `rebuild` 的请求核对
- [x] 2.2 `rebuild` 为真时先重建再按既有分页、时间或 `eventIds` 切页；缓存落后于 MySQL 时刷新结果以库为准。用改库不改缓存后带 `rebuild=1` 的请求核对
- [x] 2.3 remote/canary 的 v2 list 透传 `rebuild`。用 remote 客户端带 `rebuild=1` 核对下游 query
- [x] 2.4 确认 `GET /device/history/api/filter` 路径与 MySQL 直查契约未改，且不要求 `rebuild`
- [x] 2.5 确认未新增 App HTTP 路径，`maintenance_skip` 无增删

## 3. Hub 历史刷新

- [x] 3.1 `history.html` 历史「刷新」请求 admin list 时带真值 `rebuild`，并保持当前 `eventIds`。刷新后表格与接口当前页一致
- [x] 3.2 翻页、改筛选、添加/编辑/删除后的自动重载不带真值 `rebuild`
- [x] 3.3 使用统计两页历史 Tab 仍只传 `deviceNo`/`page`/`pageSize=50`，不传 `rebuild`

## 4. Flutter 兄弟仓调用

- [x] 4.1 在 `flutter_ai_talk` 将历史页底部上拉、顶部下拉且不能 loadMore、预测页下拉改为带真值 `rebuild` 的 `v2/list` 刷新；顶部仍能 loadMore 时只加载更旧页且不带 `rebuild`。用三种手势抓包核对
- [x] 4.2 首页分页、冷启近窗、小组件/预测预加载、resume 滚动 24h 改为不带 `rebuild` 的 `v2/list`（可带时间窗）。确认这些路径不再以 filter 作为主列表源
- [x] 4.3 预约上次、语音/临近等既有 filter 探针保持 filter。预测下拉展示仍为滚动 24h 合并并静默刷新预约 next/last
- [x] 4.4 同步兄弟仓 `home-feeding` / `history-sync` / `prediction` 中与上述调用相关的规格

## 5. 集成核对

- [ ] 5.1 人为让某宝宝 Redis list 落后于 MySQL 后：Hub 刷新、App 底部上拉、不能 loadMore 的顶部下拉、预测下拉均能看到库内新数据，且随后不带 `rebuild` 的分页命中重建后的缓存。记录需重部署：history-service、gateway-app；App 需发版

## Workflow follow-up

- 发版顺序：先 history-service，再 gateway-app 静态页，最后 Flutter。
- apply 收尾列出需重部署进程：history-service、gateway-app；App 手势需客户端发版。
- 归档前将本 change 的 delta 合并进主规格，然后删除 `openspec/changes/history-refresh-rebuild-redis/`。兄弟仓 Flutter 规格在对应仓合并。
- 本变更未新增 App HTTP 路由，无需 usage 确认。
