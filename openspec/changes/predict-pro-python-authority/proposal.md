# Proposal

## Why

当前 Pro 预测仍由 Go 向 `python-prediction` 拉 infer，再由 Go 写 Redis、投延时 MQ、Refresh 锁屏并转发 SSE。产品已否定这条拉取链：历史 CUD 后应先让 Python 机器学习学习、预测并送达；Pro 数字的权威与推送源必须是 Python，Go 只做权限网关、Redis HTTP 读与 SSE 转发。

## What Changes

- **BREAKING**（内部权威）：Pro 待办、alerts、active-eta 与展示快照 MUST 由 `python-prediction` 在学习/推理后写入 Go Redis；Go MUST NOT 再调用 infer 后权威回写这些键，也 MUST NOT 再以 Go 为 Pro 数字推送源。
- 历史 CUD：history MUST 继续立刻作废基础与 Pro **推送键**（含 Pro ETA），MUST 保留展示快照；MUST NOT 因本次 CUD Refresh 锁屏。有有效 Pro 绑定时，作废后 MUST 通知 Python（CUD 动作与是否新增非预约），由 Python 覆盖；无绑定时 MUST NOT 仅为该次 CUD 训推。
- Python 收到通知后 MUST 先把展示态标为更新中/训练中并 PUBLISH；完成学习与推理后 MUST 合并预约约定、剥掉合并根 expect、整表写 Pro 推送键与展示快照、按 `rail=pro` 投递延时叫醒、POST 统一 Live Activity Refresh，再 PUBLISH。Python MUST NOT 对 App/Hub 开 SSE。
- Python → Go 的展示通知 MUST 为写 Redis 后 PUBLISH 既有频道 `app:predict:pro:notify`。Gateway 继续只订阅该频道并扇出 SSE。
- 开通首训、切到 Pro 且展示/推送皆空的补算：Go MUST 只持久化/校验并通知 Python，MUST 立即返回用户请求；MUST NOT 再走 Go 侧 `Ensure`/`Recompute`/`WritePredictProFromInfer`。
- 推理或学习失败：推送键保持空，展示快照保留上一份并标失败；MUST NOT 用基础轨回填。
- 延时叫醒**消费**、去重、1/min 闸、扇出与按轨读仍在 Go；Python 只负责在写 Pro 待办后投递。
- Go App/Hub 快照、总览、内部 GET 继续读 Redis。App/Hub 仍 GET + SSE，不直连 Python。
- 删除废弃的 Go 拉取与回写路径（含 Go infer 写 Pro、retrain-done 后再 infer、history/voice/cash 对 Go Ensure/Recompute 的调用）。

跨仓同名变更：`python_ai_talk`（学习/推理后写 Redis、合并预约、延时 MQ、LA Refresh、PUBLISH）。`flutter_ai_talk` 客户端 GET+SSE 契约不变。

归档顺序：先归档已完成的 `predict-pro-ml-rail`、`predict-pro-bucket-ml`、`predict-voice-wxid`、`hub-device-predict-overview`，再归档 `notify-predict-pro-sse`，最后归档本变更。主规格尚未合并上述 delta 时，实现 MUST 按已落地双轨 + SSE 行为叠加本变更。

## Capabilities

### New Capabilities

（无。Pro 权威迁移归入既有域。）

### Modified Capabilities

- `prediction`：Python 成为 Pro 数字权威；CUD/开通/切轨只通知 Python；Go 只读 Redis 与消费叫醒；预约合并、Pro 延时投递、成功后 LA Refresh 随数字交给 Python。
- `history-feeding`：CUD 仍作废 Pro 推送键并保留展示快照；作废后通知 Python，本域 MUST NOT 再要求 Go infer 回写。
- `gateway-edge`：Pro SSE 扇出 Python 经 Redis 送达的展示帧；仍禁止 App/Hub 直连 Python。
- `admin-hub`：运维页继续听 Hub SSE，数字来源改为 Python 写入的展示快照。
- `platform-deploy`：`python-prediction` MUST 能访问 Go Redis、Rabbit、device/history 内部契约；同网密钥与 Go 侧只读/消费拓扑。
- `platform-runtime`：Go 业务包仍只经 cachekit/redismsgkit 读写；文档化 Pro 键与展示频道的 Python 写入方。

## Impact

- `internal/services/voice`：删除 Go infer 写 Pro 与 ensure/recompute；切轨/开通改为通知 Python；快照/总览/内部 GET 与 MQ 消费保留。
- `internal/services/history`：CUD 作废推送键后通知 Python，不再调 voice Recompute。
- `internal/services/cash`：开通成功改为通知 Python 首训，不再调 Go Ensure。
- `gateway-app` 与 Hub `history.html`：SSE 路径与鉴权不变，展示帧来自 Python 写入后的 Redis 通知。
- 兄弟仓：`python_ai_talk` 增加 Redis/MQ 与 device/history 内部客户端；Flutter 无协议破坏。
- 需重部署：voice、history、cash、gateway-app；`python-prediction` 由兄弟仓发布。
