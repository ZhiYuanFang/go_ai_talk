# Tasks

## 1. 写回保留展示并过滤 pending

- [x] 1.1 写回对关闭根继续裁定并写入展示 `events`/`alerts`，生成 pending 后再去掉关闭根及其非合并子桶，延时只投过滤后的 pending。确认关闭营养品根后展示仍可含 AD/3D，pending 不含这些子桶
- [x] 1.2 关闭预约根仍可留在展示，但不得进入 Pro pending。确认关闭预约根后 pending 不含该预约，展示仍可含约定 `nextAt`
- [x] 1.3 进行中 `activeEtas` 不得仅因关推演删除。确认关闭某根后，该根若有进行中项，展示/ETA 仍保留

## 2. 读失败默认全开

- [x] 2.1 关闭集合 Redis GET 失败时记警告并视为空集合，继续写回，展示不得标失败，也不得再写 `forecast_off_unreadable`。用注入读取失败的手工路径确认写回仍完成
- [x] 2.2 键缺失、空串、无法解析继续视为全开。确认这三种情况写回成功且 pending 含开启根
- [x] 2.3 `PUT /device/api/predict/forecast-off` 持久化失败仍返回错误。确认写入失败时 HTTP 不报成功

## 3. Live Activity 与文档

- [x] 3.1 Pro Live Activity 临近候选改为只读 Pro pending，pending 为空不得回落展示 `events`。确认关闭根留在展示且已进窗时，临近候选不含该根
- [x] 3.2 更新 `docs/runbooks/release-deploy-and-run.md`：展示可含关闭根；pending 与 LA 过滤关闭根；关闭集合读失败默认全开。确认 runbook 不再写「写回前从展示去掉关闭根」
- [x] 3.3 同步本仓 `prediction` 主规格对应条文。若随后归档  `hub-predict-pro-fail-reason`，确认失败原因不再包含关闭集合读不到

## Workflow follow-up

- 用户要求归档时再归档本变更。
- 本变更需重部署 `voice-service` 与 `history-service`。
