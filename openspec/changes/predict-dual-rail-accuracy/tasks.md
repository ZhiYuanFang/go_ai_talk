# Tasks

## 1. Pro 预计列与写保护

- [x] 1.1 为 `history` 增加可空列 `pro_expect_start_time` / `pro_expect_end_time` / `pro_expect_amount`，并同步 DAO、entity、list 查询字段。用迁移或启动补列后的一次 list 核对新列可读、缺省为空
- [x] 1.2 普通 add/update、batch CRUD 与 expect-batch 忽略 body 中的 Pro 预计，且不覆盖已存 Pro 列。用单测分别提交误带 `proExpectStartTime` 的 add、update、expect-batch，核对库中 Pro 列不变、基础 expect 仍按原规则
- [x] 1.3 list/get 与 History WS/SSE 在 Pro 列非空时回传 `proExpectStartTime` 等字段。用写入固定 Pro 戳后的 list 与通知载荷测试核对字段出现

## 2. 前缀重放与连锁打戳

- [x] 2.1 增加 prediction 前缀推理客户端：带内部密钥、`deviceNo` 与截止 `(beforeStartTime, beforeHistoryId)`，解析桶级 unix 秒预计。用假 HTTP 测试核对请求字段，以及现网 infer 空的过点结果不会被当成打戳结论
- [x] 2.2 实现按预测桶的时间轴重放：合并根同桶、非合并按叶子、预约跳过、桶首省略、其余行用该条之前的混合非预约前缀。用固定历史夹具核对桶首无戳、第二条只看见前驱、预约行无 Pro 间隔戳
- [x] 2.3 history CUD 成功后按 `deviceNo` 异步重放；补记或改删后同桶后续行连锁重算，近 7 日仍缺戳的更早行补算。用插入中间行的测试核对后续行被重写，且新增 HTTP 在重放完成前已返回
- [x] 2.4 无有效 Pro、无当前模型或前缀推理失败时 Pro 戳留空，禁止把基础 `expectStartTime` 写入 Pro 列。用失败假客户端测试核对 Pro 列仍空
- [x] 2.5 重放不调用 train/rebuild，不改 Pro 展示键；CUD 后既有展示写回仍触发；快照 GET 仍只读。用源码或测试核对重放路径无 train/写回展示，CUD 通知与 SnapshotGet 只读保持

## 3. 合成分与 App/Admin 准确率 API

- [ ] 3.1 实现前向负责人确认新增 `GET /device/history/api/predict-accuracy` 与 `GET /device/history/api/predict-accuracy/day` 是否计入 App API usage，并把结论记在本任务；未确认前不改 `maintenance_skip`。核对确认记录已写下
- [x] 3.2 实现合成分：`S_time` 的 1800/7200 秒尺子、可选 `S_qty`、日 % 为均值四舍五入、上海归日、无样本为 null。用单测覆盖时间满分日 % = 100、无样本日为 null、有量行走 0.7/0.3
- [x] 3.3 落地 App Pro 总览与日明细，只计正 `proExpectStartTime`，响应字段对齐 Flutter 解析。用接口测试核对 `timezone`/`days`/`cards.dailyPercents` 与日明细 `score`，且仅有基础戳的行不进 Pro 样本
- [x] 3.4 Admin 准确率总览与日明细接受 `rail=basic|pro`，缺省 basic；两轨都走合成分；Pro 不回落基础列。用 Admin 测试核对缺省仍读基础列、`rail=pro` 忽略只有基础戳的行
- [x] 3.5 准确率 GET 只读已存戳，不触发重放或重训。用源码或测试核对这两条 GET 不调用前缀推理

## 4. Hub 并排与手册

- [x] 4.1 `history.html` 准确率区并排基础轨与 Pro 轨，日柱跟合成分 API，小结列出预计开始、实际开始与合成分，说明不再写 30 分钟命中率。打开页面或静态核对两轨请求分别带 `rail=basic` 与 `rail=pro`
- [x] 4.2 更新 `docs/runbooks/release-deploy-and-run.md`：Pro 戳由 CUD 后前缀重放写入，准确率 GET 只读，快照 GET 仍只读。打开对应段核对上述三点

## 5. 集成核对

- [ ] 5.1 有效 Pro 宝宝：同桶先记一条再补记更早一条，待重放完成后，补记行与原后续行有 Pro 戳或明确空戳，基础戳不被改写；随后 `rail=pro` 总览只统计已存 Pro 戳。记录需重部署进程，并确认兄弟仓前缀推理已可用

## Workflow follow-up

- 发版顺序：先 `python-prediction` 前缀推理，再 history-service；若 prediction 客户端放在 voice，同时发 voice-service；Hub 静态页随其宿主发布。gateway-app 仅在 usage 确认后改 denylist 时重部署。
- apply 收尾列出需重部署进程。
- 本仓不改 Flutter 路径；Flutter 已按锁定 GET 调用。
- 归档前合并本 change 的 history-feeding / prediction / admin-hub delta。
