# Tasks

## 1. 展示快照与状态机

- [x] 1.1 在 cachekit 增加 Pro 展示快照键（events/alerts/activeEtas/displayStatus/message），确认基础轨读写不碰该键，且键构造单测通过
- [x] 1.2 实现展示态写入与中文说明（`incomplete`/`training`/`retraining`/`updating`/`ready`/`failed`）；用无模型、重算中、infer 失败三类样本确认状态可区分且失败文案不是裸机器码
- [x] 1.3 infer 成功时同时写 Pro 推送键与展示快照；单测或本地调用后两处数字一致，失败时推送键保持空且展示快照仍为上一份
- [x] 1.4 App 快照、Admin 总览、选用 Pro 的 LA 投影改读展示快照；内部 imminent GET 仍读推送键。验证：推送键已空、展示仍有上一份时，快照/总览返回上一份且不回填基础；Python 内部 GET 看到空推送

## 2. CUD、失败保留与异步切轨

- [x] 2.1 history CUD 只作废基础/Pro 推送键，不删展示快照；有 Pro 绑定时先标 `updating` 再 infer。验证：CUD 后展示键仍在，旧 Pro 延时消息因推送键空而不发
- [x] 2.2 infer 失败后快照/总览/LA 仍显示上一份并标失败；验证推送键未用上一份 `nextAt` 回填，也未用基础轨回填
- [x] 2.3 `PUT /device/api/predict/rail` 切到 Pro 且展示与推送皆空时立即返回，再一次性后台 ensure/infer；验证 PUT 耗时不等待训推，成功后写键、Refresh，并对该 wx 补发已进窗 Pro 项
- [x] 2.4 上述切轨路径补单测或脚本：空 Redis 切 Pro 返回成功；未选用或无权益仍拒绝；切回基础不触发 Pro 补 infer

## 3. 重训完成后再 infer

- [x] 3.1 新增 voice 内部 `POST /voice/internal/api/predict/pro/retrain-done`，校验与 train/infer 相同内部密钥；无密钥拒绝且不改 Redis
- [x] 3.2 成功回调后立刻 infer 并改写推送键与展示快照；失败回调标 `failed` 并保留展示。用模拟回调确认不再出现「重训完成却不改数字」
- [x] 3.3 兄弟仓 `python_ai_talk`：后台重训成功或失败都回调 Go；确认 Go 仓未新增 ticker 轮询重训。本仓客户端忽略未知字段的策略保持，但要消费 `retrainStarted` 以标记 `retraining`

## 4. Redis 通知与内部 SSE 鉴权

- [x] 4.1 voice 在展示快照或展示态变化后 PUBLISH Pro 展示频道；确认 history 既有 `device_no`/`action`/`payload` 通知契约未改
- [x] 4.2 新增 voice 内部只读接口，供 gateway 判断某 wx 是否「选用 Pro 且权益有效」；未选用返回不可订阅，且不改写选用
- [x] 4.3 为 4.1/4.2 补单测：通知载荷含展示字段；未选用判定为拒绝订阅

## 5. gateway-app SSE

- [x] 5.1 注册 App `GET /device/app/sse/predict-pro`：Bearer、`deviceNo` 对齐 JWT、voice 鉴权通过后返回 `text/event-stream`，25s ping，`X-Accel-Buffering: no`。验证：选用 Pro 可建流；未选用或无 Bearer 被拒绝；路径不在 Bearer 豁免表
- [x] 5.2 注册 Hub `GET /device/admin/sse/predict-pro`：仅 Admin JWT，App 用户 JWT 拒绝；建流后能收到该 `deviceNo` 的展示帧
- [x] 5.3 gateway 订阅 Pro 展示频道并扇出；选用改回基础或权益失效后停止向该 App 连接推送
- [x] 5.4 将 App Pro SSE 写入 `maintenance_skip`（usage 结论：长连接不统计）；Hub Admin SSE 不计 App usage。用一次成功建流确认 usage 计数不增加
- [x] 5.5 确认网关未反代任何 Python prediction 公网路径

## 6. Hub 设备运维页

- [x] 6.1 `history.html` 进入后先拉总览，再用 Admin `fetch` 订阅 Hub Pro SSE；Pro 预测、预警、ETA、训练态随帧更新。打开有数据的设备页：infer 成功后无需手点刷新即可看到新数字
- [x] 6.2 更新中或失败时 Pro 区继续显示上一份并标明状态；Pro 皆空时显示暂无且不出现基础行；基础区不被 Pro 帧改写
- [x] 6.3 离开页面或切换 `deviceNo` 关闭旧流，重连后再拉总览。确认页面仍无改写 Redis / 改选用 / 触发训练按钮

## 7. 部署文档与兄弟仓联调说明

- [x] 7.1 更新 `docs/runbooks/release-deploy-and-run.md`：为 App 与 Hub Pro SSE 精确路径写路径级 `proxy_buffering off`，并保留历史 SSE 条目；确认未把全局关缓冲写成唯一合规方式
- [x] 7.2 在 runbook 或内部契约说明中写明 prediction→voice 重训回调仅同网可达，公网网关无该路径
- [x] 7.3 兄弟仓 `flutter_ai_talk`：选用 Pro 的预测页刷新先 GET 快照再连 App SSE；未选用不连、不展示训练态。本仓 tasks 以 Flutter 变更说明或联调记录为完成依据，不在本仓改 Flutter 代码

## 8. 集成核对

- [x] 8.1 端到端：切 Pro 且 Redis 空 → PUT 立即成功 → SSE 先到训练/更新中 → infer 成功后数字出现；CUD 后 SSE 先到更新中且仍显示上一份；infer 失败后仍显示上一份并标失败；重训完成后数字被再次改写
- [x] 8.2 已开通但未选用 Pro 的账号请求快照与 App SSE 均拿不到训练态
- [x] 8.3 `openspec validate notify-predict-pro-sse --strict` 通过
- [x] 8.4 apply 收尾列出需重部署进程：voice-service、history-service、gateway-app；python-prediction 由兄弟仓发布。确认未新增 Go 微服务

## Workflow follow-up

- 发版顺序：python 回调 → voice → history → gateway-app；Flutter 在 App SSE 可用后发版。
- 先归档已完成的 `predict-pro-ml-rail`、`predict-pro-bucket-ml`、`predict-voice-wxid`、`hub-device-predict-overview`，再归档本变更。
- 归档本变更时：合并 delta 进主规格后，MUST 改写主规格里仍写「重训成功后不得仅因重训完成而再次重写 Pro 待办」「快照/总览只读推送键」「CUD 后 Pro 空即无展示」的条款；若实现阶段已写妥主规格，可 `--skip-specs`。然后删除 `openspec/changes/notify-predict-pro-sse/`。
- 本阶段只完成提案，不实现、不归档。
