# Proposal

## Why

Pro 预测页目前只能靠 Flutter 自己再 GET 快照；首训、CUD 重算或后台重训完成后，页面不知道何时该更新。CUD 还会立刻清空 Pro Redis，切到 Pro 或重算期间容易看到空结果。需要由 Go 经 SSE 把训练态和最新预测推到已选用 Pro 的 App 与 Hub，并在重算/失败时继续展示上一份数字。

## What Changes

- 预测页在当前选用为 Pro 时，刷新仍主动 GET 一次 Pro 快照；之后由 Go 转发的 SSE 更新数字与状态。Python 仍不对外暴露。
- 新增 App Pro SSE 与 Hub Admin Pro SSE。仅当前选用 Pro 且权益有效的 App 连接接收训练态与快照；已开通但未选用 Pro 的账号 MUST NOT 提前收到训练态。
- 推送权威键与展示快照分离：CUD 仍立刻作废 Pro 待办以免旧 `nextAt` 误推；页面、Hub、锁屏展示继续用上一份展示快照，并标更新中。
- 切到 Pro 且展示/待办为空时，`PUT` 选用立即返回，服务端异步 infer（无模型则先首训），完成后经 SSE 补数字。
- infer 失败后，App / Hub / 锁屏短暂继续显示上一份，并给出失败中文说明；推送键保持空，不得用基础轨回填。
- 后台重训完成后，Python 回调 Go；Go 立即再 infer 并改预测数字，再 SSE 通知。
- 快照与 SSE 携带机器学习状态（训练中 / 重训中 / 更新中 / 就绪 / 失败 / 未完成）及中文说明。
- Hub 设备运维页 Pro 区在进入时拉一次总览，随后用 Admin SSE 动态更新 Pro 预测、预警与训练态。

跨仓同名变更：`python_ai_talk`（重训完成回调）、`flutter_ai_talk`（进页 GET + App SSE）。

归档顺序：先归档已完成的 `predict-pro-ml-rail`、`predict-pro-bucket-ml`、`predict-voice-wxid`、`hub-device-predict-overview`，再归档本变更。主规格尚未合并上述 delta 时，实现 MUST 按已落地双轨行为叠加本变更。

## Capabilities

### New Capabilities

（无。SSE 通知、展示快照与重训后再推理归入既有域。）

### Modified Capabilities

- `prediction`：展示快照与推送键分离；切 Pro 空结果异步补 infer；重训完成后立刻再 infer 并改数字；快照含训练态；失败保留上一份展示。
- `history-feeding`：CUD 仍作废 Pro 推送键，但 MUST 保留展示快照并标更新中；失败不得清空上一份展示。
- `gateway-edge`：登记 App 与 Hub 的 Pro SSE；JWT/Admin 鉴权；路径级禁缓冲；usage 排除长连接。
- `admin-hub`：设备运维页 Pro 区经 Admin SSE 动态更新预测、预警与训练态。
- `platform-deploy`：为新 SSE 精确路径文档化禁缓冲；voice 可接收 prediction 内部回调。

## Impact

- `internal/services/voice`：展示快照键、状态机、异步 infer、重训完成后再 infer、Redis 通知。
- `internal/services/history`：CUD 不再删除展示快照。
- `gateway-app`：App/Hub SSE Hub 与订阅。
- `history.html`：Pro 区订阅 Admin SSE。
- 兄弟仓：prediction 重训完成回调；Flutter 预测页 GET+SSE。
- 需重部署：voice、history、gateway-app；python-prediction 由兄弟仓发布。
