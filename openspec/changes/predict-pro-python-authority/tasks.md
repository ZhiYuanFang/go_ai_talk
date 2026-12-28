# Tasks

## 1. 契约与部署清单

- [x] 1.1 在本仓文档化 Pro 键名、展示 JSON、频道 `app:predict:pro:notify`、延时 routing key 与 `rail=pro` payload，确认与 cachekit / 现网 MQ 消费字段一致
- [x] 1.2 为 `python-prediction` 增补 `REDIS_URL`（或等价）、Rabbit、 `DEVICE_SERVICE_URL`、`VOICE_SERVICE_URL` 与共享内部密钥的 Compose/`.env` 样例；确认样例无真实口令，且 runbook 写明 Python 写 Redis、Go 只读
- [x] 1.3 确认 App/Hub 仍不出现 python-prediction 公网路径；核对 SSE 禁缓冲清单仍含两条 Pro SSE 精确路径

## 2. 兄弟仓 Python 权威写入

- [x] 2.1 在 `python_ai_talk` 开同名变更，改写「MUST NOT 直写 Go Redis」，并新增学习送达内部接口（密钥与现网 train/infer 相同）。验证：无密钥拒绝且不写 Redis
- [x] 2.2 Python 收到通知后先保留上一份展示并标 `updating`/`training`，再 PUBLISH。验证：CUD 或切轨通知后，Redis 展示键数字仍为上一份且状态已变
- [x] 2.3 Python 学习/推理后合并预约、剥合并根 expect，整表写 Pro 推送键与展示快照。验证：有预约约定的根 `nextAt` 等于约定时刻；合并根无 expect；基础轨键不变
- [x] 2.4 Python 写 Pro 待办后按 leadSeconds 投递 `rail=pro` 延时消息，并 POST history 统一 Refresh，再 PUBLISH。验证：Go 消费能对账 Pro 键；选用 Pro 锁屏被 Refresh
- [x] 2.5 学习或推理失败时推送键保持空、展示保留上一份并标 `failed` 后 PUBLISH。验证：快照仍返回上一份，且不为上一份 `nextAt` 再投递
- [x] 2.6 切轨通知带 `wxId` 时，写回成功后 POST voice 内部 after-write 只做该 wx 进窗补发。验证：Python 与 after-write 均不写 Pro 键；进窗项按 Pro 轨补发
- [x] 2.7 更新 python `prediction` / `protocol-contracts` / `runtime-platform` 规格与内部契约说明，确认 infer 仍可不写键（语音问答只读），送达路径才写 Redis

## 3. Go 通知与绑定门

- [x] 3.1 新增 Go→Python 通知客户端（history/voice/cash 可复用），fire-and-forget，失败只打日志。验证：Python 不可达时 CUD/开通/切轨请求仍成功返回
- [x] 3.2 history CUD 仍作废基础 pending、Pro pending、Pro ETA，保留展示快照，不 Refresh；有有效 Pro 绑定才通知 Python，并带 `mutation` 与 `createdNonAppointment`。验证：CUD 后推送键空、展示键仍在；无绑定不调 Python
- [x] 3.3 暴露或复用 voice 只读「该宝宝是否有有效 Pro 绑定」，供 history 做绑定门。验证：全员到期后 CUD 不作 Python 训推
- [x] 3.4 cash 开通成功只通知 Python ensure，不改选用、不调 Go Ensure。验证：开通后选用仍为基础；未选用账号收不到训练态
- [x] 3.5 `PUT /device/api/predict/rail` 切到 Pro 且展示与推送皆空时立即返回并通知 Python（带 wxId）。验证：PUT 耗时不等待训推；写回后 after-write 补发进窗项
- [x] 3.6 新增 voice 内部 after-write：校验内部密钥，只 Refresh（若尚未 Refresh）并对指定 wx 做 Pro 进窗补发，MUST NOT 写 Pro 键。验证：无密钥拒绝；有密钥不改 Redis Pro 数字

## 4. 删除 Go 回写与只读保留

- [x] 4.1 删除或掏空 `WritePredictProFromInfer`、`RecomputePredictPro`、`EnsurePredictProModel` 及 history/cash 对其调用；确认业务路径不再 `predictionclient.Infer` 后写 Pro 键
- [x] 4.2 删除重训完成后再由 Go infer 回写；`retrain-done` 若保留不得写 Pro 键。验证：模拟回调不会让 Go 覆盖 Redis
- [x] 4.3 App 快照、Admin 总览、内部 imminent/ETA GET、LA 投影、SSE 鉴权继续只读 Redis。验证：推送键空、展示有上一份时快照/总览返回上一份；内部 GET 看到空推送
- [x] 4.4 延时叫醒消费、去重、1/min 闸、按轨扇出保持。验证：Python 投递的 `rail=pro` 消息仍只打到当前选用 Pro 且权益有效的 wx
- [x] 4.5 检索并去掉废弃客户端方法与内部 `/recompute` `/ensure` 的 Go 写键实现；确认 gateway 仍订阅 `app:predict:pro:notify` 且未改 history 通知 `device_no`/`action`/`payload`

## 5. 集成核对

- [x] 5.1 CUD 一条非预约：推送键先空，SSE 先到更新中（上一份数字），Python 写回后 SSE/快照/Hub/锁屏出现新数字，旧延时消息因空键不发
- [x] 5.2 Python 失败：推送键保持空，页面与锁屏保留上一份并标失败，基础轨提醒不受影响
- [x] 5.3 空 Redis 切 Pro：PUT 立即成功；写回后锁屏换轨并对进窗 Pro 项补发；未选用或无权益仍拒绝
- [x] 5.4 Flutter GET+SSE 外形无需改协议即可收到 Python 送达的数字；记录需重部署进程：voice、history、cash、gateway-app，以及兄弟仓 `python-prediction`

## Workflow follow-up

- 归档顺序：先归档已完成的 `predict-pro-ml-rail`、`predict-pro-bucket-ml`、`predict-voice-wxid`、`hub-device-predict-overview`，再归档 `notify-predict-pro-sse`，最后归档本变更。
- 归档后核对本变更 delta 已合并进主规格，且 change 目录已删除。
