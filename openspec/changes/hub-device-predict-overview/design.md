# Design

## Context

见 `proposal.md`。`history.html` 已有基础轨「预测上报」与准确率卡；voice Admin 已能只读基础 imminent/ETA。Pro 待办、alerts、按 wx 选用在 voice Redis；Pro 权益在 cash；绑定与账号在 device。`ListWxIDsByDeviceNo` 仍按焦点 `wx.device_no`，与成员真源不完全一致。`ResolveEffectivePredictRail` 在 Pro 失效时会回写选用。`python-prediction` 仅有 train/infer；无模型时 infer 仍可能首训。主规格尚未归档 ml-rail 等变更，本设计按已落地的双轨实现取数。

## Goals / Non-Goals

**Goals:**
- 一个 voice Admin 只读聚合撑起 Hub 新卡。
- 有效轨只读计算；训练态只读查询。
- 宝宝对应 wx 按成员关系列出并带账号。

**Non-Goals:**
- 不改 App 选用、推送、LA、开通。
- 不改预测扇出用的焦点 wx 列表语义。
- 不在 Hub 触发 train/infer 或改 Redis。
- 不把进行中 ETA 纳入新卡（仍留在预测上报）。

## Decisions

1. **voice 聚合，页面只打一个 Admin GET**  
   历史页已用 voice Admin 读预测 Redis。聚合放 voice：读两轨键与选用、调 device 列 wx、调 cash 查 Pro、调 prediction 只读状态。浏览器继续只带 Admin JWT。备选「页面分别打 device/cash/voice」否决：会把权益与内部密钥面暴露到编排层，且难保证只读有效轨。

2. **有效轨 Peek，禁止走会回写的 Resolve**  
   新增只读计算：读选用 + cash 权益，不 `persistPredictRail`，不 `ApplyPredictProExpiryRollback`。与 App 读路径的「看到有效轨」一致，但运维刷新无副作用。

3. **成员关系列对应 wx，不改扇出列表**  
   新内部契约按 `wx_baby_member` ∪ 焦点漏网行返回 `wxId`+`account`。既有 `wx-ids-by-device-no` 保持焦点语义，避免本 Hub 变更改推送扇出。`wx/list?q=` 模糊匹配否决。

4. **预测与预警读 Redis 快照**  
   基础 pending、Pro pending、Pro alerts 与 App 当前权威一致。不为「此刻预警」再 infer：预警含依赖 `now` 的 overdue，会略旧，但不会误训。空 Pro 不回填基础。

5. **prediction 只读 GET status**  
   兄弟仓增加 `GET /v1/internal/status?deviceNo=`（或等价），内部密钥与 train/infer 相同。`trained=true` 当且仅当已发布且为当前在线模型版本。无文件或旧版模型为未完成。Go 客户端新增 Status，禁止用 Train/Infer 探活。status 失败时总览仍返回 Redis，训练态标不可达。

6. **Hub 布局**  
   新卡 `hub-card-span-2`：上为账号表（wxId、可选 account、在用版本、开通 Pro）；下为宽屏左基础预测、右 Pro 预测+预警+训练态。保留预测上报与准确率。

## Risks / Trade-offs

- [预警快照过期] → 文案标明为上次 Pro 推理写入的预警；需要「此刻」再另开需求。  
- [cash 单行失败] → 该行开通态显示未知，其余行与两轨仍返回。  
- [成员多于 64] → 截断标记，页面明示未列全。  
- [python 未先发 status] → Go 将训练态标不可达，两轨 Redis 仍可看。  
- [主规格未合并双轨] → 实现以现网 Redis 键与选用为准；归档时把本 delta 并入当时主规格。

## Migration Plan

1. 先发布 `python-prediction` 只读 status。  
2. 再发 device 内部列 wx、voice 聚合、gateway 静态页。  
3. 回滚：去掉 Hub 新卡与 Admin 聚合；status 接口可留，无写路径。

## Open Questions

- 无。账号列展示 `account`（空则「—」）；到期时间本期不强制，开通列只要求是否有效。
