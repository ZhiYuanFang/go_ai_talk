# Design

## Context

见 `proposal.md`。`history.html` 的历史表调用 `GET /device/admin/api/history/list`，只带 `deviceNo`/`page`/`pageSize`。`HistoryAdminCtrl.List` 再转给与 App 相同的 `ListHistoryPage`。App 另有 `GET /device/history/api/filter`，能按 `eventIds` 过滤但无分页、走 App Bearer，且 limit 上限 500。页启动时已拉 `/device/admin/api/event/list`，含 `parentId`。使用统计两页也打同一 admin list，且规格要求不传时间窗。

## Goals / Non-Goals

**Goals:**
- 多选事件后服务端过滤再分页，`total` 与列表一致。
- 勾选有子根时由页面展开子孙 id。
- App list/filter、使用统计历史 Tab 请求保持现状。

**Non-Goals:**
- 不加时间窗、备注筛选。
- 不让 Hub 改走 App filter。
- 不在服务端解析事件树。
- 不改使用统计页 UI。

## Decisions

1. **扩展 admin list，不复用 App filter**  
   给 `DeviceAdminHistoryListReq` 增加可选 `eventIds`。Admin 控制器解析后走带事件过滤的分页查询。App `DeviceHistoryListReq` 与 `ListHistoryPage` 不增加该参数，避免 App 契约被带着改。备选「Hub 用 App token 调 filter」否决：鉴权面不同，且无 `total`。备选「只筛当前页」否决：分页与总数会错。

2. **过滤发生在 Count 与 Page 之前**  
   `eventIds` 非空时对 `history.event_id` 做 `WhereIn`。空或未传不加该条件。非法逗号片段跳过，与现网 App filter 解析一致。pageSize 上限仍为 100。排序仍 `id` 倒序。

3. **子树展开在 Hub 页完成**  
   页面已有事件字典。勾选某 id 时，若存在以其为祖先的节点，把该 id 及全部子孙并入请求。服务端只认收到的 id 列表，不查 device 事件表。这样 history-service 不跨库，也与 App `catalogSubtreeEventIds` 语义对齐。只传根 id 的手工请求不会自动展开——Hub 页 MUST 展开。

4. **多选 UI 放在历史卡标题行**  
   用可勾选列表（字典按现有事件顺序即可，MAY 做成与事件管理页相近的树序）。默认全不选。提供「全部」以清空勾选。勾选变化将 `historyPage` 置 1 再 `loadHistory`。刷新/增删改继续读当前勾选。

5. **使用统计 Tab 不传 eventIds**  
   两页继续只传 `deviceNo`/`page`/`pageSize`。admin list 的新参数对它们是缺省兼容。

## Risks / Trade-offs

- [手工只传根 id] → 规格要求 Hub 展开；接口文档写明服务端精确匹配。  
- [事件很多] → 多选列表可滚动；不在本次做搜索框，除非实现中发现不可用。  
- [eventIds 过长] → 字典规模远小于 URL 上限；仍去重后再拼接。  
- [先发静态页、后发 history] → 旧服务会忽略未知 query 或报错，取决于绑定；发版先 history-service 再 gateway-app 静态页。

## Migration Plan

1. 先发 history-service，使 admin list 接受可选 `eventIds`。  
2. 再发 gateway-app，更新 `history.html`。  
回滚：恢复静态页即可回到无筛选；旧页不传 `eventIds`，新服务保持兼容。

## Open Questions

无。多选、根展开子孙、服务端分页过滤、App 与使用统计契约不变，均已按探索结论锁定。
