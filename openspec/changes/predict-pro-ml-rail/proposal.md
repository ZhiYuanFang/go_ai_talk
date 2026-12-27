# Proposal

## Why

`predict_capability_pro` 目前只完成支付/邀请/7 日试用壳，规格仍要求开通后不改变推送与业务。产品要上线 Pro：基础版与 Pro 版在预测、页面展示、临近提醒和 Live Activity 上业务解耦，只共享喂养历史等事实；用户显式选用后，该档能力必须立刻对齐自己的轨。

## What Changes

- 保留基础轨：Flutter 继续 PUT 基础 imminent / active-eta。从未选用、请求未改选用、或 Pro 到期的 wx 读基础轨。开通 Pro 后默认仍为基础，须显式切换才进入 Pro。
- 新增 Pro 轨独立 Redis 与独立调度。Pro imminent 与 active-eta 由 **Go 权威写入**，数据来自 `python-prediction` 推理。预约约定时刻并入两轨待办，间隔模型不改写预约 `nextAt`。
- App 用独立选用接口声明 `basic` 或 `pro`。Go 校验后记下该 wx 选用。推送、Live Activity、内部 GET 读这份记录。有 Pro 权益也不自动切到 Pro。
- 对该 wx：临近推送、统一 Live Activity 预测段与进行中 `expectEndAt`、内部语音 GET 均按**当前选用轨**取数。Refresh 按绑定 wx 分别投影。
- 去重与 1 分钟闸按 `(wxId, rail)` 分开。同一 wx 刚收过基础提醒，切到 Pro 后仍允许再发一轮 Pro 提醒。进行中闸与 30 分钟历史闸仍按宝宝事实，两轨共用。
- 显式切换且服务端接受后，该 wx 的锁屏与临近提醒 MUST 立刻改读新轨；若新轨项已进入提前窗，MUST 当场补发这一轮提醒。
- 历史 CUD：立刻作废基础与 Pro imminent，不刷 LA。有有效 Pro 绑定时通知 prediction 用该宝宝最近 30 条非预约历史推理，成功后重写 Pro 待办并 Refresh。训练与推理都只围绕这最近 30 条非预约。距上次成功训练又新增满 30 条非预约时，prediction 后台静默重训；重训不得阻塞日常记录、推理、提醒或锁屏。
- 开通/试用须同时满足 `predict_pro_entry` 与「最近非预约历史不少于 30 条」。到期后该 wx 强制回基础轨。
- 本变更 **不** 新增基础/Pro 两个 Go 微服务；在既有 voice / history / push 进程内按轨分模块、分键、分队列、分闸。`python-prediction` 继续只承担 Pro 计算。
- **BREAKING**：撤销「开通 Pro 不改变业务/推送行为」；推送资格仍不把 Pro 当商业门禁，但数据源、去重、限流与锁屏内容按该 wx 当前选用轨。

跨仓同名变更：`python_ai_talk` / `flutter_ai_talk` 的 `predict-pro-ml-rail`。

## Capabilities

### New Capabilities

（无。双轨存储、选用轨、选轨推送与 LA 归入既有 `prediction`。）

### Modified Capabilities

- `prediction`：Pro 从开通壳升级为可切换的并行 ML 轨；按轨隔离键、队列、去重与限流；切换后立即投影并补发进窗提醒；CUD 作废双轨待办并驱动 prediction；开通与训推均按最近 30 条非预约；每新增 30 条静默重训。
- `history-feeding`：历史 CUD 立刻作废基础与 Pro imminent；CUD 不刷 LA。Pro 推理回写后的 Refresh 由 prediction 域触发。
- `platform-deploy`：voice/history 部署 MUST 能配置并访问 `PYTHON_PREDICTION_URL`。不新增 Go 微服务进程。
- `gateway-edge`：App 读取 Pro 快照、声明预测轨选用的新路由 MUST 经 gateway-app 登记。

## Impact

- `internal/services/voice` 按轨拆分基础/Pro 待办、选用记录、延时 MQ、补发、内部 GET、snapshot；history Live Activity Refresh 按 wx 选用轨投影。
- cash 开通/试用增加 30 条校验；开通成功可触发首训。
- 兄弟仓：`python_ai_talk` 训练推理与语音选轨；`flutter_ai_talk` 显式切换、读快照、告警与到期提示。
- `predict-pro-idea` 社交墙保持独立，不作为 ML 数据源。
