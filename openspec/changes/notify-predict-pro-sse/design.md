# Design

## Context

见 `proposal.md`。当前 Pro 快照 `GET /device/api/predict/pro/snapshot` 直接读 `voice:predict:propending|proactiveeta|proalerts`。history CUD 立刻 `Del` Pro pending 与 Pro ETA，再同步调 voice `RecomputePredictPro`；infer 失败则 Pro 键保持空。`PUT /device/api/predict/rail` 只持久化选用并 Refresh / 补发，不训不推。infer 响应里的 `retrainStarted` 未被 voice 使用；后台重训完成后没有再 infer。历史 SSE 已在 gateway-app 以 Bearer + `deviceNo` 对齐、25s ping、路径级禁缓冲落地。设备运维页只在进入时拉一次 `/voice/admin/api/predict/device-overview`。

主规格尚未合并 `predict-pro-ml-rail`、`predict-pro-bucket-ml`、`hub-device-predict-overview` 的 delta。本设计按已落地双轨代码叠加。

## Goals / Non-Goals

**Goals:**
- 展示快照与推送权威键分离。
- App / Hub 用 Go SSE 收 Pro 数字与展示态；Python 不对外。
- 切 Pro 且结果为空时 PUT 先返回，异步补训推。
- 重训完成后回调 Go，再 infer 并改数字。
- CUD / infer 失败期间页面、Hub、锁屏继续显示上一份。

**Non-Goals:**
- 不让 App 或 Hub 直连 `python-prediction`。
- 不新增 Go 微服务，不新增业务 ticker 轮询重训。
- 不把 Pro SSE 并进 history SSE 或 history WS。
- 不在本仓改 Flutter 代码；兄弟仓按同名变更接 GET+SSE。
- 不把基础轨数字回填到 Pro 展示。

## Decisions

1. **展示快照独立 Redis 键**  
   cachekit 新增例如 `voice:predict:prodisplay:{deviceNo}`，JSON 含 events、alerts、activeEtas、displayStatus、message、进度字段。推送 / MQ / 内部 GET 仍只读 `propending` 与 `proactiveeta`。infer 成功时同时整表写推送键与展示快照。CUD 只作废推送键，不删展示快照。理由：既要防旧 `nextAt` 误推，又要页面不闪空。备选「CUD 不删 Pro pending」否决，旧延时消息会对上空前 `nextAt`。

2. **展示态**  
   `incomplete` / `training` / `retraining` / `updating` / `ready` / `failed`。中文 `message` 由 Go 根据 prediction `reason` 与只读 status 生成，不下发机器码作为唯一文案。CUD 开始 infer 前标 `updating`；ensure 首训标 `training`；`retrainStarted` 或重训进行中标 `retraining` 且保留当前数字；成功 `ready`；失败 `failed` 且保留上一份展示。

3. **快照与总览改读展示快照**  
   App 快照、Admin 总览、选用 Pro 的 LA 预测段 / `expectEndAt` 读展示快照。锁屏在 `updating`/`failed` 时继续投影上一份。推送对账仍看推送键。内部给 Python 的 imminent GET 保持推送权威，避免模型侧读到过期展示。

4. **App / Hub SSE 落在 gateway-app**  
   锁定路径：App `GET /device/app/sse/predict-pro?deviceNo=`；Hub `GET /device/admin/sse/predict-pro?deviceNo=`。对齐历史 SSE：`text/event-stream`、`X-Accel-Buffering: no`、25s ping、按 `deviceNo` Hub。voice 在展示快照或展示态变化后 PUBLISH Redis 频道（例如 `app:predict:pro:notify`），gateway 扇出。选 gateway 托管而非 voice 反代长连接，是为了复用已有 SSE Hub / 禁缓冲 / usage skip 模式。备选 voice 自己持有 SSE，gateway 只反代，否决：会把长连接和鉴权扇出拆到领域进程。

5. **App SSE 鉴权**  
   Bearer 中间件之后绑定 JWT `device_no`。gateway 再调 voice 内部只读接口，确认该 wx 当前选用为 Pro 且权益有效；否则 4xx，不建流。中途改回基础或到期：下次心跳或收到通知时 voice 判定失效，gateway 结束该连接。已开通未选用 MUST NOT 进 Hub。

6. **Hub SSE 鉴权**  
   Admin JWT。页面用 `fetch` + Admin Authorization 读流，不用原生 `EventSource`（无法带 Admin 头）。进入先拉总览作基线，再订阅。离开或换宝宝关闭旧流。

7. **切 Pro 空结果异步补 infer**  
   `PutPredictRail` 在选用写成 `pro` 后立即返回。若展示快照与 Pro 推送待办都空，启动一次性 goroutine（非 ticker）调用 ensure/infer。成功后写键、Refresh、对进窗项 `catchUpImminentForWx`，并 PUBLISH。开通 ensure 仍可同步首训，但不改选用；未选用账号仍收不到训练态。

8. **重训完成回调**  
   prediction 后台重训结束 `POST /voice/internal/api/predict/pro/retrain-done`，内部密钥与 train/infer 相同。成功则 voice 立刻 infer 并改数字；失败则标 `failed` 并保留展示。否决 Go 轮询 status：违反默认禁止背景循环。`retrainStarted=true` 时本次 CUD 仍先写当前 infer 结果，展示态可标 `retraining` 直到回调。

9. **异步与请求边界**  
   CUD→voice recompute 仍可由 history 同步调用；其内部 infer 继续在该内部请求中完成，但展示态先标 `updating` 并通知 SSE。切轨 PUT 的补 infer 必须脱离该次 HTTP 等待。一次性 goroutine 须带超时与日志，MUST NOT 扫表。

10. **usage**  
    App Pro SSE 对齐历史 SSE，记入 `maintenance_skip`，不统计。本变更将「新增 App HTTP 是否计入 usage」的结论记录为：长连接不统计。快照 GET 与 rail PUT 仍按原规则。Hub Admin SSE 不计 App usage。

11. **兄弟仓契约**  
    python：重训结束回调 Go，失败也回调。Flutter：预测页刷新 GET 快照，选用 Pro 后连 App SSE；未选用不连、不展示训练态。

## Risks / Trade-offs

- [展示与推送短暂不一致] → 产品允许：页面显示旧数字并标明更新中，到点提醒以空推送键为准不发旧时刻。  
- [gateway 需内部问 voice 才能鉴权 SSE] → 只读、短请求；失败则拒绝建流。  
- [切 Pro 后 PUT 已返回但 infer 很慢] → SSE 先推 `training`/`updating`；页面保持空或上一份。  
- [重训回调丢失] → 下次 CUD infer 仍会更新数字；不靠 ticker 补偿。运维可看展示态是否长期停在 `retraining`。  
- [LA 读展示快照后，更新中锁屏仍显示旧 nextAt] → 产品要求短暂保留；真正到点不会因展示快照误推。  
- [主规格尚未合并旧 delta] → 实现按已落地代码；归档时先合并旧变更，再改写仍写「重训后不得再 infer」「快照只读推送键」的主规格条款，或主规格写妥后 `--skip-specs`。

## Migration Plan

1. 先发 voice：展示键、状态机、快照/总览改读、内部 SSE 鉴权与重训回调、Redis 通知。旧客户端仍可只 GET 快照。  
2. 再发 history：CUD 不删展示快照。  
3. 再发 gateway-app：两条 SSE、usage skip、Hub 页订阅。  
4. 同步 python 回调与 Flutter GET+SSE。  
回滚：停用 SSE 与展示键，快照回到只读推送键；CUD 行为回到清空 Pro 键。

## Open Questions

无。路径、usage 不统计、失败保留上一份直至下次成功、Hub 也要 SSE，均已锁定。
