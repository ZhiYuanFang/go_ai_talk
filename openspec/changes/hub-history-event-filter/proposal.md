# Proposal

## Why

Hub 设备数据运维页的历史表只能按页翻该宝宝全部记录，排障时无法只看某几个事件。事件字典已在页内加载，缺的是服务端按多事件过滤后再分页，避免只筛当前页导致漏数和总数错误。

## What Changes

- 设备详情页「历史事件」增加多选事件筛选：可同时勾选多个事件，默认不选表示全部事件。
- `GET /device/admin/api/history/list` 增加可选 `eventIds`（逗号分隔）。有值时列表与 `total` 均按这些 `eventId` 过滤后再分页；未传或空串行为与现网一致。
- 勾选有子节点的根事件时，筛选集合 MUST 展开为该根及其全部子孙 id，再与其它勾选项求并集，避免根 id 对不上叶子历史行。
- 筛选变更后回到第 1 页；刷新、添加、编辑、删除后保持当前勾选。
- 使用统计两页嵌入的历史 Tab 仍只传 `deviceNo`/`page`/`pageSize`，不传 `eventIds`。
- 不改 App `GET /device/history/api/list` 与 `GET /device/history/api/filter` 契约；本变更不加时间窗筛选。

## Capabilities

### New Capabilities

（无。Hub 历史多事件筛选归入既有域。）

### Modified Capabilities

- `admin-hub`：设备数据运维页历史表支持多选事件筛选；勾选根事件时展开子树；使用统计历史 Tab 仍不传事件过滤。
- `history-feeding`：运维分页列表接受可选 `eventIds`，过滤后分页；App 列表与 filter 契约不变。

## Impact

- `resource/public/history.html`：多选控件与 list 查询参数。
- `GET /device/admin/api/history/list`、history-service 分页查询。
- gateway-app 继续反代既有 `/device/admin/api/history/*`；静态页随 gateway-app 发布。
- 需重部署：history-service、gateway-app。
