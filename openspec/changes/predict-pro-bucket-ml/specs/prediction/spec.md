# Spec Delta

## MODIFIED Requirements

### Requirement: Pro 试用与付费与邀请开通 MUST 校验喂养资格

对 `predict_capability_pro` 的点试用、功能建单（创建订单）、邀请码兑换成功履约前，系统 MUST 确认当前请求设备在 `predict_pro_entry` 下 `qualified=true`，并且当前宝宝非预约历史合计不少于 30 条；否则 MUST 拒绝且 MUST NOT 授予权益。基础版开通路径 MUST NOT 要求该资格。Pro 开通 MUST NOT 要求基础版已开通。该 30 条是开通前置，MUST NOT 被解释为每个预测桶都必须已有 30 条才允许开通。开通成功 MUST NOT 自动把该 wx 当前选用改为 Pro。

#### Scenario: 未合格拒绝 Pro 试用

- **WHEN** 用户点 Pro 试用但喂养资格未合格
- **THEN** 系统 MUST 拒绝，MUST NOT 标记试用 used，MUST NOT 写 Pro 权益

#### Scenario: 合格后可付费开通 Pro 且无需基础版

- **WHEN** 设备喂养合格、非预约历史合计不少于 30 条，且用户无基础版权益，支付 Pro SKU 成功
- **THEN** 系统 MUST 授予 Pro 人权益
- **AND** 该 wx 当前选用 MUST 仍默认为基础轨

#### Scenario: 基础版开通不查 Pro scene

- **WHEN** 用户开通基础版（支付/邀请/试用）
- **THEN** 系统 MUST NOT 因 `predict_pro_entry` 未合格而拒绝

#### Scenario: 非预约不足 30 条拒绝开通

- **WHEN** 喂养资格合格但宝宝非预约历史合计少于 30 条
- **THEN** 系统 MUST 拒绝 Pro 试用、建单或邀请履约
- **AND** MUST NOT 授予 Pro 权益

### Requirement: Pending items MAY carry optional expect fields through Redis and MQ

The `PUT /device/api/predict/imminent/pending` event item schema SHALL accept optional fields `expectKind`, `expectDurationSec`, `expectAmount`, `expectUnit`, and `expectLeafTitle` in addition to `eventId`, `nextAt`, and `title`. On successful full-replace sync, the voice service MUST persist these fields on the Redis pending item when present, and MUST copy them onto the delayed fire message payload alongside `deviceNo`, `eventId`, `nextAt`, and `title`. Redis match for 对账仍以 eventId+nextAt 为准。Go 权威写入 Pro imminent 时，若 prediction 对该桶给出有把握的 expect，MUST 同样持久化这些字段并复制到 Pro 延时消息；合并根条目 MUST NOT 写入 expect。基础 PUT MUST NOT 改写 Pro 键上的 expect。

#### Scenario: Sync stores duration expect

- **WHEN** 客户端提交含 `expectKind=duration` 与正 `expectDurationSec` 的事件且同步成功
- **THEN** Redis 该宝宝待办中对应项 MUST 保留上述 expect 字段，且随后发布的延时消息 MUST 携带相同字段

#### Scenario: Sync stores amount expect

- **WHEN** 客户端提交含 `expectKind=amount`、正 `expectAmount`、单位与可选叶子名的事件且同步成功
- **THEN** Redis 与延时消息 MUST 保留这些 expect 字段

#### Scenario: Omitting expect still syncs

- **WHEN** 客户端仅提交 `eventId`/`nextAt`/`title`（无 expect）
- **THEN** 同步 MUST 成功，行为与扩展前一致（待办可调度）

#### Scenario: Pro 写入保留推理 expect

- **WHEN** prediction 对非合并桶返回 duration expect 且 Go 成功重写 Pro imminent
- **THEN** Pro Redis 对应项 MUST 含相同 expect 字段
- **AND** Pro 延时消息 MUST 携带这些字段
- **AND** 基础 imminent 键 MUST 保持不变

### Requirement: System SHALL expose internal GET of imminent pending for Python

The system SHALL provide `GET /voice/internal/api/predict/imminent/pending` that returns `{ "events": [...] }`. The route MUST be registered on voice-service behind the same internal secret middleware as `GET /voice/internal/api/predict/active-eta` (`X-Device-Gateway-Internal-Secret`). When the selected rail key is missing, empty, or contains illegal JSON, the response MUST be an empty `events` list (not an error solely for emptiness or corrupt payload). Field names MUST align with the App sync. The query MUST accept `deviceNo` and MAY accept positive `wxId`. When `wxId` is present, the handler MUST read that wx 当前选用轨：选用为 Pro 且 Pro 权益仍有效则读 Pro imminent；否则 MUST 读基础轨。无 `wxId` MUST 读基础轨。选用为 Pro 时 MUST NOT 用基础轨列表回填空的 Pro 待办。Pro 列表项在推理曾写入 expect 时 MUST 把这些字段返回给调用方。

#### Scenario: Get returns stored events

- **WHEN** Redis 已有一条 imminent 待办且内部 GET 该 deviceNo（密钥合法）且未带 `wxId`
- **THEN** 响应 events MUST 包含基础轨对应 eventId/nextAt/title 及已存 expect* 字段

#### Scenario: Missing key empty list

- **WHEN** 所选轨 Redis 无该宝宝 imminent pending 键
- **THEN** GET MUST 成功返回空 events 列表

#### Scenario: No push side effects

- **WHEN** 内部 GET 成功
- **THEN** 系统 MUST NOT 因此发布延时消息或可见推送

#### Scenario: 选用 Pro 的 wx 读 Pro 待办

- **WHEN** 内部 GET 带正 `wxId`，该 wx 已选用 Pro 且权益有效，Pro 键已有待办且某非合并项含 duration expect
- **THEN** 响应 events MUST 来自 Pro 轨并含该 expect 字段
- **AND** MUST NOT 返回基础轨列表冒充 Pro
- **AND** MUST NOT 改用基础轨同事件 expect

#### Scenario: 有 Pro 权益但选用基础仍读基础轨

- **WHEN** 内部 GET 带正 `wxId`，该 wx 持有有效 Pro 但当前选用为基础或尚无选用记录
- **THEN** 响应 events MUST 来自基础轨

### Requirement: System SHALL expose internal GET of active ETAs for Python

The system SHALL provide `GET /voice/internal/api/predict/active-eta` that returns `{ "items": [...] }` for a `deviceNo` from Redis. When the selected rail key is missing or empty, the response MUST be an empty `items` list (not an error solely for emptiness). Field names MUST align with the App sync item schema (`rootEventId`, `leafEventId`, `historyId`, `title`, `startAt`, `expectEndAt`) so Python can match identifiers. The query MAY accept positive `wxId`. When `wxId` is present, the handler MUST 按该 wx 当前选用轨读取：选用为 Pro 且权益仍有效则读 Pro active-eta；否则 MUST 读基础轨。无 `wxId` MUST 读基础轨。选用为 Pro 时 MUST NOT 用基础 active-eta 回填空的 Pro 键。Pro active-eta MUST 来自最近一次成功的 prediction 推理写入，MUST NOT 在推理成功后仍固定为空表。

系统 MUST 提供内部 GET 返回 `{ items }`；空键 MUST 返回空列表；字段与 App 同步对齐；带 `wxId` MUST 按该 wx 当前选用轨读取。

#### Scenario: Get returns stored items

- **WHEN** 基础轨 Redis 已有一条 ETA 且内部 GET 该 deviceNo 且未带 `wxId`
- **THEN** 响应 items MUST 包含对应 startAt/expectEndAt 与 rootEventId/leafEventId 字段

#### Scenario: Missing key empty list

- **WHEN** 所选轨 Redis 无该宝宝 active-eta 键
- **THEN** GET MUST 成功返回空 items 列表

#### Scenario: 选用 Pro 的 wx 读 Pro active-eta

- **WHEN** 内部 GET 带正 `wxId`，该 wx 已选用 Pro 且权益有效，Pro active-eta 已写入含正 `expectEndAt` 的非合并项
- **THEN** 响应 items MUST 来自 Pro 轨且含该 `expectEndAt`
- **AND** MUST NOT 改读基础 active-eta

## ADDED Requirements

### Requirement: Pro 推理成功后 MUST 写入 expect 与 active-eta

prediction 推理成功后，Go MUST 将返回的桶级事件整表写入 Pro imminent，并入有效预约约定项。非合并且响应含有把握 expect 的项 MUST 带上这些字段。Go MUST 将响应 `activeEtas` 整表写入 Pro active-eta。MUST NOT 在推理成功后把 Pro active-eta 写成空表，除非响应本身为空列表。推理失败 MUST NOT 用基础 pending 或基础 ETA 回填 Pro 键。

#### Scenario: 成功写入 Pro ETA

- **WHEN** 推理成功且 `activeEtas` 含一条非合并进行中项与正 `expectEndAt`
- **THEN** Pro active-eta Redis MUST 含该项
- **AND** 基础 active-eta 键 MUST 保持不变

#### Scenario: 推理失败不回填基础 ETA

- **WHEN** CUD 后 Pro 重算时 prediction 失败
- **THEN** Pro active-eta MUST NOT 被写成基础 active-eta 的副本

### Requirement: Pro 快照 MUST 返回桶级预测与 expect

`GET /device/api/predict/pro/snapshot` 在该 wx 当前选用为 Pro 且权益有效时，MUST 返回 Pro imminent 中的桶级事件，包含非合并子项的 `eventId`/`nextAt`/`title`/可选 `parentEventName` 与已存 expect 字段，以及 `alerts`。合并根项 MUST NOT 带 expect。快照 MUST 同时返回当前 Pro `activeEtas`（可空）。未选用 Pro 时 MUST NOT 返回该正文。

#### Scenario: 非合并快照含子项 expect

- **WHEN** 选用 Pro 的用户拉取快照，Pro 待办含叶子 A 的 amount expect
- **THEN** 快照 events MUST 含 A 及其 expect 字段

#### Scenario: 快照含进行中 Pro ETA

- **WHEN** 选用 Pro 且 Pro active-eta 已写入
- **THEN** 快照 MUST 含对应 `activeEtas`

### Requirement: Pro 训推窗口 SHALL 为每预测桶最近至多 30 条

Go 调用 prediction 首训或 CUD 推理时，MUST 按「每预测桶最近至多 30 条非预约」的契约请求，MUST NOT 再要求 prediction 只使用全宝宝跨事件最近 30 条作为该次训推样本。开通门槛仍为宝宝非预约合计不少于 30 条。CUD 后仍须立即推理，满 30 条新增的后台重训 MUST NOT 阻塞该次写入。

#### Scenario: CUD 后按桶推理

- **WHEN** 宝宝有有效 Pro 绑定且发生历史 CUD
- **THEN** Go MUST 请求 prediction 按当时各桶窗口推理
- **AND** 成功后 MUST 按返回结果重写 Pro 待办与 Pro active-eta
