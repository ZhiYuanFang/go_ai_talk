# Design

## Context

见 `proposal.md`。基础预计由 Flutter 锚点链计算后经 `expect-batch` 写入 `expect_*`；Hub 准确率仍按 1800 秒命中率读这些列。Pro 展示由 voice 写回 Redis，history 尚无 Pro 预计列，也没有 App `/device/history/api/predict-accuracy*`。Flutter 已按 `rail=pro` 调用这两条 GET，失败不回落基础戳。

Python 现网 infer/deliver 读当前 ML 窗，且只返回墙钟之后的 `nextAt`。给历史行打戳必须看见「该条之前」的样本，并接受相对现在已经过点的预计。history-service 只直连本域表，事件字典走 device HTTP；prediction 客户端目前在 voice。

未归档的 `predict-pro-snapshot-readonly` 已把快照 GET 改成只读。本设计保持该只读，重放不挂在 GET 上。

## Goals / Non-Goals

**Goals:**
- 服务端按桶时间轴写出独立 Pro 戳，补记后连锁后续行。
- 重放用当前在线模型 + 前缀窗，不还原旧模型。
- App/Hub 按已存戳做合成分；Hub 并排两轨。
- CRUD 与快照 GET 都不被重放拖住，重放不重训、不写展示键。

**Non-Goals:**
- 不改基础锚点链、`expect-batch`、App 基础本机合成分。
- 不让客户端上传或重放 Pro 预计。
- 不用基础戳回填 Pro。
- 不在本仓改 Python 代码；前缀推理作为兄弟仓契约。
- 不把展示写回的 1 小时留旧套到准确率戳上。
- 不在准确率 GET 上补戳。

## Decisions

1. **独立列，不复用基础 expect**  
   库列 `pro_expect_start_time` / `pro_expect_end_time` / `pro_expect_amount`，JSON `proExpectStartTime` 等。基础列继续只服务基础轨。备选：共用 `expect_*` 再加 rail 字段。否决：expect-batch 与 Pro 重放会互相覆盖。

2. **重放挂在 history CUD 成功之后，异步执行**  
   history-service 落库并完成既有缓存/通知后，按 `deviceNo` 串行投递重放。CRUD HTTP 立即返回。备选：塞进新增同步路径。否决：前缀推理次数随桶内行数增长，不能挡记录。

3. **取数经 prediction 前缀契约，写列仍由 history 完成**  
   兄弟仓新增只读内部接口（建议 `POST /v1/internal/infer-prefix`）：`deviceNo`、截止 `(beforeStartTime, beforeHistoryId)`、内部密钥。Python 用当前在线模型，样本为去掉预约后、严格早于截止点的近最多 1000 条混合非预约，MUST NOT 训练，MUST NOT 写 Redis，MUST NOT 按墙钟丢掉已过点预计。Go 可用 history 或 voice 上的 prediction 客户端调用；无论谁取数，Pro 列只由 history-service 写本域库。备选：直接调现网 infer。否决：infer 会读含未来行的当前窗，且省略过点 `nextAt`。

4. **桶规则对齐基础锚点链，样本窗对齐 Pro 混合学习**  
   合并根同桶，非合并按叶子。桶内按 `startTime`、再按 `id`。桶首省略。给某一行打戳时，前缀窗是该行之前的混合非预约，不是只含同桶行，因为 Pro 模型按混合样本推理。从响应里取该行所属桶的 `nextAt` 作为 `proExpectStartTime`；结束/用量优先取与该行实际叶子匹配的 expect，否则取胜出叶 expect。一次性或无量维只打开始时刻。

5. **当前模型，不还原旧文件**  
   每次重放加载当时盘上当前版本。旧行的戳表示「用现在的模型回看当时前缀会猜什么」，便于同一把尺子比较，也避免保存历史权重。备选：按发生日加载旧模型。用户已否定。

6. **连锁范围**  
   变更点及同桶后续行必须重算。近 7 日窗内该桶仍空的更早行一并按各自前缀补算，否则上线后旧日永远无柱。窗内已有戳且前缀未变的更早行可保持。预约 CUD 不重放间隔桶。

7. **展示写回与重放分开**  
   CUD 后既有 ML 窗维护与 Pro 展示写回仍走原路径。重放失败只让 Pro 戳留空，不回滚 history，不用基础戳，不清展示键。快照 GET 仍只读。

8. **计分只读已存戳**  
   App Pro 接口与 Hub `rail=pro` 只认正 `proExpectStartTime`。Hub 缺省 `rail=basic`，但两轨日 % 都改为合成分。`S_qty`：相对误差 `|actual-expect|/max(|expect|,ε)`，0 满分、≥0.5 零分。有用量用用量，否则用时长秒。日明细带 `score` 与可选量/时长，供 Flutter 映射小结。

9. **路由与 usage**  
   App 路径挂 history-service，走既有 `/device/history/api/*` 反代与 App Bearer。Admin 仍走原 predict-accuracy 路径并加 `rail`。新 App GET 的 usage 计入待负责人确认；确认前不改 `maintenance_skip`。

## Risks / Trade-offs

- [Python 前缀契约未先上线] → Go 重放无法打戳，Pro 柱保持空；发版顺序为先 python-prediction，再 history/voice。  
- [近窗逐行前缀推理次数多] → 按宝宝串行、同一次 CUD 合并重放；CRUD 不等待。  
- [当前模型回看旧日 ≠ 当时线上猜] → 接受；产品锁定不还原旧模型。  
- [CUD 返回后短时间无 Pro 戳] → App 下拉会再拉总览；重放完成后 WS 回传新列。  
- [Hub 日 % 从命中率改为合成分] → 预期口径切换，页面说明同步改。  
- [usage 未确认] → 实现前询问；未答复不改 denylist。

## Migration Plan

1. 兄弟仓发布前缀推理。  
2. history 库补 Pro 列；发布 history-service（写列、重放、App/Admin API）与需要带 prediction 客户端时的 voice-service。  
3. 发布更新后的 `history.html`（随 gateway-app 或静态资源宿主）。  
4. Flutter 无需改路径，Go 可用后 Pro 准确率即可拉取。  
回滚：停重放与 App Pro 路由，Hub 可回到只读基础列；列可保留不用。合成分回滚需同时恢复 Hub 命中率实现。

## Open Questions

- 新 App GET 是否计入 usage：实现开始前向负责人确认。不改变戳源、路径或任务拆分。
