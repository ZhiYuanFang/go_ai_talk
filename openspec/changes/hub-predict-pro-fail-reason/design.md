# Design

## Context

见 `proposal.md`。当前写回在 `runPredictProWriteback`：先标训练中/更新中，再 `DeliverJSON`。deliver 失败、写 pending 失败、写展示快照失败，都调用 `markPredictProDisplay(..., failed, "")`。关闭推演集合读失败 MUST 按全部开启继续写回，MUST NOT 把展示标失败。`predictProDisplayMessage` 对失败固定返回「这次预测更新失败，暂时仍显示上一份结果」。

`prediction` 客户端 `postJSON` 把非 200 收成 `prediction HTTP %d`，body 只进日志。Python `POST /v1/internal/deliver` 对异常返回 400/502，FastAPI 正文形如 `{"detail":"送达失败: ..."}`。Hub 总览读展示快照的 `DisplayStatus`/`Message`；`history.html` 拼成「展示态：失败 · 通用句」。App 快照与 App/Hub SSE 共用同一份 PUBLISH 载荷，gateway 原样扇出。

主规格尚未合并若干已完成双轨变更的 delta。实现按已落地代码叠加。

## Goals / Non-Goals

**Goals:**
- 失败当下把可区分的粗粒度原因和截断 detail 写入展示快照。
- Hub 总览与 Hub SSE 能定位是配置、连通、Python HTTP、解析还是 Redis 写入失败。关闭推演集合读不到不再作为写回失败原因。
- App 快照与 App SSE 仍只看到既有通用 `message`。

**Non-Goals:**
- 不改 `incomplete` 文案映射，不改 ML status 的「当前无失败」。
- 不改 Python 错误结构，不把堆栈原文当 Hub 主文案。
- 不给 App 增加失败定位字段。
- 不把 Hub 改成直连 prediction 或只查日志。

## Decisions

1. **字段挂在展示快照，不另开 Redis 键**  
   `PredictProDisplay` 增加 `displayFailReason`、`displayFailMessage`、`displayFailDetail`。失败时与 `displayStatus=failed` 一起写入；训练中/更新中/就绪/未完成写入时清空。总览直接读快照。备选「Hub 专用键」否决：多一次读写，且失败与展示态容易不同步。

2. **App 读路径剥离，而不是换用户文案**  
   App 快照组装时不输出这三字段。PUBLISH 载荷可以带上它们，供 Hub SSE 使用；gateway 向 `WxID>0` 的 App 连接下发前删除这三键。备选「改共用 `message`」否决：用户已锁定 Hub 专用字段。备选「App 自己忽略未知字段」否决：规格要求 App 通道不得带出定位信息。

3. **客户端错误带上分类与 detail**  
   `DeliverJSON` 失败时返回可区分错误：未配置（缺 URL 或内部密钥）、调用失败（超时/连不上）、HTTP 非成功（状态码 + 正文）、JSON 解析失败。HTTP 正文优先取 JSON 对象的字符串 `detail`；`detail` 为数组时压成短文本；都没有则用截断后的原始 body。写回按错误类型填原因码。Redis 写入失败由写回自己归类，detail 用该步错误文本。关闭推演集合读取失败 MUST 记警告并按全开继续，MUST NOT 写入失败原因。

4. **原因码与中文对照锁定**  

   | reason | 中文 |
   |---|---|
   | `prediction_unconfigured` | 预测服务未配置 |
   | `prediction_unreachable` | 预测服务调用失败 |
   | `prediction_http` | 预测服务返回错误 |
   | `prediction_parse` | 预测服务响应无法解析 |
   | `redis_pending_write` | Pro 推送待办写入失败 |
   | `redis_display_write` | 展示快照写入失败 |

   Hub 主文案用中文。`displayFailReason` 给总览和排障对照，页面 MAY 附带显示。detail 截断到 500 个字符，换行收成空格，MUST NOT 写入内部密钥。

5. **Hub 页展示**  
   失败时在现有「展示态」行下增加「失败原因」与「详情」。通用 `displayMessage` 可保留。SSE 帧用同样字段名 `displayFail*`，与总览对齐；同时兼容总览现用的 `displayMessage`。非失败帧清空这两行。

6. **发版顺序**  
   先 gateway-app：App SSE 剥离新字段，Hub 页能读新字段。再 voice：开始写入并发布。若先发 voice、后发未改的 gateway，App SSE 会短暂看到 Hub 字段。

## Risks / Trade-offs

- [Python detail 含路径或内部信息] → 仅 Hub Admin 可见；截断；不进 App。  
- [旧失败快照没有新字段] → 页面回退显示既有通用句，直到下一次失败写回。  
- [展示快照写入失败] → 仍尝试 PUBLISH 带定位字段的失败帧；刷新总览可能读到旧就绪。与现网「写失败后刷新可能回旧态」相同，detail 至少能在当时 SSE 上看到。  
- [先发 voice 再发 gateway] → 见发版顺序，App 会短暂收到多余字段。

## Migration Plan

1. 先发 gateway-app：SSE 按连接类型分流；更新 `history.html`。  
2. 再发 voice-service：客户端保留 HTTP detail，写回写入 Hub 字段，总览透传。  
回滚：先回 voice（不再写新字段），再回 gateway 与静态页。Redis 里残留字段会被旧代码忽略。

## Open Questions

无。Hub 专用字段、粗粒度加 Python detail、App 不下发，均已锁定。
