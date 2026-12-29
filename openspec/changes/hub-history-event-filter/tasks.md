# Tasks

## 1. 运维分页列表按多事件过滤

- [x] 1.1 为 `GET /device/admin/api/history/list` 增加可选 `eventIds`，解析逗号分隔正整数并跳过非法片段；未传或空串时结果与现网分页一致。用带/不带 `eventIds` 的请求核对：有值时 `list` 行 `eventId` 均在集合内，且 `total` 等于过滤后条数
- [x] 1.2 分页 Count 与 Page 使用同一事件过滤，排序仍为 `id` 倒序，`pageSize` 上限仍为 100。用过滤后超过一页的数据翻到第 2 页，确认无串页、总数不变
- [x] 1.3 确认 App `GET /device/history/api/list` 与 `GET /device/history/api/filter` 路径与必填契约未改；App list 仍返回未按事件过滤的分页

## 2. Hub 历史表多选筛选

- [x] 2.1 在 `history.html` 历史卡增加多选事件控件，选项来自已加载的事件字典；默认不选表示全部。未勾选时 list 请求 MUST NOT 带有效 `eventIds`（或不传）
- [x] 2.2 勾选变化后回到第 1 页并重新请求 admin list；多选两个叶子后表中只出现这些事件，分页总数与接口 `total` 一致
- [x] 2.3 勾选有子节点的根时，请求 `eventIds` MUST 含该根及全部子孙；在确有子孙历史行时列表不得因只传根 id 而变空
- [x] 2.4 刷新、添加、编辑、删除成功后保持原勾选，并继续带上展开后的 `eventIds`
- [x] 2.5 确认 `api-usage-stats.html` 与 `client-usage-stats.html` 历史 Tab 仍只传 `deviceNo`/`page`/`pageSize`，不传 `eventIds`

## 3. 集成核对

- [x] 3.1 打开真实设备运维页：多选、清空、翻页、改筛选回第 1 页、删除后仍保持筛选均可核对。记录需重部署进程：history-service、gateway-app

## Workflow follow-up

- 发版顺序：先 history-service，再 gateway-app 静态页。
- apply 收尾列出需重部署进程：history-service、gateway-app。
- 归档前将本 change 的 delta 合并进主规格，然后删除 `openspec/changes/hub-history-event-filter/`。
