# Tasks

## 1. 快照 GET 改为只读

- [x] 1.1 从 `SnapshotGet` 去掉 `StartPredictProWriteback` 与 `mutation=rebuild`；鉴权、选用校验、过期回滚与读 Redis 展示保持。用控制器源码或测试核对：成功 GET 路径不再出现写回调用
- [x] 1.2 选用 Pro 且 Redis 有上一份展示时，GET 仍返回事件、alerts、activeEtas、展示态与中文说明，且不等待 Python。用快照组装测试或一次有展示的 GET 核对响应字段仍在
- [x] 1.3 未选用 Pro 或权益无效时仍不返回 Pro 正文。用现有拒绝路径或测试核对
- [x] 1.4 展示缺失时 GET 仍只返回当前空或缺省展示，不启动首训或写回。用空展示 GET 核对写回未被调用
- [x] 1.5 不新增 App 或 Admin HTTP 路径，usage 计入规则不变。核对路由表与 `maintenance_skip` 无增删

## 2. 既有写回入口保持

- [x] 2.1 history 非预约 CUD 后仍通知 Pro 写回；模型可用时 CUD 仍只推理。用现有内部 writeback 入口或源码核对 snapshot GET 改动未拆掉该通知
- [x] 2.2 关推演上报、ensure、切到 Pro 且展示为空的补写回、`retrain-done` 仍走既有写回。用对应入口源码核对仍调用写回
- [x] 2.3 Hub 设备详情历史「刷新」在 admin list `rebuild` 成功后仍调度近窗重训；总览 GET 与总览「刷新」仍只读。用既有 Hub 刷新挂接测试或源码核对
- [x] 2.4 App `GET /device/history/api/v2/list?rebuild=1` 仍不调度 Pro 重训。用 v2 列表源码或既有测试核对未调用 Hub 刷新重训

## 3. 手册与集成核对

- [x] 3.1 把 `docs/runbooks/release-deploy-and-run.md` 中「快照 GET 先回旧展示再异步写回」改为只读当前展示。打开该段核对不再写 GET 后异步写回
- [ ] 3.2 有效 Pro 宝宝：下拉或再拉快照后，历史 Redis 可重建，Pro 展示保持读取结果，展示态不因这次 GET 变成重训中。随后点 Hub 设备详情历史「刷新」，仍能看到重训写回。记录需重部署：voice-service

## Workflow follow-up

- 发版：voice-service。gateway-app、history-service、python-prediction 不必因本变更重部署。Flutter 不必发版。
- apply 收尾列出需重部署进程。
- 归档顺序：先处理仍待归档的 `hub-history-refresh-retrain`（若其 delta 改写了同一条「刷新 Pro 快照」要求），再合并本 change，然后删除 `openspec/changes/predict-pro-snapshot-readonly/`。
- 本变更未新增 App HTTP 路由，无需 usage 确认。
