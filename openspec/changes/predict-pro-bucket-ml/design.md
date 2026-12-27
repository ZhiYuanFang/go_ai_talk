# Design

## Context

见 `proposal.md`。`predict_pro.go` 的 `WritePredictProFromInfer` 目前只写入 `eventId`/`nextAt`/`title`，并把 Pro active-eta 写成 `[]`。prediction 客户端 `EventPredict` 也不解析 expect。快照接口已能透传 pending 上的 expect 字段，但 Redis 里没有这些值。双轨键、选用、按轨 GET/LA 已由 ml-rail 落地。

## Goals / Non-Goals

**Goals:**
- 把 prediction 桶级 expect 与 activeEtas 写入 Pro 键。
- 快照返回桶级事件、expect 与 activeEtas。
- 开通 30 条门槛保持。

**Non-Goals:**
- 不在 Go 内重跑机器学习或亲和。
- 不改基础 PUT。
- 不新增 Go 微服务。

## Decisions

1. **客户端结构扩字段**  
   infer 事件增加 expect* 与 `parentEventName`；结果增加 `activeEtas`。未知字段忽略策略改为显式解析，避免再次丢字段。

2. **写入**  
   成功 infer 后整表替换 Pro pending（合并预约）、alerts、Pro active-eta。延时消息复制 expect。失败保持空，不回填基础。

3. **快照**  
   在现有 events+alerts 上增加 `activeEtas`，events 含非合并子项。App 不直连 prediction。

4. **LA / 推送**  
   继续按 wx 选用读 Pro 键；有 expect 后既有后缀与锁屏短槽自然变完整。进行中 `expectEndAt` 改从 Pro ETA 投影。

## Risks / Trade-offs

- [旧 prediction 未升级] → 先发 prediction 再发 Go；缺字段时 Pro expect 仍空，但不回填基础。  
- [合并根无 expect] → 与基础轨一致。  
- [快照体积增加] → 仍按宝宝一份，可接受。

## Migration Plan

1. 先 prediction。  
2. 再 Go 写入与快照。  
3. 最后 Flutter。  
回滚：恢复只写 nextAt、active-eta 空表。

归档顺序：先归档已完成的 `predict-pro-ml-rail`，再归档本变更。ml-rail 合并后主规格仍写「跨事件最近 30 条」。实现阶段 MUST 改写下列标题为按桶窗口与桶级 expect；主规格写妥后归档本变更可 `--skip-specs`。走合并 delta 时，MUST 同步改写，避免与本变更新增要求并存：

- `prediction`：`开通 Pro 后 SHALL 触发该宝宝首训`、`Pro 训练与推理 SHALL 围绕最近 30 条非预约`、`当前选用为 Pro 的 wx MUST 能读取 Pro 快照与告警`
- `history-feeding`：`历史 CUD 后 SHALL 作废双轨待办并驱动 Pro 重算`

## Open Questions

- 无。
