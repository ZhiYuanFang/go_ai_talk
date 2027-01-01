# Tasks

## 1. 预警透传 judgedAt

- [x] 1.1 在 `prediction.Alert`、`PredictProAlert`、App 快照与 Hub 总览 DTO 增加 unix 秒 `judgedAt`，`alertsFromPython` 拷贝该字段。用单测核对：Python JSON 带 `judgedAt` 时写回结构保留同一值；缺字段时其余预警字段仍在
- [x] 1.2 App `GET /device/api/predict/pro/snapshot`、Hub `GET /voice/admin/api/predict/device-overview` 与 Pro SSE 展示帧带出 `judgedAt`。用映射或现有快照/总览组装测试核对响应 JSON 含该字段
- [x] 1.3 确认未新增 App 或 Admin HTTP 路径，`maintenance_skip` 无增删

## 2. Hub 相对日时分

- [x] 2.1 在 `history.html` 增加与 Flutter 对齐的相对自然日时分格式化：今日仅 `HH:mm`、不写「今天」、不显示秒；前天/昨天/明天/后天；更远同年 `M月d日`，跨年带年。用页面脚本或固定 `now` 的手工核对覆盖今天、明天、昨天各一条
- [x] 2.2 预测上报 `nextAt`、ETA 开始与预计结束，以及总览基础/Pro `nextAt`、Pro ETA 预计结束、「最近学习」改走该格式化，`title` 仍可保留 unix。打开运维页核对今天的下次预测只显示时分、明天的带「明天」
- [x] 2.3 展开 Pro 原因时，本来预计、其它事件开始、调整后时刻与预计结束走同一格式化；最终可读钟点不得仍是 `MM-dd HH:mm` 或带秒的本地时间。展开一条原因核对
- [x] 2.4 Pro 预警句子按 `judgedAt`（缺省则回退解析 `MM-dd HH:mm`）译成同一套相对日时分。有今日判断时刻的预警核对句子含时分且不含「今天」或秒
- [x] 2.5 历史事件表开始时间与预计开始仍走原 `formatHistoryDateTime`。打开同一页核对历史行仍可出现「今天」和秒

## 3. Flutter 原因与预警翻译

- [x] 3.1 `PredictProAlert` 解析 `judgedAt`；告警弹窗把判断时刻格式化为权威相对日时分且今日省略日词。用带昨天 `judgedAt` 的预警核对文案含「昨天 HH:mm」
- [x] 3.2 `formatPredictProReasonLines` 不再把含 `MM-dd HH:mm` 的服务端 `summary` 当最终文案；按结构化 unix（含 `usual.recentStarts` 若展示近几次开始）用 `formatRelativeCalendarDayAndTime(..., omitDayWhenToday: true)` 重拼。用明天的本来预计核对原因行含「明天 HH:mm」且不含数字月日
- [x] 3.3 卡面既有 `nextAt` 相对日展示保持。对照改前卡面时刻格式核对今天仍只显示时分
- [x] 3.4 在 `flutter_ai_talk` 为原因行与预警钟点补可跑的单测或等价断言，覆盖今日省略、明天日词、不展示 `MM-dd`

## 4. 集成核对

- [ ] 4.1 有效 Pro 宝宝：Hub 打开设备详情，预测上报、两轨下次预测、展开原因、预警句子均为相对日时分；Flutter 预测卡原因与告警同步翻译。记录需重部署：voice-service、gateway-app；Flutter 需发客户端。python-prediction 无算法变更则不必为本次发版

## Workflow follow-up

- 发版：先 voice-service（`judgedAt` 透传），再 gateway-app（Hub 静态页），再发 Flutter。
- apply 收尾列出需重部署进程。
- 归档前将本 change 的 delta 合并进主规格，然后删除 `openspec/changes/predict-relative-clock-display/`。
- 本变更未新增 App HTTP 路由，无需 usage 确认。
- 若 Flutter 或 Python 仓要同步各自 OpenSpec，在对应仓另开变更，不阻塞本仓 Hub / Go 规格。
