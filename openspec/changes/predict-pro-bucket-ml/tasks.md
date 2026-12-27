# Tasks

## 1. 解析推理并写入 Pro 轨

- [x] 1.1 扩展 `internal/clients/prediction/client.go` 的推理事件，解析 `parentEventName`、expect* 与响应 `activeEtas`；用一次含 duration expect 的推理响应核对字段未被丢弃
- [x] 1.2 改 `WritePredictProFromInfer`：非合并有把握时把 expect 写入 Pro imminent，并把 `activeEtas` 整表写入 Pro active-eta，MUST NOT 再写空表占位。核对基础 imminent/active-eta 键未被改写
- [x] 1.3 Pro 延时消息复制已写入的 expect；推理失败时 Pro pending 与 Pro active-eta 保持空，MUST NOT 用基础轨回填

## 2. 快照、内部读与选轨投影

- [x] 2.1 `GET /device/api/predict/pro/snapshot` 返回桶级事件（含非合并子项与 expect）以及 `activeEtas`；合并根项不得带 expect
- [x] 2.2 内部 imminent GET 在选用 Pro 时返回 Pro 项上的 expect；内部 active-eta GET 返回 Pro `expectEndAt`。选用 Pro 且 Pro 键为空时仍不得回填基础列表
- [x] 2.3 临近推送后缀与锁屏进行中 `expectEndAt` 继续按 wx 选用读 Pro 键；有 expect/ETA 后手工核对 Pro 账号读到的是 Pro 数字而非基础亲和

## 3. 训推窗口与开通门槛

- [x] 3.1 首训与 CUD 重算仍调用 prediction，但按「每预测桶最近至多 30 条」契约；开通仍须宝宝非预约合计不少于 30 条，且开通成功不自动选用 Pro
- [x] 3.2 CUD 后立即用该次推理结果重写 Pro 待办与 Pro active-eta；满 30 条新增的后台重训不得阻塞该次写入

## Workflow follow-up

- 依赖 python-prediction 先返回按桶 expect 与 `activeEtas`；发版顺序 prediction → Go → Flutter。
- 先归档 `predict-pro-ml-rail`，再归档本变更；归档时改写主规格里仍写「跨事件最近 30 条」的训推/CUD/快照标题，或在主规格已写妥后 `--skip-specs`。
