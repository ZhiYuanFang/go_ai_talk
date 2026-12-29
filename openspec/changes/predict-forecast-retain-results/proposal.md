# Proposal

## Why

当前 Pro 写回在读到关闭推演集合后，会把关闭根从展示快照、预警和 pending 一起删掉。用户重新打开开关时，页面要等下一次写回才能再显示数字。另外，关闭集合 Redis 读取失败会把整次写回标失败；CUD 后 pending 会因此一直空着。开关应只挡住推送，学习结果要留在展示里；读失败则默认全部开启，不卡流程。

## What Changes

- Go 写回 MUST 继续对全部模型桶（含关闭根）做 1 小时裁定，并把结果写入展示快照与 SSE。展示 `events`/`alerts` MUST 可含关闭根。进行中 `activeEtas` MUST NOT 仅因关推演而删除。
- Go MUST 只在推送相关出口按关闭集合过滤：Pro pending、延时叫醒、fire 匹配、切轨补发、Live Activity 临近候选。当前 Pro Live Activity 优先读展示 `events`，MUST 改为只使用已过滤的 pending，避免关闭根上锁屏。非合并根 MUST 去掉全部子桶。关闭预约根 MUST NOT 进入 pending。
- 关/开推演仍持久化集合并异步 `mutation=none` 写回，以便立刻按新开关重写 pending。展示结果继续保留关闭根。
- 关闭集合键缺失、空串、无法解析或 Redis 读取失败时，MUST 视为全部根推演开启并继续写回。读取失败 MUST 记日志，MUST NOT 把展示标失败。上报 `PUT` 写入失败仍拒绝该次 HTTP。
- Hub 失败定位不再把关闭集合读不到列为写回失败原因。未归档变更 `hub-predict-pro-fail-reason` 若随后归档，MUST NOT 把该码重新写成写回失败。
- 兄弟仓规格同步：Python 出口含关闭根；Flutter 本机置灰，重新打开后用已有快照立刻显示。

## Capabilities

### New Capabilities

（无。）

### Modified Capabilities

- `prediction`：展示保留关闭根学习结果；推送与 Live Activity 按关闭集合过滤；关闭集合读失败默认全开且不中断写回。

## Impact

- `internal/services/voice/predict_pro_writeback.go`：裁定与展示不再丢掉关闭根；pending 与延时仍过滤；读失败不再 `forecast_off_unreadable` 失败返回。
- `internal/services/voice/predict_forecast_off.go`：读取失败对写回降级为全开。
- `internal/services/history/live_activity_refresh.go`：Pro 临近候选改读过滤后的 pending。
- Hub 总览若读展示快照，将看到关闭根的学习结果，这是预期。
- 发布：先本仓 voice/history，再 Flutter；Python 出口本就含关闭根。
