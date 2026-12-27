# Proposal

## Why

Pro 轨已能由 prediction 写入下次时刻，但写入时丢掉用量/用时，并把 Pro active-eta 写成空表。选用 Pro 的账号在提醒后缀、锁屏短槽、语音格子和进行中预计结束上比基础轨瘦。同时 prediction 将改为按 Flutter 预测桶学习，Go 必须按桶结果整表写入 Pro 键。

## What Changes

- 开通仍须宝宝非预约历史合计不少于 30 条。
- prediction 推理成功后，Go MUST 把桶级 `eventId`/`nextAt`/`title`/`parentEventName` 与有把握的 `expect*` 整表写入 Pro imminent，并投递带 expect 的 Pro 延时消息。
- Go MUST 把推理给出的 Pro `activeEtas` 整表写入 Pro active-eta，MUST NOT 再写空表占位。推理失败时 Pro 键保持空，MUST NOT 用基础轨回填。
- Pro 快照 MUST 返回桶级事件（含非合并子项）及其 expect 字段，供 App 展示。
- 学习窗口改为每预测桶最近至多 30 条；首训与 CUD 推理按该窗口调用 prediction。跨事件混合 30 条不再作为训推样本。
- 选用、双轨隔离、按轨推送/LA、到期回退保持 `predict-pro-ml-rail` 已实现行为。

跨仓同名变更：`python_ai_talk` / `flutter_ai_talk` 的 `predict-pro-bucket-ml`。归档顺序：先归档 `predict-pro-ml-rail`，再归档本变更。

## Capabilities

### New Capabilities

（无。）

### Modified Capabilities

- `prediction`：Pro 写入必须带 expect 与真实 active-eta；快照按桶返回；训推窗口改为每桶最近至多 30 条。

## Impact

- `internal/clients/prediction/client.go`、`internal/services/voice/predict_pro.go`：解析并写入 expect 与 activeEtas。
- Pro 快照、内部 GET、临近推送与 LA 投影继续读 Pro 键，字段变完整。
- 依赖 python-prediction 按桶推理；Flutter 消费快照 expect 与子项。
