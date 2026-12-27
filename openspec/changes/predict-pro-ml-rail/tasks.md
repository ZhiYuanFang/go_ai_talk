# Tasks

## 1. 按轨 Redis、选用与选轨读

- [x] 1.1 用 cachekit 登记 Pro imminent / active-eta / alerts 键、按 wx 的选用记录、按 `(wxId, rail, eventId)` 的去重键与按 `(wxId, rail)` 的 1 分钟闸；基础 PUT 后核对 Pro 键未被改写
- [x] 1.2 实现已登录选用接口：选 Pro 须有效权益，成功后持久化该 wx 选用；无记录默认基础；普通请求不改已存选用
- [x] 1.3 内部 imminent/active-eta GET 接受可选 `wxId`：按该 wx 已存选用读对应轨；选用 Pro 且 Pro 键为空时不得回填基础列表
- [x] 1.4 在 voice-service 实现已登录 `GET /device/api/predict/pro/snapshot`，当前选用非 Pro 或无权益则拒绝，选用 Pro 则返回预测与 `alerts`

## 2. 权威写入、按轨调度与解耦

- [x] 2.1 增加 prediction HTTP 客户端（`PYTHON_PREDICTION_URL`），推理成功后由 Go 整表写 Pro 待办与 alerts，并合并当前有效预约约定项；推理失败保持空 Pro 键，基础键不变
- [x] 2.2 Pro 写入后按 leadSeconds 投递可与基础轨区分的延时消息；消费时只加载该消息所属轨 Redis，并只向选用该轨的 wx 发送
- [x] 2.3 去重与 1 分钟闸按轨执行：同一 wx 基础轨刚推过某事件后，切到 Pro 的补发不得被基础轨去重或基础轨 1 分钟闸挡住；同轨 5 分钟内仍不重复推同一事件
- [x] 2.4 开通/试用/邀请须 `predict_pro_entry` 合格且最近非预约历史不少于 30 条；成功后默认仍为基础选用，无模型则按最近 30 条非预约首训并写 Pro 待办；不足 30 条拒绝开通且不把基础亲和写入 Pro 键

## 3. 推送、LA、切换与 CUD

- [x] 3.1 临近推送按目标 wx 已存选用选轨对账；同机选用不同的账号可发出不同 `nextAt`；历史闸与进行中闸仍按宝宝事实同时作用于两轨
- [x] 3.2 `RefreshBabyLiveActivity` 按每个绑定 wx 的选用轨投影 pending 与 `expectEndAt`；Pro wx 不得读到基础预测段
- [x] 3.3 显式切换被接受后立即 Refresh，并对该 wx 补发新轨已进窗项；切回基础对称处理；同宝宝其他 wx 不被这次切换补发
- [x] 3.4 历史 CUD 立刻作废基础与 Pro imminent，且不 Refresh LA；若存在有效 Pro 绑定则按最近 30 条非预约 infer 后重写 Pro 待办并 Refresh；满 30 条新增时的重训由 prediction 后台静默执行，不得等待；无 Pro 绑定时不调用 prediction
- [x] 3.5 Pro 到期后该 wx 的推送、LA、内部 GET、snapshot 立即回基础轨，并 Refresh / 按基础轨补发进窗项；同宝宝其他仍选用 Pro 的 wx 不受影响

## 4. 网关与部署

- [x] 4.1 gateway-app 登记 snapshot 与选用路由、JWT 与 usage；内部 train 端口不对 App 暴露
- [x] 4.2 `.env.example` 与 test/prod 配置文档化 `PYTHON_PREDICTION_URL`；核对未新增轨级 Go 微服务
- [x] 4.3 列出需重部署进程：voice、history、cash、gateway-app；prediction 由 python 仓发布

## Workflow follow-up

- 与 `python_ai_talk`、`flutter_ai_talk` 同名 change 对齐发版顺序：prediction → Go 双轨 → Flutter。
- 评审通过后 archive：合并本仓 delta 并删除 `openspec/changes/predict-pro-ml-rail/`。
