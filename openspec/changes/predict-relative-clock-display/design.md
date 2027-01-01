# Design

## Context

见 `proposal.md`。Hub `history.html` 的 `formatPredictUnix` 目前把预测 unix 转成 `toLocaleString()`。历史表另有 `formatHistoryDateTime`，会写出「今天」并带秒，本变更不动历史表。Pro 原因展开已用结构化 unix 拼「本来预计 / 其它事件 / 调整后」，但又把 Python `summary` 原样附在下面。预警表直接展示 `message`。

Flutter 权威日词在 `relative_calendar_day.dart`，卡面 `nextAt` 已 `omitDayWhenToday`。`formatPredictProReasonLines` 只要 `summary` 非空就整句展示，因此 App 仍看到 Python 的 `MM-dd HH:mm`。告警弹窗同样直接展示 `message`。`PredictProAlert` 目前不解析 `judgedAt`。

Python `reason.py` / `alerts.py` 用上海时区写出 `MM-dd HH:mm`，同时在原因对象和预警里保留 unix。Go `prediction.Alert` 与 `PredictProAlert` 丢掉了 `judgedAt`，`alertsFromPython` 也不拷贝该字段。

## Goals / Non-Goals

**Goals:**
- Hub 与 Flutter 按观看时刻的本地自然日现算相对日时分。
- 今日省略「今天」，钟点为 `HH:mm`，不带秒。
- 原因与预警的最终可读钟点不再依赖 Redis 里的 `MM-dd HH:mm`。
- 预警读路径能拿到 `judgedAt`。

**Non-Goals:**
- 不改历史事件表格式。
- 不改预测算法、写回 1 小时裁定、训练或推送。
- 不把相对日词写入 Redis。
- 不要求 Python 在推理时生成「明天」这类会过期的日词。
- 不改准确率柱的日槽标签（今天 / 昨天 / 前天）。

## Decisions

1. **展示层现算，存储保持 unix**  
   相对日随「今天」滚动，写进 `summary` / `message` 会在午夜后过期。接口继续给 unix，Hub 用浏览器本地日，Flutter 用设备本地日。备选「Python 推理时写成明天 16:24」否决：快照会谎报日词。备选「Go 读接口时改写文案」否决：服务端不知道观看者时区，且 Hub / App 已有本地格式化。

2. **Hub 与 Flutter 共用同一套日词与今日省略**  
   词表对齐 Flutter 权威 API：−2…+2 为前天 / 昨天 / 今天 / 明天 / 后天；今日调用方省略日词后只留 `HH:mm`；更远同年 `M月d日`，跨年带年。Hub 在 `history.html` 实现同规则，不复用带「今天」和秒的 `formatHistoryDateTime`。备选继续 `toLocaleString()` 否决：对不上这次可读性目标。

3. **原因按结构化 unix 重排，不展示未翻译的 summary 钟点**  
   Hub 展开行已有结构化字段，钟点改走新格式化即可；附带的 `summary` 要么不展示，要么按原因里已知 unix 把 `MM-dd HH:mm` 换成相对日时分。Flutter 不再优先原样返回 `summary`，改为用结构化字段重拼原因行；习惯句若需要「近几次开始」，须解析 `usual.recentStarts`。备选只做 summary 正则替换否决：跨年无年份，且上海 `MM-dd` 与本地日可能差一天。

4. **预警透传 `judgedAt`，展示时重排句子钟点**  
   Go 客户端结构、写回、Redis、App 快照、Hub 总览 DTO 与 SSE 补上 `judgedAt`。Hub / Flutter 用它格式化后替换句子中的判断时刻。旧快照没有该字段时，从 `message` 解析 `MM-dd HH:mm` 并按本地年回退。备选只改 Python `message` 格式否决：Go 已丢字段，旧句仍会留在 Redis，且相对日仍会过期。

5. **Python 本轮可不改钟点生成**  
   `summary` / `message` 可继续带上海 `MM-dd HH:mm` 作为旧客户端兜底。新 Hub / App 不得把它当最终文案。若后续要让未升级客户端也好读，另开变更，且仍不得把相对日写入 Redis 当权威。

## Risks / Trade-offs

- [午夜后页面未刷新] → 日词按打开或刷新时的 `now` 计算；运维或用户刷新后即对齐。SSE 新帧到来时用当时 `now` 重绘。
- [旧预警无 judgedAt] → 回退解析 `MM-dd HH:mm`；跨年边界可能偏一年，新写回后消失。
- [运维电脑与手机时区不同] → 各端用自己的本地自然日；这与历史表、App 卡面一致。
- [Flutter 旧包仍显示 summary] → 需发客户端；Hub 静态页可先随 gateway-app 更新。
- [原因重拼漏字段] → 实现时核对 baseline / influences / conclusion / usual.recentStarts / expectEndAt，避免只改钟点函数却仍走 summary。

## Migration Plan

1. 先发 voice-service：预警结构透传 `judgedAt`。旧 Redis 无该字段仍可读。
2. 再发 gateway-app：Hub `history.html` 相对日时分。
3. 发 Flutter：原因行与告警弹窗改走权威日词。
4. python-prediction 无算法变更，可不发版。
回滚：恢复 Hub / Flutter 旧格式化，并停止透传 `judgedAt` 不影响写回裁定；已写入的 `judgedAt` 可留在 JSON 中被旧结构忽略。

## Open Questions

无。今日不写「今天」、不保留秒、预警一起改，已写入规格。历史表保持原格式。
