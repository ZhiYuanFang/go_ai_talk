# Tasks

## 1. admin list 刷新后异步通知 rebuild 写回

- [x] 1.1 在 `HistoryAdminCtrl.List` 于 `rebuild` 为真且切页成功后，异步检查该宝宝有效 Pro 绑定；有绑定则先 `WarmupPredictMlHistoryWindow` 再 `NotifyPredictProWriteback` 且 `mutation=rebuild`。用单测或可替换的通知桩核对：有绑定会发出 rebuild 通知，无绑定不通知
- [x] 1.2 列表 HTTP 在切页成功后立即返回，MUST NOT 等待 warmup 或 writeback。用延迟通知桩核对：list 响应在通知完成前已返回
- [x] 1.3 warmup 或 writeback 通知失败只记 warning，列表仍返回成功分页。用模拟通知错误核对响应不是错误
- [x] 1.4 admin list 未带真值 `rebuild`、以及 `GET /device/history/api/v2/list?rebuild=1` 均不触发该通知。用对应请求核对通知桩未被调用
- [x] 1.5 确认未新增 App 或 Admin HTTP 路径，`maintenance_skip` 无增删

## 2. 写回与总览边界

- [x] 2.1 确认既有 voice 写回已识别 `mutation=rebuild`：先预热 ML 窗，再向 Python 取数并按 rebuild 规则写回。用现有写回单测或一次内部 writeback 调用核对 mutation 被传到 deliver
- [x] 2.2 确认 `GET /voice/admin/api/predict/device-overview` 与总览刷新仍只读，不因本变更加训推。用总览请求核对未调用 train/infer/writeback
- [x] 2.3 写回开始且已有模型时展示态标为重训中并保留上一份数字；失败保留上一份并标失败。用既有展示态路径或单测核对

## 3. Hub 页面

- [x] 3.1 历史「刷新」仍带真值 `rebuild` 并保持当前 `eventIds`；表格在 list 返回后即可更新。抓包或页面操作核对请求仍只有这一次列表调用
- [x] 3.2 翻页、改筛选、添加/编辑/删除后的自动重载仍不带真值 `rebuild`。抓包核对
- [x] 3.3 使用统计两页历史 Tab 仍不传 `rebuild`。抓包核对
- [x] 3.4 总览「刷新」仍只打只读 overview。抓包核对
- [x] 3.5 若补充历史卡说明「刷新会重训有效 Pro 模型」，总览卡仍写明本卡不训练。打开页面核对文案

## 4. 集成核对

- [ ] 4.1 有效 Pro 宝宝：人为让 ML 窗或模型落后于 MySQL 后点 Hub 历史刷新，历史表先出库内数据，随后 SSE 或总览能看到重训中再到写回结果。记录需重部署：history-service；若改了 Hub 文案再加 gateway-app

## Workflow follow-up

- 发版：先 history-service；Hub 文案有改再发 gateway-app。voice-service 与 python-prediction 沿用既有 rebuild 写回，无新路由。
- apply 收尾列出需重部署进程。
- 归档前将本 change 的 delta 合并进主规格，然后删除 `openspec/changes/hub-history-refresh-retrain/`。
- 本变更未新增 App HTTP 路由，无需 usage 确认。
- `history-refresh-rebuild-redis` 仍待 5.1 与归档，与本变更分开处理。
