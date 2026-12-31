# Design

## Context

见 `proposal.md`。Hub 历史「刷新」已走 `GET /device/admin/api/history/list?rebuild=1`，由 `HistoryAdminCtrl.List` 调 `ListDeviceHistoryPageFiltered(..., rebuild)` 按 MySQL 重建 list/latest 再切页。这条路径目前不碰 ML 窗、不通知 voice。

Pro 写回已存在：history CUD 在有效绑定后异步 `NotifyPredictProWriteback`；App snapshot GET 用 `mutation=rebuild` 近窗重训。voice 写回会先 `WarmupPredictMlHistoryWindow`，再 deliver。Python 在已有模型时，CUD 只推理，`rebuild` 才当次近窗重训。Hub 总览 GET 与总览刷新只读。页面已连 Hub Pro SSE。

`ListHistoryPageV2` 与 admin list 是两条入口。本变更只挂 admin list，避免 App `v2/list?rebuild=1` 跟着训推。

## Goals / Non-Goals

**Goals:**
- Hub 历史刷新在 Redis 对齐成功后，对有效 Pro 宝宝异步 `mutation=rebuild` 写回。
- 列表 HTTP 只等历史重建，不等 Python。
- 写回前 ML 窗与当前 MySQL 对齐。
- 翻页、筛选、CUD 自动重载、使用统计、App v2 rebuild、总览刷新都不因本变更训推。

**Non-Goals:**
- 不新增 Admin/App HTTP 路径，不改 usage denylist。
- 不改 Flutter，不把 App 历史手势改成重训。
- 不把总览 GET 改成训练入口。
- 不改变 CUD 的 mutation 语义（有模型时仍先推理）。
- 不在本次做独立「立即重训」按钮。

## Decisions

1. **挂在 admin list 成功返回前的旁路，不挂 v2 list**  
   `HistoryAdminCtrl.List` 在 `rebuild` 为真且切页成功后，后台检查绑定并通知写回。备选挂进 `ListDeviceHistoryPageFiltered` 否决：admin 与部分后台调用共用该函数，且容易误伤以后的复用。备选 Hub 再打一条新 Admin 重训 API 否决：多一次往返，也要新路由登记。

2. **复用既有 writeback，`mutation=rebuild`**  
   与 App snapshot 刷新同一 Python 语义：当次近窗重训，Go rebuild 写回可突破 1 小时留旧。备选 `mutation=update` 否决：有模型时只推理，对不上「机器重训」。备选 history 直调 Python 否决：Pro 键只能由 voice 写回。

3. **绑定检查与通知都异步，失败不影响列表**  
   与 CUD 相同：列表成功后 `go` 出去。无绑定直接返回。`DeviceHasActivePredictProBinding` 与 `NotifyPredictProWriteback` 走现有 voice 契约，history 不直查 voice 库。通知失败只打 warning。

4. **窗预热交给写回，history 刷新路径再补一次 warmup**  
   voice 写回已经 warmup。history 侧在 notify 前再 `WarmupPredictMlHistoryWindow`，与 CUD 在窗 miss 时先重建同向，避免写回 warmup 失败时 Python 读到旧窗。两次都是按 MySQL 覆盖无 TTL 窗，可重复执行。

5. **刷新重训不作废 pending**  
   CUD 会立刻删 imminent pending，因为库已变。Hub 刷新是对齐与重学，历史行未必变。与 snapshot GET 一样：先保留上一份展示，写回过程标重训中，成功再覆盖。Live Activity 等写回成功后的既有 Refresh。

6. **Hub 页面不新按钮**  
   继续点历史「刷新」。SSE 已能更新 Pro 区。MAY 在历史卡补一句刷新会重训有效 Pro 模型；总览卡保持「本卡不改 Redis、不训练」。

7. **与 CUD 写回合并时 CUD 优先**  
   既有单飞按 mutation 优先级合并。刷新与同时发生的 CUD 撞车时，CUD 写回可盖过 rebuild。运维可再点一次历史刷新补重训。

## Risks / Trade-offs

- [GET 带副作用] → 仅 `rebuild` 为真的 admin list；分页与使用统计不传该参数。  
- [连点刷新打满训推] → 写回按宝宝单飞；Python 重建持设备锁。  
- [写回与 CUD 合并丢掉 rebuild] → 接受；再刷新可补。  
- [无本地 Redis/prediction 时难联调] → 单测覆盖通知条件；集成核对放到有栈环境。  
- [history-refresh-rebuild-redis 未归档] → 实现以现网 admin `rebuild` 为准，不把本变更绑进那次归档。

## Migration Plan

1. 先确认 history-service 已识别 admin list `rebuild`。  
2. 发 history-service：admin 刷新成功后异步通知 `mutation=rebuild`。  
3. 若 Hub 文案有改，再发 gateway-app。  
4. voice-service 与 python-prediction 沿用既有 writeback / rebuild，无需新路由。  
回滚：去掉 admin list 成功后的写回通知即可；历史 `rebuild` 对齐 Redis 的行为保持。

## Open Questions

无。无绑定跳过、App v2 不重训、总览仍只读，已写入规格。
