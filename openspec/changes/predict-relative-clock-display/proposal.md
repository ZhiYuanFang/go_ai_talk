# Proposal

## Why

Hub 设备详情里的下次预测、原因钟点与预警句子仍是完整本地时间或 `MM-dd HH:mm`，运维不好一眼看出是昨天、明天还是今天。Flutter 卡面 `nextAt` 已走相对自然日，但 Pro 原因与预警仍直接展示服务端 `MM-dd HH:mm` 摘要。相对日词必须按观看时刻现算，不能把「明天」写死进 Redis。

## What Changes

- Hub 设备数据运维页上，预测相关时刻 MUST 改为相对自然日 + `HH:mm`：前天 / 昨天 / 明天 / 后天；今日 MUST 只显示时分，MUST NOT 写出「今天」；MUST NOT 保留秒。覆盖预测上报 `nextAt` / ETA、基础与 Pro `nextAt`、进行中 ETA、Pro 展开原因中的钟点、机器学习「最近学习」、以及 Pro 预警句子里的判断时刻。unix 秒 MAY 仍放在 `title` 便于核对。
- 历史事件表的开始时间 / 预计开始继续现有 `formatHistoryDateTime`（今天 + 秒），本变更不改。
- 接口与 Redis 中的 `nextAt`、原因结构化 unix、预警 `judgedAt` MUST 仍为 unix 秒。Hub 与 Flutter MUST 在展示时按本地自然日重排钟点，MUST NOT 把 Python 写死的 `MM-dd HH:mm` 当作最终可读文案。
- Flutter Pro 卡原因与节律告警 MUST 同样翻译：原因从结构化 unix 现拼相对日时分；预警句子里的判断时刻同样相对日。卡面既有 `nextAt` 相对日规则保持。
- Go 预警结构 MUST 透传并持久化 Python 已给出的 `judgedAt`，使 App 快照、Hub 总览与 SSE 能按 unix 重排预警钟点。缺 `judgedAt` 的旧快照 MAY 从句子里的 `MM-dd HH:mm` 回退解析。
- 不新增 App / Admin HTTP 路径，不改预测算法、写回裁定或训练。

## Capabilities

### New Capabilities

（无。相对日展示归入既有 Hub 与预测域。）

### Modified Capabilities

- `admin-hub`：设备详情预测上报时间改为相对自然日时分；Hub 预测总览的下次预测、原因钟点、最近学习与预警句子同样改；今日不写「今天」、不保留秒。
- `prediction`：预警写回与 App / Hub 读出 MUST 保留 `judgedAt`；展示端按观看时刻翻译原因与预警钟点；存储仍为 unix 秒。

## Impact

- `resource/public/history.html`：预测时刻格式化、原因展开、预警句子。静态页随 gateway-app 发布。
- `internal/clients/prediction`、`internal/services/voice`、App 快照与 Hub 总览 DTO：预警增加 `judgedAt` 透传。
- 兄弟仓 `flutter_ai_talk`：Pro 原因行与告警弹窗改走权威相对自然日 API（今日省略日词）。
- 兄弟仓 `python_ai_talk`：继续输出 unix 结构化原因与 `judgedAt`；`summary` / `message` 可仍含钟点，但不再作为 Hub / App 最终展示权威。可不改推理算法。
- 需重部署：voice-service、gateway-app；Flutter 需发客户端。若 Python 钟点格式不变，python-prediction 可不必为算法发版。
- 不新增 App HTTP 路径，无需 usage 确认。
