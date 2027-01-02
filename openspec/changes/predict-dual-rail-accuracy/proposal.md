# Proposal

## Why

Pro 准确率在客户端已经按双轨接好，但 Go 仍只有基础轨 `expectStartTime` 和 Hub 的 30 分钟命中率。补记、改时、删除会改时间轴，基础轨会按桶连锁重放后续预计；Pro 若只在新增时抄发生前展示，补记会漏戳、后续行也会停在旧猜。选用 Pro 后 App 会去拉 Go 的 Pro 准确率接口，现网没有这些接口，列表会失败且不得回落到基础戳。

## What Changes

- history 为每条非预约记录增加独立 Pro 预计列（开始、结束、用量），与基础 `expect*` 分列存储。普通 add/update 与基础 `expect-batch` MUST NOT 写入或覆盖 Pro 列。客户端 MUST NOT 上传 Pro 预计。
- 历史 CUD（含补记）成功后，服务端按预测桶时间轴重放 Pro 预计：桶内按实际开始排序；桶首无前驱则省略；其余行用**当前在线 Pro 模型**加上**该条之前的历史窗**推理，再写入该行 Pro 列。MUST NOT 还原当时旧模型，MUST NOT 用发生前 `prodisplay` 冻结代替重放。
- 补记插入、改时、改事件或删除后，同桶后续行的 Pro 戳 MUST 连锁重算，对齐基础轨锚点链。预约桶不做 Pro 间隔戳。CRUD HTTP MUST NOT 等待重放完成。重放 MUST NOT 近窗重训，MUST NOT 改写 Pro 展示键。
- 重放推理 MUST 走前缀窗契约：样本截到该条之前，且 MUST 返回该条发生前模型给出的 unix 秒预计，即使相对墙钟已过点。现网 infer/deliver 只返回「当前之后」的 `nextAt`，不能直接拿来给历史行打戳。本仓依赖兄弟仓 `python_ai_talk` 提供该只读前缀推理；本仓提案不在本仓库改 Python 代码。
- 新增 App 只读接口，路径与已发 Flutter 锁定一致：
  - `GET /device/history/api/predict-accuracy?deviceNo=&rail=pro`
  - `GET /device/history/api/predict-accuracy/day?deviceNo=&rail=pro&rootEventId=&day=`
  只计已存正 Pro 开始预计。合成分与 App 现行尺子相同：`S_time` 在 ≤1800 秒满分、≥7200 秒零分，有量或时长时 `0.7*S_time+0.3*S_qty`，日 % 为当日合成分均值四舍五入；无样本日为 null。归日 `Asia/Shanghai`。
- **BREAKING**（Hub 日 % 口径）：Admin 准确率 API 增加 `rail=basic|pro`，两轨都改为与 App 相同的合成分。缺省 `rail` 仍读基础列，避免旧 Hub 请求断掉，但日 % 不再是 1800 秒命中率。Hub 设备页准确率区并排展示基础轨与 Pro 轨。
- 缺 Pro 戳的旧行不计 Pro 样本。MUST NOT 用基础戳回填 Pro。无有效 Pro、无当前模型、前缀窗推理失败时，对应行 Pro 戳留空。
- 基础轨锚点链、`expect-batch`、App 选用基础时的本机合成分保持现状。Pro 快照 GET 保持只读。基础 expect 字段语义不变。
- 新 App GET 是否计入 usage：本规划尚未取得负责人确认。未确认前 MUST NOT 改 `maintenance_skip`；路径仍走既有 `/device/history/api/*` 反代。

## Capabilities

### New Capabilities

（无。Pro 戳持久化与 App 准确率读接口归入既有 history-feeding；重放取数与不写展示键归入既有 prediction；Hub 双轨与合成分归入既有 admin-hub。）

### Modified Capabilities

- `history-feeding`：独立 Pro 预计列；CUD 后服务端按时间轴重放并连锁写戳；App 近 7 日 Pro 准确率总览与日明细；普通写路径不得上传或覆盖 Pro 列；禁止用基础戳回填。
- `prediction`：Pro 准确率重放使用当前在线模型与该条之前的历史窗；重放不得重训、不得写 Pro 展示；CRUD 仍异步写回展示；快照 GET 仍只读。
- `admin-hub`：Hub/Admin 准确率改为合成分，并按 `rail` 分基础与 Pro；设备页并排两轨。

## Impact

- `history` 表与 DAO/entity、list/WS 回传、CUD 成功后的异步重放、App/Admin 准确率 API、`resource/public/history.html`。
- voice 或 history 经既有 prediction 内部客户端调用新的前缀推理；history-service 仍不得直查他域库。
- 兄弟仓 `python_ai_talk`：新增只读前缀窗推理（当前模型、不重训、不写 Redis、不过滤成「仅未来 nextAt」）。本仓 apply 以该契约可用为前提。
- 兄弟仓 `flutter_ai_talk` 已按上述 App 路径实现，本变更按该契约落地，不要求 Flutter 再改路径。
- 需重部署：history-service、提供内部转发时的 voice-service、gateway-app（若 usage 确认后改 denylist）、以及 python-prediction。Pro 快照只读行为保持。
- 新 App 路由 usage 计入须在实现前向负责人确认。
