# Design

## Context

见 `proposal.md`。当前落地链仍是：history CUD 作废双轨 imminent 与 Pro ETA、保留展示快照，再同步调 voice `RecomputePredictPro`；voice 检查有效 Pro 绑定后向 `python-prediction` 拉 infer，由 `WritePredictProFromInfer` 合并预约、剥合并根 expect、写 Pro 键、投 `rail=pro` 延时 MQ、Refresh 锁屏并 PUBLISH `app:predict:pro:notify`。开通走 cash → voice Ensure；切 Pro 且空结果走 `PutPredictRail` 异步 Ensure。Gateway 已托管 App/Hub SSE。`python-prediction` 目前只有 `HISTORY_SERVICE_URL`、内部密钥与模型目录，禁止直写 Go Redis。

主规格尚未完整合并 `predict-pro-ml-rail` / `notify-predict-pro-sse` 的全部 delta。本设计按已落地双轨 + SSE 代码叠加。

## Goals / Non-Goals

**Goals:**
- Python 成为 Pro 数字与展示态的唯一权威写入方。
- Go 只做绑定门、权限网关、Redis HTTP 读、SSE 转发、延时叫醒消费与切轨补发。
- CUD 仍立刻作废 Pro 推送键，通知 Python 覆盖；展示继续用上一份。
- 预约合并、Pro 延时投递、成功后 LA Refresh 与数字一起交给 Python。
- Python→Go 展示通知只用 Redis PUBLISH，不开 Python SSE。
- 删除 Go 拉取 infer 后回写及 ensure/recompute 业务路径。

**Non-Goals:**
- 不让 App 或 Hub 直连 `python-prediction`。
- 不新增 Go 微服务，不新增业务 ticker。
- 不改 Flutter GET+SSE 外形。
- 不把基础轨数字回填到 Pro。
- 不让 Python 做临近扇出、去重或 1/min 闸。

## Decisions

1. **Python 直写既有 Pro 键**  
   锁定键名（与 cachekit builder 一致，全小写）：`voice:predict:propending:{deviceNo}`、`voice:predict:proactiveeta:{deviceNo}`、`voice:predict:proalerts:{deviceNo}`、`voice:predict:prodisplay:{deviceNo}`。展示 JSON 字段与现网同构：`events`/`alerts`/`activeEtas`/`displayStatus`/`message`，可选进度。频道仍为 `app:predict:pro:notify`。备选「Python 把结果 POST 回 Go 再由 Go 写」否决：那仍是 Go 权威。备选「Python 自己对 App 开 SSE」否决：权限与网关已在 Go。

2. **CUD：history 作废 + 绑定门 + 异步通知 Python**  
   history 提交成功后：先 Del 基础 pending、Pro pending、Pro ETA；不删 `prodisplay`；不 Refresh。绑定门留在 Go：history 经既有「该宝宝是否有有效 Pro 绑定」只读判断，无绑定则不通知 Python。有绑定则 fire-and-forget POST Python 内部学习送达接口，载荷含 `deviceNo`、`mutation`（create|update|delete）、`createdNonAppointment`。通知超时与 history 请求解耦，失败只打日志。备选「Python 自己问 cash」否决：绑定权威已在 Go。备选「history 先标 updating」否决：展示态与数字同属 Python 权威。

3. **Python 处理顺序**  
   收到通知后：读展示快照 → 标 `updating`（无模型则 `training`）并 PUBLISH → 按既有新增增量 / 改删重建规则学习 → 推理 → 拉 device 事件与预约 `nextAt` 合并、剥合并根 expect → 整表写推送键与展示快照（`ready`）→ 投 Pro 延时 MQ → POST `/history/internal/api/live-activity/refresh` → PUBLISH。失败：不写回推送键（保持空），展示保留上一份并 `failed`，再 PUBLISH。历史不足：推送键保持空，展示 `incomplete`。

4. **Python 新依赖与内部契约**  
   `python-prediction` 增加：`REDIS_URL`（或等价）、Rabbit 延时发布配置、`DEVICE_SERVICE_URL`、`VOICE_SERVICE_URL`、`HISTORY_SERVICE_URL`、共享 `DEVICE_GATEWAY_INTERNAL_SECRET`。事件字典与预约约定走 device internal；Refresh 走 history internal。密钥与现网 train/infer 相同。Python 写 Redis/MQ 不经 Go cachekit，但键名/频道名/routing key 必须与 Go 一致。routing key 沿用既有 `voice.predict.imminent.fire`，payload 带 `rail=pro`。leadSeconds / 延时上限与 Go 同源配置名。

5. **开通与切轨只通知 Python**  
   cash 开通成功：异步通知 Python `ensure`，不改选用，不向未选用账号推训练态。`PUT /device/api/predict/rail` 写成 `pro` 后立即返回；若展示与推送皆空，通知 Python 并带上该 `wxId`。Go MUST NOT 再同步/异步 Ensure+Infer。Python 写回后若带 `wxId`，MUST POST voice 内部 `after-write`：只做该 wx 的进窗补发，不再写 Pro 键。CUD 通知不带 `wxId`，不补发，靠延时 MQ。

6. **删除 Go 回写面**  
   删除或掏空：`WritePredictProFromInfer`、`RecomputePredictPro`、`EnsurePredictProModel`、`HandlePredictProRetrainDone` 的 infer 回写、history `voiceclient.RecomputePredictPro`、cash `EnsurePredictProModel`。内部 `/recompute` `/ensure` `/retrain-done` 若保留，只能改成通知 Python 的薄封装，MUST NOT 再写 Pro 键。只读 status、snapshot、overview、sse-auth、expiry-rollback、MQ 消费保留。

7. **展示文案**  
   中文 `message` 由写入方 Python 按现网 Go 文案生成，避免 Go 再改展示键。Go 读路径原样返回。

8. **Go 读与 SSE 不变**  
   App 快照、Hub 总览、选用 Pro 的 LA 投影继续读展示快照；推送对账与内部 imminent GET 读 Pro 推送键。Gateway 继续订阅 Redis 频道扇出。usage：App Pro SSE 仍不统计。

9. **兄弟仓**  
   `python_ai_talk` 同名变更改写「MUST NOT 直写 Go Redis」，并补 protocol-contracts。Flutter 不改协议。

## Risks / Trade-offs

- [Python 成为第二 Redis/MQ 客户端] → 键名、频道、routing key、payload 与 Go 对照表写进契约；联调以 Redis 实键为准。  
- [CUD 后 Python 通知丢失] → 推送键保持空以免误推；展示保留上一份；下次 CUD 或切轨空结果再通知。不靠 ticker 补偿。  
- [展示与推送短暂不一致] → 产品已接受：页面显示旧数字并标更新中，到点以空推送键不发旧时刻。  
- [切轨 PUT 已返回但 Python 很慢] → SSE 先推 training/updating；补发等 after-write。  
- [主规格尚未合并旧 delta] → 实现按已落地代码；归档按 proposal 顺序。  
- [兄弟仓 python 规格仍禁止写 Redis] → 必须同名变更一起落地，否则 Go 删回写后 Pro 键无人写。

## Migration Plan

1. 先发 `python-prediction`：能写 Redis、投 MQ、Refresh、PUBLISH；旧 Go 回写仍在，双写窗口要短，且以 Python 后写为准。  
2. 再发 history/cash/voice：CUD/开通/切轨改通知 Python，删除 Go 回写。  
3. gateway/Hub/Flutter SSE 与 GET 保持。  
回滚：恢复 Go Recompute/Write 路径，Python 停写 Redis；CUD 回到 Go infer。

## Open Questions

无。绑定门在 Go、updating 由 Python 写、通知走内部 HTTP、展示走 Redis PUBLISH、切轨补发走 voice after-write，均已按锁定决策落档。
