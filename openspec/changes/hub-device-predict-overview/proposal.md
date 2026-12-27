# Proposal

## Why

设备数据运维页能看基础轨 Redis 上报和近 7 日准确率，却看不到这台宝宝绑了哪些账号、每人当前在用基础还是 Pro、是否开通 Pro。Pro 的下次预测、Python 预警和宝宝模型是否训完也不在页上，运维只能猜 App 实际在读哪一套结果。双轨已经上线，Hub 需要按宝宝把账号态和两轨结果一次看清。

## What Changes

- 在 `/device/admin/history/{deviceNo}` 增加只读「预测账号与双轨结果」区：列出该宝宝对应 wx，每行展示当前在用版本（有效轨）以及是否开通 Pro。
- 预测结果按宝宝展示，不按人拆：基础版下次预测、Pro 版下次预测、Python 预警。Pro 结果区展示这台宝宝机器学习是否完成。
- voice Admin 提供聚合只读接口；页面只带 Admin JWT。在用版本的计算 MUST 只读，MUST NOT 因运维刷新而改写用户选用、补发或刷锁屏。
- Pro 待办与预警读现有 Pro Redis 快照；空 Pro 结果 MUST NOT 用基础轨回填。机器学习完成态经 `python-prediction` 只读查询，MUST NOT 用 train/infer 探活。
- 保留既有「预测上报」「预测准确率」卡片。本变更不改 App 选用、推送、锁屏或开通规则。
- 跨仓：`python_ai_talk` 为 `python-prediction` 增加只读模型状态接口（不训练、不推理、不写模型）。

## Capabilities

### New Capabilities

（无。Hub 只读展示与 Admin 聚合归入既有域。）

### Modified Capabilities

- `admin-hub`：设备数据运维页展示绑定账号的在用版本与 Pro 开通，以及宝宝级基础/Pro 预测、预警和 Pro 区机器学习完成态；宽屏左右分栏。
- `prediction`：voice Admin 只读聚合两轨待办、Pro 预警、只读有效轨与 Pro 开通；代理 prediction 只读训练态；读路径不改 Redis 选用。
- `identity-device`：device 内部按 `deviceNo` 精确列出对应 wx（含账号展示字段），覆盖成员关系，供 Hub 聚合，禁止模糊搜索凑合。

## Impact

- `resource/public/history.html`：新卡片与刷新。
- voice Admin 聚合、prediction 只读客户端、device 内部按宝宝列 wx。
- gateway-app 已反代 `/voice/admin/api/*`；新 Admin GET 走同一前缀。
- 兄弟仓 `python_ai_talk`：`python-prediction` 只读 status。发版宜先 prediction，再 Go/Hub。
- 需重部署：device-service、voice-service、gateway-app（静态页）；python-prediction 由兄弟仓发布。
