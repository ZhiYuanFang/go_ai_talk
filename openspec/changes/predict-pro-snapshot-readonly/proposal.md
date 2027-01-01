# Proposal

## Why

选用 Pro 后，App 只要 GET 一次 Pro 快照，Go 就会异步 `mutation=rebuild` 近窗重训。预测页下拉、进页、切宝宝、CUD 事后管线、关推演对齐数字、以及快照缺失时的「刷新」，都会顺带走这条读接口，把机器学习拉去重训。产品要求 Flutter 侧刷新不再重训，手动重训只保留 Hub 设备详情页历史「刷新」。

## What Changes

- **BREAKING**（相对现网快照副作用）：已登录 `GET /device/api/predict/pro/snapshot` MUST 只读返回当前 Redis 展示、告警、进行中 ETA 与展示态。该次 GET MUST NOT 启动 Pro 写回，MUST NOT 向 Python 取数，MUST NOT 因本次读取近窗重训或改写 Pro 键。
- Flutter 继续 GET 快照做展示对齐；服务端去掉读路径上的写回后，下拉、进页、切宝宝、CUD 事后再拉快照、关推演后再拉快照、快照缺失「刷新」，都不再因这次 GET 重训。
- 历史 CUD、关推演上报、Pro 开通 ensure、切到 Pro 且展示为空时的补写回、满 24 小时 CUD 后的异步重训回调、以及 Hub 设备详情历史「刷新」，仍按既有路径写回。CUD 在模型可用时仍只推理。
- App `GET /device/history/api/v2/list` 即使带真值 `rebuild`，仍只按 MySQL 重建历史 Redis，MUST NOT 因本变更变成重训入口。
- Hub 设备详情页历史「刷新」继续作为运维手动近窗重训入口。Hub 总览 GET 与总览「刷新」仍只读。
- 展示 Redis 为空时，快照 GET MUST 仍只返回当前空/缺省展示，MUST NOT 因这次读取补做首训或写回。首训与补写回仍走 ensure、切轨补写、CUD 或 Hub 历史刷新。
- 不新增 App HTTP 路径，不改 usage 计入规则。路径与响应字段保持现状。
- 运维手册里「快照 GET 先回旧展示再异步写回」的说明 MUST 改成只读。

## Capabilities

### New Capabilities

（无。快照只读归入既有预测域。）

### Modified Capabilities

- `prediction`：Pro 快照 GET 改为只读当前展示；该次读取不得写回或重训；满 1 小时改写不再由打开 App 或拉快照触发。

## Impact

- `internal/controller/voice/device_predict_rail_controller.go`：`SnapshotGet` 去掉 `StartPredictProWriteback(..., mutation=rebuild)`。
- 既有 CUD / ensure / switch / forecast-off / Hub 历史刷新 / 24 小时 `retrain-done` 写回入口保持。
- `docs/runbooks/release-deploy-and-run.md`：快照 GET 改为只读说明。
- 不改 Python deliver 的 `rebuild` 语义；只是 App 快照 GET 不再发出该 mutation。
- 兄弟仓 `flutter_ai_talk` 可继续调用既有 GET 与历史 `rebuild`；本变更不要求 Flutter 改调用约定。Flutter 规格若写过「拉快照会重训」，另开客户端变更对齐，不阻塞本仓服务端只读。
- 需重部署：voice-service。gateway-app、history-service、python-prediction 不必因本变更重部署。
- 依赖未归档的 `hub-history-refresh-retrain` 已落地的 Hub 历史刷新重训；本变更以该实现为「唯一手动重训入口」，不把归档绑进本次。
