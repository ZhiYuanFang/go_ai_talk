# Proposal

## Why

Hub 设备运维页在 Pro 写回失败时只能看到「失败」和一句通用中文。预测服务超时、HTTP 错误、Python 异常、关闭推演集合读失败、Redis 写入失败在页面上无法区分，运维只能翻 voice / prediction 日志。需要在 Hub 专用字段上给出粗粒度中文原因，并带上 Python 或写回现场的 detail，方便定位问题出在哪一步。

## What Changes

- Pro 展示快照在 `displayStatus=failed` 时额外保存 Hub 专用失败定位字段：机器码、粗粒度中文说明、截断后的 detail。App 继续使用既有通用 `message`，MUST NOT 把这些定位字段下发给 App 快照或 App SSE。
- 写回失败时按步骤归类：预测服务未配置、预测服务不可达、预测 HTTP 非成功、响应无法解析、关闭推演集合读不到、Pro 推送键写入失败、展示快照写入失败。HTTP 失败时 detail MUST 尽量带上 Python 返回正文（如 FastAPI `detail`）。
- voice Admin 总览与 Hub Admin Pro SSE 返回上述 Hub 字段。设备运维页在展示态失败时显示中文原因与 detail。非失败态清空这些字段。
- 失败后仍保留上一份 Pro 数字；推送键仍保持空。不改 App 失败文案，不把 Python `reason` 机器码直接当作 Hub 唯一文案。
- `incomplete` 的窗缺失、缺新增行映射、以及 ML status「当前无失败」本次不改。不要求 Python 新增结构化错误码；沿用现有 502 `detail`。

## Capabilities

### New Capabilities

（无。Hub 失败定位归入既有域。）

### Modified Capabilities

- `prediction`：写回失败时写入 Hub 专用原因码、中文说明与 detail；总览透传；App 快照与对 App 下发的展示载荷不得包含这些字段。
- `admin-hub`：设备运维页 Pro 区在失败时展示 Hub 专用中文原因与 detail，并随 Hub SSE 更新。
- `gateway-edge`：Hub Admin Pro SSE 可携带 Hub 失败定位字段；App Pro SSE 下发前 MUST 去掉这些字段。

## Impact

- `internal/clients/prediction`：非 200 时保留 HTTP 状态与 Python 响应 detail，供写回归类。
- `internal/services/voice`：失败写回写入 Hub 字段；总览透传。
- `GET /voice/admin/api/predict/device-overview` 增加 Hub 失败定位字段。
- `gateway-app`：同一 Redis 通知扇出时，App SSE 与 Hub SSE 载荷分流。
- `resource/public/history.html`：失败时展示原因与 detail。
- App `GET /device/api/predict/pro/snapshot` 与 App SSE 契约保持现有展示字段。
- 不改兄弟仓 `python_ai_talk`、`flutter_ai_talk`。
- 需重部署：voice-service、gateway-app。
