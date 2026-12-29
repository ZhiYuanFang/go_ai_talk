# Design

## Context

见 `proposal.md`。`runPredictProWriteback` 在 Python JSON 返回后读取关闭集合；GET 失败会 `markPredictProDisplayFail(..., forecast_off_unreadable)` 并直接返回。成功读到后，关闭根在进入 `pyByID`、`consider` 和预约合并前就被丢掉，因此展示、alerts、pending 一起缺失。`loadLAPendingForRail(..., "pro")` 在展示键存在时优先用展示 `events`。

## Goals / Non-Goals

**Goals:**

- 写回对关闭根继续裁定并写入展示。
- pending、延时、fire、补发、LA 临近候选按关闭集合过滤。
- 关闭集合读失败默认全开并继续写回。

**Non-Goals:**

- 不改 1 小时表、漏记点、预约不滚动、`activeEtas` 不因关推演删除。
- 不改基础轨客户端 pending 写入。
- 不把 `PUT` 持久化失败改成成功。
- 不编写测试文件。

## Decisions

1. **先全量裁定，再过滤 pending**  
   去掉写回循环里对关闭根的提前 `continue`。展示 `events`/`alerts` 用全量裁定结果。生成 pending 后再去掉关闭根及其子桶，延时只投过滤后的 pending。  
   备选：展示也过滤。否决，重新打开无法立刻显示。

2. **读失败当空集合**  
   写回调用读取函数时，若仅因 Redis GET 失败：打警告，关闭集合当空，继续写回。不再写入 `forecast_off_unreadable` 失败态。键缺失、空串、坏 JSON 保持现有全开。  
   备选：读失败则 pending 不更新。否决，会卡 CUD 后的推送恢复。

3. **LA 只读 Pro pending**  
   `loadLAPendingForRail` 的 Pro 分支改为读 `voice:predict:propending:{deviceNo}`。展示键仍供快照。pending 空则临近候选空，不回落展示。

4. **关/开仍异步写回**  
   上报成功后继续 `mutation=none` 写回，立刻按新集合重写 pending。展示保留关闭根。

5. **Hub 失败码**  
   实施后写回失败原因不再包含关闭集合读不到。若随后归档 `hub-predict-pro-fail-reason`，合并时去掉该失败码，不得把读失败重新做成写回失败。

## Risks / Trade-offs

- [读失败窗口内关闭根可能被叫醒] → 接受全开；记警告；下次成功读取后的写回再过滤。
- [只发 Go、旧 Flutter 仍等快照删根] → 旧端本机开关仍会置灰；卡面即时恢复依赖新 Flutter。
- [展示回落 pending 的过渡路径] → 仅展示键缺失时发生；此时关闭根本就不在 pending，回落结果偏推送侧，可接受。

## Migration Plan

1. 部署 voice-service 与 history-service。
2. 再部署 Flutter。
3. 更新 runbook：展示可含关闭根；pending/LA 过滤；读失败全开。
4. 回滚：恢复写回前删展示关闭根、读失败失败返回、LA 读展示 events。

## Open Questions

无。
