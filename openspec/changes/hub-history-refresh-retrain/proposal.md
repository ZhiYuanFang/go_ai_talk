# Proposal

## Why

Hub 设备运维页历史「刷新」已经能按 MySQL 重建历史 list/latest，但不会重训该宝宝的 Pro 机器学习模型。运维改库或对齐缓存后，ML 窗和在线模型仍可能停留在旧样本上，Pro 数字也不会因这次刷新立刻按近窗重学。App 预测下拉已经走 `mutation=rebuild` 近窗重训；Hub 这边缺少对等的运维动作。

## What Changes

- Hub `history.html` 历史事件「刷新」在既有 `rebuild` 对齐 Redis 之后，若该宝宝仍有有效 Pro 绑定，MUST 异步触发 Pro 近窗重训与写回，载荷 `mutation=rebuild`。列表 HTTP MUST 在历史重建完成后返回，MUST NOT 等待 Python 重训完成。
- 重训 MUST 先按 MySQL 预热 `voice:predict:mlhistory:{deviceNo}`，再由 Python 当次近窗重训并推理，Go 按既有 rebuild 写回规则覆盖 Pro 键与展示。写回失败 MUST NOT 把这次历史列表刷新改成错误。
- 无有效 Pro 绑定时 MUST 只重建历史 Redis 并返回列表，MUST NOT 仅为该次刷新训推。
- Hub 翻页、改筛选、增删改后的自动重载、使用统计历史 Tab MUST NOT 因本变更触发重训。App `GET /device/history/api/v2/list` 即使带 `rebuild` 也 MUST NOT 因本变更触发重训。
- 设备预测总览 GET 与总览「刷新」MUST 仍只读，MUST NOT 因本变更改为训练入口。Hub 已连接的 Pro SSE MUST 能看到随后的重训中与写回结果。
- 不新增 App HTTP 路径，不改 usage denylist，不改 Flutter 调用约定。

## Capabilities

### New Capabilities

（无。Hub 刷新重训归入既有域。）

### Modified Capabilities

- `history-feeding`：Hub admin list 在 `rebuild` 为真且历史重建完成后，对有效 Pro 宝宝异步通知 `mutation=rebuild` 写回；App v2 list 的 `rebuild` 不触发重训；列表 HTTP 不等待训推。
- `prediction`：该次写回 MUST 先预热 ML 窗，再按 rebuild 近窗重训并写回；总览只读查询仍 MUST NOT 训练或推理。
- `admin-hub`：历史「刷新」成为运维触发重训的动作；翻页/筛选/使用统计不触发；总览刷新仍只读；Pro 区经既有 SSE 展示重训态。

## Impact

- `internal/controller/history` 与 `internal/services/history`：admin list 在 `rebuild` 成功后检查 Pro 绑定并通知 voice 写回。
- 既有 `POST /voice/internal/api/predict/pro/writeback` 与 Python `mutation=rebuild`；不新增公网或 App 路由。
- `resource/public/history.html`：历史刷新语义扩展；总览刷新保持只读。若页面文案需标明「刷新将触发重训」，随 Hub 静态页一起发。
- 依赖既有 Hub 历史 `rebuild` 与 Pro 写回链路。`history-refresh-rebuild-redis` 尚未归档，本变更以现网已实现的 admin list `rebuild` 为准。
- 需重部署：history-service；若 Hub 文案有改则再发 gateway-app。voice-service / python-prediction 若写回与 rebuild 契约已在线，可不必为新路由发版。
