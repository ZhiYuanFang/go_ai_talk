# Tasks

## 1. prediction 只读状态

- [x] 1.1 在兄弟仓 `python_ai_talk` 为 `python-prediction` 增加内部只读 status（内部密钥、按 deviceNo 返回是否已有可用在线模型及原因）；用无模型宝宝调用后确认未创建/改写模型文件，无密钥请求被拒绝
- [x] 1.2 在 Go `internal/clients/prediction` 增加 Status 只读调用（禁止走 Train/Infer）；单测或本地对有模型/无模型/不可达三种响应可区分

## 2. device 按宝宝列对应 wx

- [x] 2.1 新增 device 内部契约，按成员关系 ∪ 焦点漏网行列出 `wxId`+`account`，带截断标记；既有焦点 `wx-ids-by-device-no` 行为保持不变。用「成员但焦点在另一宝宝」的账号验证仍出现在列表中
- [x] 2.2 voice 侧经 `clients/device` 调用该契约，确认 voice 进程无 device DAO 直查

## 3. voice Admin 只读总览

- [x] 3.1 实现只读有效轨计算（读选用 + cash Pro 权益），确认 Pro 失效样本在 Admin 读取后 Redis 选用键未被改写、无 Refresh/补发
- [x] 3.2 实现 `GET /voice/admin/api/predict/device-overview?deviceNo=`：返回账号在用版本与开通、两轨 pending、Pro alerts、训练态；无 Admin 口令拒绝；Pro 键空时不回填基础；cash 单行失败时该行开通态可区分且两轨仍返回；prediction 不可达时训练态为不可达且 Redis 结果仍返回
- [x] 3.3 确认 `/voice/admin/api/*` 经 gateway-app 注入口令后可访问新路径，浏览器无需持有 internal secret

## 4. Hub 设备运维页

- [x] 4.1 在 `history.html` 增加账号表与两轨预测/预警/训练态卡片，宽屏左右分栏；Admin 登录进入自动拉取，刷新可重取；空列表与截断有明示；无改写/训练按钮。打开有数据的设备页核对：已开通未选用显示开通是且在用基础；Pro 空且基础非空时 Pro 区不出现基础行；既有预测上报与准确率卡仍在

## Workflow follow-up

- 发版顺序：python-prediction status → device-service → voice-service → gateway-app 静态页。
- apply 收尾列出需重部署进程：device-service、voice-service、gateway-app；python-prediction 由兄弟仓发布。
- 归档前将本 change 的 delta 合并进主规格（或实现阶段已写妥主规格则 `--skip-specs`），然后删除 `openspec/changes/hub-device-predict-overview/`。归档顺序宜在已完成的 `predict-pro-ml-rail`、`predict-pro-bucket-ml`、`predict-voice-wxid` 之后。
