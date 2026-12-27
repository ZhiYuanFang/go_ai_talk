# Spec Delta

## MODIFIED Requirements

### Requirement: 系统 MUST 仅提供预测能力 Pro 商业开通壳

cash-service MUST 种子并对人维护功能 `predict_capability_pro`（`activation_subject=user`，`unlock_methods` 含 `payment,invite_code`，MUST NOT 含 `ad`）。MUST 支持支付建单、邀请兑换、显式点试用（自点击起算 7 日写入人权益）。App catalog MUST 可返回该项及真实 `unlocked`/`status`。持有有效 Pro 权益 MUST NOT 自动把该 wx 切到 Pro 业务轨。该 wx MUST 可在基础轨与 Pro 轨之间显式选用；当前选用为 Pro 且权益仍有效时，快照、推送数据源、Live Activity 与内部 GET MUST 使用 Pro 轨。未选用、从未选用、或到期后 MUST 走基础轨。推送是否允许发出仍 MUST NOT 把 Pro 当作商业发送门禁。基础轨与 Pro 轨的待办、叫醒、去重、限流与锁屏预测内容 MUST 业务解耦；两轨 MUST 只共享喂养历史、进行中记录、预约约定与事件目录等事实。

#### Scenario: 合格用户可点试用开通 Pro

- **WHEN** 绑机用户喂养资格合格、最近非预约历史不少于 30 条、试用未用、非 VIP、无有效 Pro 权益，调用点试用且 featureId 为 `predict_capability_pro`
- **THEN** 系统 MUST 写入约 7 日人权益且试用标为 used
- **AND** 该 wx 当前选用 MUST 仍为基础轨，除非用户随后显式选用 Pro

#### Scenario: 开通 Pro 后默认仍走基础轨

- **WHEN** 用户刚获得有效 Pro，且尚未显式选用 Pro
- **THEN** 该 wx 的 imminent 推送与 Live Activity 预测段 MUST 仍使用基础轨 `nextAt`
- **AND** MUST NOT 仅因 catalog 显示已开通而改读 Pro 待办

#### Scenario: 显式选用 Pro 后走 Pro 数据源

- **WHEN** 用户持有有效 Pro，已显式将当前选用设为 Pro，且该宝宝 Pro 待办已写入
- **THEN** 该 wx 的 imminent 推送与 Live Activity 预测段 MUST 使用 Pro 轨 `nextAt`
- **AND** 同机当前选用为基础的其他 wx MUST 仍使用基础轨

#### Scenario: 开通 Pro 不改变推送资格

- **WHEN** 用户已开通 Pro 或未开通 Pro
- **THEN** imminent 推送是否允许发出 MUST NOT 仅因 Pro 权益有无而不同（由既有非商业门禁决定）
- **AND** 数据源 MUST 按该 wx 当前选用轨

### Requirement: Pro 商业开通 MUST 仍校验 predict_pro_entry 且不授予推送特权

对 `predict_capability_pro` 的点试用、建单、邀请兑换，系统 MUST 继续要求当前绑机在场景 `predict_pro_entry` 下 `qualified=true`，并且当前宝宝最近非预约历史不少于 30 条。App `GET /cash/app/api/predict-pro/eligibility` MUST 保持既有喂养字段并 **计入 usage**，且 `qualified` MUST 在上述两项均满足时才为 true。通过开通获得的 Pro 权益 MUST NOT 被解释为「额外放行」imminent 推送（发送资格仍见非商业门禁）。开通成功后，系统 MUST NOT 自动把该 wx 的当前选用改为 Pro；用户显式选用 Pro 后，该 wx MUST 可读 Pro 轨。

#### Scenario: 未合格仍拒 Pro 试用

- **WHEN** 用户点 Pro 试用但 `predict_pro_entry` 未合格
- **THEN** 系统 MUST 拒绝且 MUST NOT 写 Pro 权益

#### Scenario: 不足 30 条仍拒开通

- **WHEN** `predict_pro_entry` 已合格，但当前宝宝最近非预约历史少于 30 条，用户点试用、建单或邀请兑换 Pro
- **THEN** 系统 MUST 拒绝且 MUST NOT 写 Pro 权益

#### Scenario: 已开通 Pro 不单独放行推送

- **WHEN** 用户仅有 Pro 权益、非 VIP，且其它推送门禁与未开通用户相同
- **THEN** 推送路径 MUST NOT 额外因 Pro 放行或拒绝发送资格（与未开通用户同一套非商业规则）

### Requirement: App MUST 可查询预测 Pro 喂养资格且计入 usage

cash-service MUST 提供已登录 App API `GET /cash/app/api/predict-pro/eligibility`（路径精确以实现登记为准）。`device_no` MUST 取自网关注入内部头。响应 MUST 同构 UCG/值得留意资格字段：`qualified`、`requiredDays`、`effectiveDays`、`remainingDays`、可选 `message`。`qualified` MUST 同时要求 `predict_pro_entry` 合格，以及当前宝宝非预约历史不少于 30 条。该 30 条 MUST 去掉预约事件，按宝宝合计；训练与推理 MUST 使用其中按发生时刻新到旧的最近 30 条。系统 MAY 在响应中附带该 30 条计数进度，供客户端解释拒绝原因。该接口 **MUST 计入** App API 使用统计：MUST NOT 写入 `usagestats/maintenance_skip.go`。MUST 具备 `g.Meta` summary 供 apiregistry。MUST NOT 加入 Bearer 匿名白名单。计数 MUST 经 history 契约完成，MUST NOT 由 cash 直查 history 库。

#### Scenario: 未满 7 日返回进度

- **WHEN** 绑机用户请求 Pro eligibility 且连续有效日不足配置值
- **THEN** `qualified` MUST 为 false，且 `effectiveDays` / `remainingDays` / `requiredDays` MUST 反映进度

#### Scenario: 喂养合格但不足 30 条

- **WHEN** `predict_pro_entry` 已合格，但最近非预约历史少于 30 条
- **THEN** `qualified` MUST 为 false

#### Scenario: 请求计入 usage

- **WHEN** 客户端调用 Pro eligibility
- **THEN** gateway-app usage 统计 MUST 可计到该 METHOD+path（维护排除列表 MUST NOT 含该项）

### Requirement: Pro 试用与付费与邀请开通 MUST 校验喂养资格

对 `predict_capability_pro` 的点试用、功能建单（创建订单）、邀请码兑换成功履约前，系统 MUST 确认当前请求设备在 `predict_pro_entry` 下 `qualified=true`，并且当前宝宝最近非预约历史不少于 30 条；否则 MUST 拒绝且 MUST NOT 授予权益。基础版开通路径 MUST NOT 要求该资格。Pro 开通 MUST NOT 要求基础版已开通。

#### Scenario: 未合格拒绝 Pro 试用

- **WHEN** 用户点 Pro 试用但喂养资格未合格
- **THEN** 系统 MUST 拒绝，MUST NOT 标记试用 used，MUST NOT 写 Pro 权益

#### Scenario: 合格后可付费开通 Pro 且无需基础版

- **WHEN** 设备喂养合格、最近非预约历史不少于 30 条，且用户无基础版权益，支付 Pro SKU 成功
- **THEN** 系统 MUST 授予 Pro 人权益
- **AND** 该 wx 当前选用 MUST 仍默认为基础轨

#### Scenario: 基础版开通不查 Pro scene

- **WHEN** 用户开通基础版（支付/邀请/试用）
- **THEN** 系统 MUST NOT 因 `predict_pro_entry` 未合格而拒绝

### Requirement: System SHALL expose internal GET of imminent pending for Python

The system SHALL provide `GET /voice/internal/api/predict/imminent/pending` that returns `{ "events": [...] }`. The route MUST be registered on voice-service behind the same internal secret middleware as `GET /voice/internal/api/predict/active-eta` (`X-Device-Gateway-Internal-Secret`). When the selected rail key is missing, empty, or contains illegal JSON, the response MUST be an empty `events` list (not an error solely for emptiness or corrupt payload). Field names MUST align with the App sync. The query MUST accept `deviceNo` and MAY accept positive `wxId`. When `wxId` is present, the handler MUST read that wx 当前选用轨：选用为 Pro 且 Pro 权益仍有效则读 Pro imminent；否则 MUST 读基础轨。无 `wxId` MUST 读基础轨。选用为 Pro 时 MUST NOT 用基础轨列表回填空的 Pro 待办。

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

- **WHEN** 内部 GET 带正 `wxId`，该 wx 已选用 Pro 且权益有效，Pro 键已有待办
- **THEN** 响应 events MUST 来自 Pro 轨
- **AND** MUST NOT 返回基础轨列表冒充 Pro

#### Scenario: 有 Pro 权益但选用基础仍读基础轨

- **WHEN** 内部 GET 带正 `wxId`，该 wx 持有有效 Pro 但当前选用为基础或尚无选用记录
- **THEN** 响应 events MUST 来自基础轨

### Requirement: System SHALL expose internal GET of active ETAs for Python

The system SHALL provide `GET /voice/internal/api/predict/active-eta` that returns `{ "items": [...] }` for a `deviceNo` from Redis. When the selected rail key is missing or empty, the response MUST be an empty `items` list (not an error solely for emptiness). Field names MUST align with the App sync item schema (`rootEventId`, `leafEventId`, `historyId`, `title`, `startAt`, `expectEndAt`) so Python can match identifiers. The query MAY accept positive `wxId`. When `wxId` is present, the handler MUST 按该 wx 当前选用轨读取：选用为 Pro 且权益仍有效则读 Pro active-eta；否则 MUST 读基础轨。无 `wxId` MUST 读基础轨。选用为 Pro 时 MUST NOT 用基础 active-eta 回填空的 Pro 键。

系统 MUST 提供内部 GET 返回 `{ items }`；空键 MUST 返回空列表；字段与 App 同步对齐；带 `wxId` MUST 按该 wx 当前选用轨读取。

#### Scenario: Get returns stored items

- **WHEN** 基础轨 Redis 已有一条 ETA 且内部 GET 该 deviceNo 且未带 `wxId`
- **THEN** 响应 items MUST 包含对应 startAt/expectEndAt 与 rootEventId/leafEventId 字段

#### Scenario: Missing key empty list

- **WHEN** 所选轨 Redis 无该宝宝 active-eta 键
- **THEN** GET MUST 成功返回空 items 列表

#### Scenario: 选用 Pro 的 wx 读 Pro active-eta

- **WHEN** 内部 GET 带正 `wxId`，该 wx 已选用 Pro 且权益有效，Pro active-eta 已写入
- **THEN** 响应 items MUST 来自 Pro 轨

### Requirement: 预测临近推送 MUST 扇出到宝宝全部绑定用户

当预测临近叫醒到达后，系统 MUST 解析该 `deviceNo` 下全部绑定 `wxId`，并对每一用户尝试公共推送。对每个目标 wx，系统 MUST 用该 wx 当前选用轨选择基础或 Pro 待办作为叫醒对账与文案时刻来源；仅当该 wx 当前选用与本条延时消息所属轨一致，且该轨 Redis 的 `eventId`+`nextAt` 匹配时，才 MUST 向该 wx 发送。单个用户无有效 token 或发送失败 MUST NOT 阻止对其余用户的尝试；整体流程 MUST 仍按调度规格 Ack 消息。某 wx 在其自身轨上不匹配或选用与消息轨不一致时，MUST 跳过该 wx，MUST NOT 因此跳过其他绑定用户。一轨叫醒 MUST NOT 改写另一轨待办或占用另一轨去重/限流。

#### Scenario: 两名看护均收到尝试

- **WHEN** 某 `deviceNo` 绑定两个 `wxId` 且均有有效推送 token，且两名 wx 当前选用均与该条叫醒所属轨一致并对账通过
- **THEN** 系统 MUST 对两个 `wxId` 均发起可见推送调用

#### Scenario: 无 token 用户跳过

- **WHEN** 某绑定 `wxId` 没有可用推送 token
- **THEN** 系统 MUST 跳过该用户且 MUST 继续处理其他绑定用户

#### Scenario: 同机双轨扇出

- **WHEN** 同一宝宝绑定 wx A（当前选用 Pro 且权益有效）与 wx B（当前选用基础），Pro 轨叫醒到达
- **THEN** 对 A 的推送时刻 MUST 对账 Pro 待办
- **AND** 对 B MUST 跳过该条 Pro 叫醒
- **AND** B 的基础轨叫醒 MUST 仍对账基础待办

### Requirement: 消费叫醒时 MUST 以 Redis 校验为准且业务失败 MUST Ack

`voice-service` MUST 以 AMQP push consumer（`autoAck=false`）消费预测临近队列。处理单条 delivery 时 MUST 先按该消息所属轨读取对应 Redis 待办，再按每个目标 wx 的当前选用决定是否对该 wx 发送：若该 wx 当前选用不是该消息所属轨，MUST 跳过该 wx。对该 wx，若其选用轨 Redis 不存在匹配的 `eventId` 与相同 `nextAt`，MUST 跳过该 wx 的推送。整条 delivery 在所有目标处理完毕后 MUST Ack，除非进程崩溃。下列情况 MUST **Ack** 且 MUST NOT `Nack(requeue=true)`，MUST NOT 在消费路径再次 Publish 延时重试消息：载荷非法、该轨 Redis 对全部目标均不匹配、**进行中闸命中或进行中查询失败**、该轨推送去重命中、历史闸命中、列绑定用户失败、系统推送发送失败。进程崩溃导致未 Ack 时 broker 可重投；应用层 MUST 依赖按轨人维去重键限制重复可见推送（进行中闸跳过 MUST NOT 依赖去重键）。

#### Scenario: 列表已替换则旧消息作废

- **WHEN** 延时消息携带的 `nextAt` 与该消息所属轨 Redis 当前该 `eventId` 的 `nextAt` 不一致或不存在该事件
- **THEN** consumer MUST NOT 向选用该轨的 wx 发送系统推送，且 MUST Ack 该消息

#### Scenario: 推送失败不回队

- **WHEN** 校验通过但向厂商推送返回错误
- **THEN** consumer MUST 记录可观测日志、MUST Ack，且 MUST NOT Nack requeue，MUST NOT 再发布一条延时消息作为重试

### Requirement: 推送前 MUST 做五分钟去重与三十分钟历史闸

对同一目标 wx、同一选用轨与同一 `eventId`，在**进行中闸已通过**（无同类 `end_time=0` 记录且查询成功）之后，成功进入推送发送路径前 MUST 检查该 wx 在该轨上的推送去重状态：若五分钟内已对该 wx 在该轨推送过该 `eventId`，MUST 跳过该 wx 并继续处理其余绑定用户。去重键 MUST 按轨且按人维（例如 `(wxId, rail, eventId)`），MUST NOT 再以 `(deviceNo, eventId)` 或未带轨的 `(wxId, eventId)` 占位，以免一轨先到挡住另一轨。若该 wx 未去重命中，MUST 查询 history：该宝宝在过去 1800 秒内是否存在同类事件记录（`start_time` 落在窗口内）；若存在 MUST 跳过该宝宝该次可见推送并 Ack。当上报 `eventId` 为事件树一级根时，历史查询 MUST 包含该根及其后代叶子 `eventId` 集合（经 device 事件目录解析），MUST NOT 仅用根 id 查询导致漏判。通过闸后 MUST 为该 wx 在该轨写入五分钟去重标记。进行中闸命中或进行中查询失败时 MUST NOT 适用本要求的去重占位（见「推送前 MUST 抑制同类进行中事件」）。历史闸与进行中闸按宝宝事实判定，MUST 对两轨同时生效。

#### Scenario: 用户已记录喂养则不推

- **WHEN** 某轨 Redis 仍匹配某喂养类预测节点，但 history 在近 30 分钟内已有对应叶子事件
- **THEN** 系统 MUST NOT 发送该节点的临近推送

#### Scenario: 五分钟内不重复推同一事件

- **WHEN** 同一 `wxId` 在同一轨对同一 `eventId` 在五分钟内第二次通过该轨 Redis 匹配进入推送逻辑（且进行中闸已通过）
- **THEN** 系统 MUST 跳过对该 wx 的第二次可见推送

#### Scenario: 一轨去重不得挡住另一 wx

- **WHEN** wx A 刚收到某 `eventId` 的基础轨临近推送，随后同宝宝 wx B 的 Pro 轨同一 `eventId` 叫醒到达且 B 选用 Pro
- **THEN** 系统 MUST NOT 仅因 A 已推送就跳过对 B 的 Pro 轨发送
- **AND** B 仍 MUST 受其自身 Pro 轨五分钟去重约束

#### Scenario: 同 wx 基础去重不挡 Pro 补发

- **WHEN** 某 wx 五分钟内刚收到某 `eventId` 的基础轨临近推送，随后显式切到 Pro 且该 Pro 项已进入提前窗
- **THEN** 系统 MUST 允许对该 wx 再发这一轮 Pro 临近提醒
- **AND** MUST NOT 仅因基础轨去重键命中而跳过该次 Pro 补发

### Requirement: Imminent fire MUST apply user one-per-minute gate before send

After existing Redis match, in-progress, per-rail per-event dedup, and recent-history gates have been evaluated for an Imminent fire, and before a successful user-visible or Live Activity Imminent fanout, the twin Go service MUST apply a per-user per-rail rolling 60-second first-wins gate. A user who fails that rail’s gate MUST NOT receive that fire’s Imminent push on that rail and MUST Ack the delivery without treating it as a requeueable failure. 一轨占用的 1 分钟闸 MUST NOT 阻止同一 wx 在另一轨上的 Imminent 发送。Timing Live Activity MUST NOT consume or be blocked by this gate.

#### Scenario: Rate limit after other gates

- **WHEN** 某开火已通过 Redis 匹配与进行中/去重/近史闸，但该用户在该轨 60 秒内已成功扇出过 Imminent
- **THEN** Go MUST NOT 再向该用户发送本次该轨 Imminent，MUST Ack

#### Scenario: 基础轨限流不挡 Pro 轨

- **WHEN** 某 wx 在基础轨 60 秒内已成功扇出 Imminent，随后切到 Pro 且 Pro 补发已通过其它闸
- **THEN** Go MUST 仍允许向该 wx 发送该次 Pro Imminent

### Requirement: History mutation MUST invalidate imminent pending Redis before Live Activity Refresh

When history create, update, or delete for a device succeeds, the twin Go service MUST delete (or empty) that device’s **basic** Redis imminent pending authority key and that device’s **Pro** imminent pending authority key as a post-commit side effect. The system MUST NOT invoke Live Activity Refresh as a side effect of that CUD. Subsequent delayed fire consumers MUST continue to treat a missing or empty pending list as no-match for the corresponding rail (MUST NOT push ordinary `predict_imminent` solely because an old delayed message arrived). Flutter 基础 PUT MUST NOT 写入 Pro 键。若随后 prediction 推理成功，Go MUST 重写 Pro 待办，并 MUST 触发 Live Activity Refresh，使当前选用为 Pro 的 wx 投影到新的 Pro 待办。

#### Scenario: Pending key gone after history write

- **WHEN** 某 deviceNo 在基础 Redis 与 Pro Redis 仍有非空 imminent pending，随后 history 对该宝宝写入成功
- **THEN** 该 deviceNo 的基础与 Pro imminent pending Redis 键 MUST 被删除或等价清空
- **AND** 之后到达的、仅对账旧 pending 的延时消息 MUST NOT 因旧列表再发普通预测推送

#### Scenario: Invalidate happens before Refresh

- **WHEN** history write succeeds
- **THEN** 基础与 Pro imminent pending MUST 已被删除或等价清空
- **AND** the system MUST NOT Refresh Live Activity solely due to that CUD
- **AND** a later pending PUT, Pro 待办重写、选用切换或 MQ fire Refresh MUST observe the post-CUD pending rather than the pre-CUD list

### Requirement: History mutation MUST invalidate imminent pending Redis

When history create, update, or delete for a device succeeds, the twin Go service MUST delete (or empty) that device’s basic Redis imminent pending authority key and Pro imminent pending authority key as part of the same post-commit side effects. Subsequent delayed fire consumers MUST continue to treat a missing or empty pending list as no-match for that rail (MUST NOT push solely because an old delayed message arrived). This invalidation MUST NOT require a `PUT`. CUD MUST NOT Refresh Live Activity.

#### Scenario: Pending key gone after history write

- **WHEN** 某 deviceNo 在基础或 Pro Redis 仍有非空 imminent pending，随后 history 对该宝宝写入成功
- **THEN** 该 deviceNo 的基础与 Pro imminent pending Redis 键 MUST 被删除或等价清空
- **AND** 之后到达的、仅对账旧 pending 的延时消息 MUST NOT 因旧列表再推 Imminent

#### Scenario: Pending PUT still authoritative for new schedules

- **WHEN** history 已清空基础 pending 后客户端再次 `PUT …/predict/imminent/pending` 写入新列表
- **THEN** Go MUST 按既有整表替换与延时投递规则接受新日程
- **AND** MUST NOT 因该 PUT 执行 Imminent 全员清屏（清屏挂 history）

### Requirement: History CUD MUST delete imminent pending then Refresh Live Activity

On successful history create, update, or delete (including close-by-endTime side paths) for a device, the system MUST delete (or empty) that device’s basic Redis imminent pending authority key and Pro imminent pending authority key. The system MUST NOT invoke Live Activity Refresh or fan out Live Activity as a side effect of that history mutation. Pro 待办在随后推理成功后由 Go 重写时，MUST 触发 Live Activity Refresh，并按各 wx 当前选用轨投影。Delayed MQ consumers MUST continue to treat missing/empty pending as no-match for ordinary predict push. MUST NOT fan out dedicated Imminent-only end clear or per-history.

#### Scenario: CUD clears pending without LA Refresh

- **WHEN** history write succeeds while Redis pending was non-empty
- **THEN** 基础与 Pro pending MUST 被清空
- **AND** the system MUST NOT Refresh or fan out Live Activity solely due to that CUD

#### Scenario: Create does not project timing-only LA

- **WHEN** history create opens a timing row and pending is cleared in the same CUD side effect
- **THEN** the system MUST NOT Refresh Live Activity from that CUD
- **AND** Live Activity projection MUST wait for a later predict pending PUT、Pro 待办重写、选用切换 and/or MQ fire Refresh

### Requirement: System SHALL expose a single Refresh that projects open history and imminent pending into one Live Activity

The twin Go **history-service** MUST provide a shared Refresh operation (name MAY be `RefreshBabyLiveActivity`) keyed by `deviceNo`. For each bound wx, predict candidates MUST be loaded from that wx’s 当前选用轨：选用为 Pro 且权益仍有效 → Pro imminent Redis；否则 → basic imminent Redis。进行中 `expectEndAt` MUST 同样按该 wx 选用轨的 active-eta 合并。Voice MUST invoke this Refresh only via `clients/history` (or an equivalent history internal HTTP contract). MUST NOT implement a second divergent assemble path in voice. MUST NOT import `services/voice` from history. CUD MUST NOT 触发本 Refresh。基础 pending PUT、Pro 待办重写、显式选用切换与 MQ 到点 MUST 触发本 Refresh。history-service MUST 提供按 `deviceNo` 的统一 Refresh，并按 wx 选用轨投影。当前选用为 Pro 的 wx MUST NOT 读取基础 pending 或基础 active-eta 作为预测段或 `expectEndAt` 来源。

#### Scenario: Refresh builds from both sources

- **WHEN** Refresh runs for a basic-rail wx on a device that has two pending predict items and one open history
- **THEN** the Live Activity ContentState `items` MUST include those predict items and that open history item

#### Scenario: Voice calls history contract

- **WHEN** voice needs to refresh Live Activity after pending sync or MQ fire
- **THEN** voice MUST call the history Refresh contract and MUST NOT import history business packages

#### Scenario: 同机两 wx 投影不同轨

- **WHEN** 同一 `deviceNo` 上 wx A 当前选用 Pro 且权益有效、wx B 当前选用基础，两轨 pending 的 soonest `nextAt` 不同
- **THEN** 发给 A 的 ContentState 预测段 MUST 来自 Pro 轨
- **AND** 发给 B 的 MUST 来自基础轨

#### Scenario: 进行中 expectEndAt 跟选用轨

- **WHEN** wx A 选用 Pro，Pro active-eta 与基础 active-eta 对同一进行中 `historyId` 给出不同 `expectEndAt`，随后因 PUT、Pro 写入、切换或 MQ 触发 Refresh
- **THEN** 发给 A 的 Timing ContentState `expectEndAt` MUST 来自 Pro active-eta

### Requirement: Live Activity ContentState SHALL be an ordered items list

ContentState MUST carry an `items` array (name MAY be `items`). For each target wx, Predict candidates MUST be taken from that wx 当前选用轨的 Redis imminent pending and MUST include only items that satisfy the lead window: `nextAt - leadSeconds ≤ now`, where `leadSeconds` MUST use the same configuration source and default as ordinary predict imminent push (`VOICE_PREDICT_IMMINENT_LEAD_SECONDS`, default 300 seconds). Pending items outside that window MUST NOT appear in `items` (they MAY remain in Redis for scheduling). 当前选用为 Pro 的 wx MUST NOT 读取基础 pending 作为预测段来源。Pro 待办为空时，该 wx 的预测段 MUST 为空或未就绪，MUST NOT 回填基础轨预测项。

#### Scenario: Sort order within selected set

- **WHEN** lead-window pending has nextAt=100 and nextAt=50, and two open histories with startTime=10 and startTime=20, and the selected set includes all four under the cap
- **THEN** items MUST order predict(50), predict(100), timing(20), timing(10)

#### Scenario: Past nextAt still included while in pending

- **WHEN** 所选轨 pending 仍含 `nextAt` 已过期的项（因而落入 lead window）
- **THEN** Refresh MUST still include that item until 该轨权威列表被替换或清空（MUST NOT drop solely because nextAt ≤ now）

#### Scenario: Far pending excluded from Live Activity

- **WHEN** 所选轨 pending 含 `nextAt - leadSeconds > now` 的项
- **THEN** Refresh MUST NOT include that item in `items`
- **AND** the item MAY remain in Redis pending for ordinary MQ scheduling

#### Scenario: Cap prefers in-progress over predict

- **WHEN** there are 2 open histories and 4 lead-window predict items
- **THEN** items MUST contain exactly 3 entries: the 2 timing items and the single soonest predict item
- **AND** emitted order MUST be that one predict, then the two timings (`startTime` desc)

#### Scenario: Three open histories fill the cap

- **WHEN** there are 3 or more open histories and any number of lead-window predicts
- **THEN** items MUST contain at most 3 timing items and MUST NOT include predict items

### Requirement: Active-eta sync SHALL update Timing Live Activity expectEndAt when historyId is known

After a successful full-replace write of **basic** active-eta Redis state for a device, for each cleaned item that has a parseable positive `historyId` and `expectEndAt` > 0, the server MUST fan out a Timing Live Activity **update** to bound users of that device whose **current selected rail is basic**, with `activityId` equal to `timing:{deviceNo}:{historyId}` and ContentState including `expectEndAt` (unix seconds). 当前选用为 Pro 且权益仍有效的 wx MUST NOT 因该次基础 ETA 同步被写成基础 `expectEndAt`。Pro active-eta 由 Go 权威写入后 MUST 触发 Refresh，使选用 Pro 的 wx 按 Pro `expectEndAt` 投影。This path MUST NOT publish delayed MQ messages.

#### Scenario: ETA sync updates Timing ContentState

- **WHEN** `PUT .../active-eta/pending` 成功写入含 `historyId=42`、`expectEndAt=1730000000` 的条目，且目标 wx 当前选用为基础
- **THEN** 服务端 MUST 对该 wx 的 activityId `timing:{deviceNo}:42` 扇出 Timing update
- **AND** ContentState MUST 含 `expectEndAt=1730000000`
- **AND** MUST NOT 因此 PublishDelayed 或发普通 predict alert

#### Scenario: 选用 Pro 的 wx 不被基础 ETA 覆盖

- **WHEN** 基础 active-eta PUT 成功，wx A 当前选用 Pro 且权益有效，Pro 与基础 `expectEndAt` 不同
- **THEN** 该次基础 PUT 的 Timing update MUST NOT 把 A 的锁屏 `expectEndAt` 写成基础值

#### Scenario: Clear ETA does not end Timing

- **WHEN** active-eta 同步以空列表清空 Redis
- **THEN** MUST NOT 要求仅因此 end 所有 Timing Live Activity

#### Scenario: Bad historyId skips LA only

- **WHEN** 某条 ETA 的 `historyId` 无法解析为正整数
- **THEN** 该条 MUST 跳过 LA update
- **AND** 其余合法条目与 Redis 写入成功语义 MUST 不受影响

### Requirement: 预测 imminent 推送 MUST NOT 依赖功能开通或 VIP

向绑定用户发送普通可见 `predict_imminent` 推送时，系统 MUST NOT 把 `predict_capability_basic`、`predict_capability_pro` 或 isVip 作为**发送资格**前提。系统 MAY 读取该 wx 的当前选用记录，并在选用为 Pro 时复核 Pro 权益是否仍有效，以便选择基础或 Pro 待办作为数据源；该读取 MUST NOT 改变未开通用户仍可接收 imminent 的既有规则。既有非商业门禁（pending、按轨去重、历史窗口、按轨限流等）MAY 继续生效。

#### Scenario: 未开通非 VIP 仍可收 imminent

- **WHEN** 目标 wx 无 Pro/基础版权益且非 VIP，imminent 触发且其它既有门禁通过
- **THEN** 系统 MUST 允许向该 wx 发送可见 imminent 推送
- **AND** 该推送 MUST 对账基础轨待办

### Requirement: 统一 Live Activity 预测段 MUST NOT 因未开通而剥离

`RefreshBabyLiveActivity`（或等价统一投影）在扇出 upsert 时 MUST NOT 因缺少预测能力开通或 VIP 而过滤 `kind=imminent` 项。未选用 Pro 的 wx MUST 继续投影基础轨 imminent。空投影时 end/清屏行为 MUST 保持。系统 MUST NOT 调用已删除的预测能力 access 合成作为扇出前提。

#### Scenario: 未开通用户仍可投影 imminent 段

- **WHEN** 无 Pro 权益且非 VIP 的用户设备有进窗预测 pending，触发统一 Refresh
- **THEN** ContentState 仍可含 imminent 项并 upsert（在开关开启等既有条件下）
- **AND** 该投影 MUST 来自基础轨

## ADDED Requirements

### Requirement: Pro 轨 Redis MUST 与基础轨隔离

系统 MUST 为 Pro imminent 与 Pro active-eta 使用独立于基础轨的 Redis 键。Flutter 对基础 `PUT /device/api/predict/imminent/pending` 与 `PUT /device/api/predict/active-eta/pending` MUST 只写基础键。Pro 键 MUST 仅由 Go 在 prediction 推理成功后权威写入。MUST NOT 用 TTL 作为 Pro 待办的主清理手段。基础轨读写路径 MUST NOT 改写 Pro 键；Pro 读写路径 MUST NOT 改写基础键。

#### Scenario: 基础 PUT 不覆盖 Pro

- **WHEN** 客户端成功 PUT 基础 imminent 列表
- **THEN** Pro imminent 键内容 MUST 保持不变

#### Scenario: Go 写入 Pro 待办

- **WHEN** prediction 推理成功且 Go 提交 Pro 全量待办
- **THEN** Pro imminent Redis MUST 被整表替换为该次结果
- **AND** 基础 imminent 键 MUST 保持不变

### Requirement: 基础轨与 Pro 轨业务 MUST 解耦且仅共享历史事实

基础轨与 Pro 轨 MUST 各自维护待办、延时叫醒、去重、1 分钟限流与锁屏预测投影输入。一轨写入、消费或限流 MUST NOT 改写或占用另一轨对应能力。两轨 MUST 共享同一宝宝的喂养历史、进行中记录、近 30 分钟同类历史与预约约定时刻。系统 MUST NOT 为两轨新增独立 Go 微服务进程；解耦 MUST 在既有 voice、history、push 进程内按轨分开实现。

#### Scenario: Pro 推理失败不影响基础叫醒

- **WHEN** CUD 已作废双轨 imminent，基础 PUT 已写回基础待办，随后 Pro 推理失败
- **THEN** 选用基础的 wx MUST 仍可按基础待办收到临近提醒
- **AND** 选用 Pro 的 wx MUST NOT 被回填基础时刻

#### Scenario: 进行中事实两轨同时抑制

- **WHEN** 宝宝存在某根事件进行中记录，基础轨与 Pro 轨均有该根待办到达叫醒点
- **THEN** 两轨对该根的可见临近提醒 MUST 均被抑制

### Requirement: App MUST 能显式声明预测轨选用并由服务端持久化

系统 MUST 提供已登录 App API 供客户端声明当前预测轨选用（路径以实现登记为准，例如 `PUT /device/api/predict/rail`），取值 MUST 为 `basic` 或 `pro`。当取值为 `pro` 时，该登录 wx MUST 持有时间有效的 `predict_capability_pro`，否则系统 MUST 拒绝该次选用写入，且 MUST NOT 改写已存选用。校验通过后，系统 MUST 将该 wx 的当前选用持久化。无记录时当前选用 MUST 默认为 `basic`。普通业务请求未声明选用 MUST NOT 改写已存选用。有 Pro 权益 MUST NOT 自动把当前选用写成 `pro`。推送、Live Activity Refresh 与内部 GET MUST 读取该持久化选用；Pro 已失效时 MUST 按基础轨处理。该接口 MUST 计入 usage。

#### Scenario: 默认基础且无申报不改选用

- **WHEN** 某 wx 从未显式选用，随后一次已登录业务请求未声明选用
- **THEN** 该 wx 当前选用 MUST 仍视为 `basic`
- **AND** MUST NOT 因持有 Pro 权益而改写为 `pro`

#### Scenario: 无权益拒绝选用 Pro

- **WHEN** 无有效 Pro 的登录用户请求把选用设为 `pro`
- **THEN** 系统 MUST 拒绝写入 Pro 选用
- **AND** 已存选用 MUST 保持不变

#### Scenario: 显式切回基础

- **WHEN** 已选用 Pro 的用户成功把选用设为 `basic`
- **THEN** 系统 MUST 把该 wx 当前选用持久化为 `basic`
- **AND** 后续推送与 LA MUST 使用基础轨

### Requirement: 显式切换被接受后 MUST 立刻改读新轨并补发进窗提醒

当某 wx 的选用被服务端接受并发生变化后，系统 MUST 立即按新轨 Refresh 该 wx 的 Live Activity，后续临近提醒 MUST 对账新轨待办。若新轨待办中存在已进入提前窗（`nextAt - leadSeconds ≤ now`）的项，系统 MUST 当场对该 wx 按新轨走与到点叫醒相同的发送路径补发这一轮临近提醒。补发 MUST 仍遵守进行中闸、30 分钟历史闸、空 title、无 token 与该新轨自身的去重和 1 分钟闸。补发 MUST NOT 向同宝宝其他 wx 发送。新轨待办为空时 MUST NOT 用另一轨时刻补发。

#### Scenario: 切到 Pro 后锁屏立刻换轨

- **WHEN** 有效 Pro 用户显式切到 Pro 且服务端接受，Pro 待办已写入且 soonest `nextAt` 与基础轨不同
- **THEN** 该 wx 的 Live Activity 预测段 MUST 立即改为 Pro 轨内容
- **AND** 同宝宝仍选用基础的 wx 锁屏 MUST 保持基础轨

#### Scenario: 进窗 Pro 项当场补发

- **WHEN** 切换到 Pro 被接受时，某 Pro 待办项已满足 `nextAt - leadSeconds ≤ now`，且该 wx 在 Pro 轨上尚未因该 `eventId` 去重
- **THEN** 系统 MUST 当场对该 wx 发送这一轮 Pro 临近提醒
- **AND** iOS MUST 走 Live Activity 而非普通 `predict_imminent` alert

#### Scenario: 切回基础同样立刻换轨

- **WHEN** 已选用 Pro 的用户显式切回基础且服务端接受，基础待办已写入
- **THEN** 该 wx 的 Live Activity 与后续临近提醒 MUST 立即改读基础轨
- **AND** 若基础项已进入提前窗，MUST 按基础轨补发规则处理

### Requirement: 当前选用为 Pro 的 wx MUST 能读取 Pro 快照与告警

系统 MUST 提供已登录 App API `GET /device/api/predict/pro/snapshot`（路径以实现登记为准），按当前 `deviceNo` 与登录 `wxId` 返回 Pro 预测快照（事件级 `nextAt` 等）与结构化 `alerts`。仅当该 wx 当前选用为 Pro 且 Pro 权益仍有效时 MUST 返回上述正文。当该 wx 无有效 Pro，或当前选用不是 Pro 时 MUST 拒绝或返回未选用，MUST NOT 把 Pro 快照发给无权益或未选用 Pro 的账号。计入 usage 的规则与同类 App 读接口一致。

#### Scenario: 选用 Pro 的用户拉到快照

- **WHEN** 有效 Pro 且当前选用为 Pro 的用户请求当前宝宝 Pro 快照
- **THEN** 响应 MUST 含 Pro 轨事件预测
- **AND** MUST 含 `alerts` 数组（可为空）

#### Scenario: 已开通但未选用 Pro 不返回快照正文

- **WHEN** 用户持有有效 Pro，但当前选用为基础
- **THEN** 系统 MUST NOT 返回 Pro 轨预测正文作为展示轨数据

#### Scenario: 非 Pro 拒绝快照

- **WHEN** 无有效 Pro 的登录用户请求 Pro 快照
- **THEN** 系统 MUST NOT 返回 Pro 轨预测正文

### Requirement: Pro 到期后该 wx MUST 回退基础轨

当某 wx 的 `predict_capability_pro` 过期或被收回后，该 wx 的推送、Live Activity、内部 GET 与 Pro 快照 MUST 立即按基础轨处理，已存 Pro 选用 MUST 失效。同宝宝其他仍选用 Pro 且权益有效的 wx MUST 不受影响。宝宝模型文件 MAY 保留。回退后 MUST Refresh 该 wx 锁屏，并按基础轨对已进窗项执行与切换相同的补发规则。

#### Scenario: 试用到期回退

- **WHEN** wx A 的 Pro 试用到期且无续期，wx B 仍有效 Pro 且当前选用为 Pro
- **THEN** A 的后续临近提醒 MUST 使用基础轨
- **AND** B MUST 继续使用 Pro 轨

### Requirement: 开通 Pro 后 SHALL 触发该宝宝首训

当某 wx 新获得有效 Pro，且该宝宝尚无可用模型、最近非预约历史不少于 30 条时，系统 MUST 调用 prediction 按当时最近 30 条非预约立即首训并写入 Pro 待办。历史不足时 MUST 保持 Pro 轨未就绪，MUST NOT 把基础亲和结果写入 Pro 键冒充模型输出。开通成功 MUST NOT 自动把该 wx 当前选用改为 Pro。首训成功写入 Pro 待办后 MUST 投递 Pro 延时叫醒；因该 wx 尚未选用 Pro，MUST NOT 仅因此向其发送 Pro 临近提醒。

#### Scenario: 开通触发首训

- **WHEN** 宝宝最近非预约历史不少于 30 条，且首个 wx 开通 Pro 成功
- **THEN** 系统 MUST 请求 prediction 按当时最近 30 条非预约首训
- **AND** 成功后 MUST 写入 Pro imminent 待办
- **AND** 该 wx 当前选用 MUST 仍为基础轨，直到用户显式选用 Pro

#### Scenario: 不足 30 条不开通也不首训

- **WHEN** 最近非预约历史少于 30 条
- **THEN** 系统 MUST 拒绝 Pro 开通
- **AND** MUST NOT 为该宝宝启动首训

### Requirement: Pro 延时叫醒 MUST 按 Pro 待办投递

Go 权威写入 Pro imminent 后，系统 MUST 按与基础轨相同的 leadSeconds 与延时上限规则为 Pro 待办投递延时消息。消费时 MUST 以 Pro Redis 校验 `eventId`+`nextAt`，并且只向当前选用为 Pro 且权益仍有效的目标 wx 发送。基础轨 MQ 与 Pro 轨 MQ MUST 可区分，避免互相误发。Pro 写入成功后 MUST Refresh Live Activity。

#### Scenario: Pro 写入后入队

- **WHEN** Pro 待办成功写入且某事件 `nextAt` 在可调度窗内
- **THEN** 系统 MUST 为该 Pro 事件投递延时叫醒
- **AND** 消费时 MUST 对账 Pro 键而非基础键

### Requirement: 预约事件 MUST NOT 进入 Pro 间隔模型

疫苗等 `isAppointment=true` 的根事件 MUST 继续走既有 `appointment/next` 约定逻辑。系统 MUST NOT 用 Pro 间隔模型改写预约 `nextAt`。Pro 推理 MUST NOT 把预约事件当作间隔预测样本或间隔输出。Go 写入 Pro 待办时 MUST 把当前有效的预约约定 `nextAt` 并入 Pro imminent，使选用 Pro 的 wx 仍能按约定时刻获得提醒与锁屏投影。基础轨继续由客户端 PUT 带上预约项。

#### Scenario: 选用 Pro 仍读预约约定

- **WHEN** 当前选用为 Pro 的用户查看某疫苗根的下次时刻，且该根存在预约约定
- **THEN** 展示与提醒所用 `nextAt` MUST 来自既有预约下次约定
- **AND** MUST NOT 使用 Pro 间隔模型输出替换该约定时刻

#### Scenario: Pro 待办含预约约定项

- **WHEN** 某预约根存在 `nextAt=T>0`，Go 成功重写该宝宝 Pro imminent
- **THEN** Pro 待办 MUST 含该根且 `nextAt` 为 T
- **AND** 选用 Pro 的 wx 到点 MUST 能按该约定时刻对账提醒

### Requirement: Pro 训练与推理 SHALL 围绕最近 30 条非预约

Pro 间隔模型的训练与推理 MUST 使用该宝宝按发生时刻新到旧、去掉预约后的最近 30 条非预约历史；该 30 条 MUST 跨事件合计。系统 MUST NOT 把更早的非预约记录或预约记录纳入该次训练或推理样本。每次历史 CUD 后的推理 MUST 使用当时最新的最近 30 条。距上次成功训练又新增满 30 条非预约时，系统 MUST 触发后台静默重训；重训 MUST NOT 阻塞 history 写入、本次推理、临近提醒或 Live Activity。修改或删除 MUST 仍立即按当时最近 30 条推理，但 MUST NOT 计入「新增 30 条」。重训成功后 MUST NOT 仅因重训完成而再次重写 Pro 待办。

#### Scenario: 推理只用最近 30 条非预约

- **WHEN** 宝宝非预约历史多于 30 条，且存在更早的非预约记录与预约记录
- **THEN** 该次 Pro 推理样本 MUST 仅为按发生时刻最新的 30 条非预约
- **AND** MUST NOT 包含更早非预约记录或任何预约记录

#### Scenario: 满 30 条新增先推理再静默重训

- **WHEN** 已有模型，某次新增非预约记录后距上次成功训练新增达到 30 条
- **THEN** 系统 MUST 立即按当时最近 30 条非预约为该次推理写出 Pro 待办
- **AND** 后台重训 MUST NOT 阻塞该次推理或日常记录写入
- **AND** 重训成功后 MUST NOT 仅因此再次重写 Pro 待办
