# Design

## Context

见 `proposal.md`。`SnapshotGet` 在鉴权、解析选用并读出 Redis 展示后，固定 `StartPredictProWriteback(..., Mutation: "rebuild")`。注释写明「先返回旧展示，再异步要求 Python 近窗重训」。Flutter `refreshSnapshot()` 被进页、切宝宝、选用 Pro、预测下拉事后管线、CUD 事后管线、关推演对齐、快照缺失「刷新」共用，因此这些路径都会重训。

历史 CUD 已走内部 writeback；关推演走 `mutation=none`；ensure / switch 走只推理写回；24 小时异步重训走 `retrain-done`。Hub 设备详情历史「刷新」走 admin list `rebuild` 后 `ScheduleHubHistoryRefreshRetrain`。App v2 list 即使 `rebuild` 也不通知重训。Python 在模型可用时，CUD 与 none 只推理，`rebuild` 才当次近窗重训。

主规格仍写「刷新 Pro 快照先回旧展示再异步写回」。`hub-history-refresh-retrain` 尚未归档，但 Hub 历史刷新重训已在代码中落地。

## Goals / Non-Goals

**Goals:**
- 快照 GET 变成纯读，去掉读路径上的 rebuild 写回。
- Flutter 无需改调用约定，刷新与再拉快照不再重训。
- 手动近窗重训只留 Hub 设备详情历史「刷新」。
- CUD、关推演、ensure、切轨补写、24 小时回调、Hub 刷新继续写回。

**Non-Goals:**
- 不新增 App 或 Admin 路由，不改快照 JSON 字段。
- 不改 Python `rebuild` / CUD / 24 小时语义。
- 不把 App 历史 `v2/list?rebuild=1` 改成重训。
- 不在展示为空时让 GET 补做首训。
- 不改 Hub 总览只读契约。
- 不在本仓改 Flutter 规格。

## Decisions

1. **在 SnapshotGet 去掉写回，而不是让 Flutter 少调 GET**  
   重训副作用在服务端。客户端继续 GET 对齐展示。备选：Flutter 下拉不再 `refreshSnapshot`。否决：进页、切宝宝、CUD 事后再拉仍会重训，对不上「整条 GET 只读」。

2. **空展示也不在 GET 上补写回**  
   用户已锁定整条只读。展示空时由 ensure、切到 Pro 且结果为空的补写回、CUD 或 Hub 刷新补齐。备选：仅 miss 时 GET 触发 ensure 写回。否决：读接口再次带训推副作用，快照缺失「刷新」又会变成重训入口。

3. **权益过期回滚保持**  
   GET 发现 Pro 过期时，仍按既有规则回滚选用并拒绝 Pro 正文。这是资格处理，不是近窗重训。

4. **满 1 小时改写不再挂在打开 App**  
   旧规格把「打开 App / 拉快照」当成可以重算的时机。GET 只读后，1 小时滚动只发生在后续真实写回。无 CUD、无关推演、无 ensure/切轨、无 Hub 刷新、无重训回调时，过点数字保持上一份。

5. **Hub 历史刷新继续当次 rebuild**  
   这是留下的手动重训。总览刷新仍只读。App 历史手势继续只重建 Redis。

6. **手册与单测跟行为一起改**  
   runbook 里「快照 GET 先回旧展示再异步写回」改为只读。用源码或控制器测试核对 SnapshotGet 不再调用写回；CUD 与 Hub 刷新通知仍在。

## Risks / Trade-offs

- [过点超过 1 小时后打开 App 数字不换] → 接受；下一次 CUD、关推演、ensure/切轨、Hub 刷新或 24 小时回调再裁定。  
- [展示为空时点 App「刷新」仍空] → 接受；补写回走开通、切轨、CUD 或 Hub 刷新，不把 GET 做成隐式重训。  
- [与未归档 Hub 刷新重训并存] → 本变更只停 App GET 写回，不改 Hub 刷新挂接。  
- [Flutter 规格仍写拉快照会更新] → 服务端只读后 GET 仍返回当前数字；客户端规格若写了重训副作用，另开变更。

## Migration Plan

1. 发 voice-service：快照 GET 只读。  
2. 同步改 runbook 说明。  
3. gateway-app、history-service、python-prediction 不必因本变更重部署。Flutter 不必发版。  
回滚：恢复 SnapshotGet 上的 `mutation=rebuild` 写回即可。

## Open Questions

无。整条 GET 只读、空展示不补训、手动重训留 Hub 设备详情历史刷新，均已锁定。
