# Spec Delta

## MODIFIED Requirements

### Requirement: 总览机器学习状态 SHALL 透传进度健康与中文说明

设备预测总览中的机器学习状态 MUST 来自 prediction 只读查询，MUST NOT 调用 train 或 infer。MUST 透传门槛进度、学习健康与中文 `message`。状态 MUST 仍能区分已完成、未完成与查询失败。缺新字段时 MUST 仍能判断完成态。查询失败时 MUST 仍返回两轨结果，并将训练态标为不可达且给出中文说明。总览中的 Pro 预测、预警与进行中 ETA MUST 读取展示快照；推送键为空但展示快照仍有上一份时，MUST 仍返回该上一份，MUST NOT 把更新中或失败中的上一份说成暂无。总览 MUST 同时返回展示态（就绪 / 更新中 / 训练中 / 重训中 / 失败 / 未完成）。

#### Scenario: 透传未完成进度与中文

- **WHEN** prediction 只读状态返回未完成、门槛 18/30 与中文说明
- **THEN** 总览机器学习对象 MUST 含未完成、该进度与该中文说明

#### Scenario: 旧状态仍可判断完成

- **WHEN** prediction 只读状态仅含 `trained=true`
- **THEN** 总览 MUST 仍标为已完成

#### Scenario: 不可达仍返回两轨

- **WHEN** 只读状态查询失败
- **THEN** 总览 MUST 将训练态标为不可达并给出中文说明
- **AND** MUST 仍返回已加载的基础预测与 Pro 展示快照

#### Scenario: 更新中仍返回上一份 Pro 数字

- **WHEN** CUD 已作废 Pro 推送键，展示快照仍有上一份，展示态为更新中
- **THEN** 总览 Pro 预测 MUST 仍含该上一份事件
- **AND** MUST 标明更新中
- **AND** MUST NOT 用基础轨回填 Pro 区

## ADDED Requirements

### Requirement: Pro 展示快照 MUST 与推送权威键分离

系统 MUST 为 Pro 页面、Hub 与锁屏展示维护独立于 Pro 推送待办 / Pro active-eta 的展示快照。推送、延时叫醒与 MQ 对账 MUST 只读 Pro 推送权威键。App 快照、Hub 总览与选用 Pro 的锁屏预测投影在展示更新中或失败时 MUST 读展示快照。CUD MUST 作废推送权威键且 MUST 保留展示快照。infer 成功 MUST 同时重写推送权威键与展示快照。系统 MUST NOT 用 TTL 作为展示快照的主清理手段。基础轨 MUST NOT 读写该展示快照。CUD 作废推送键后 MUST NOT 删除展示快照。

#### Scenario: CUD 作废推送键但保留展示

- **WHEN** 宝宝 Pro 推送待办与展示快照均非空，随后 history CUD 成功
- **THEN** Pro 推送待办 MUST 被删除或等价清空
- **AND** 展示快照 MUST 仍含 CUD 前的预测数字

#### Scenario: 推送对账不读展示快照

- **WHEN** Pro 推送待办已空、展示快照仍有上一份，旧 Pro 延时消息到达
- **THEN** 系统 MUST NOT 因展示快照再发 Pro 临近提醒

### Requirement: 选用 Pro 的预测页 MUST 先拉快照再经 SSE 更新

当前选用为 Pro 且权益有效的 App 在预测页刷新时，MUST 主动 GET 一次 Pro 快照。此后数字、预警、ETA 与机器学习展示态的更新 MUST 经 Go 转发的 App SSE 送达，MUST NOT 要求 App 直连 Python。SSE 连接建立后，若服务端展示态或数字已变化，MUST 能推送最新展示快照。Python 训练与推理端口 MUST NOT 对 App 暴露。

#### Scenario: 刷新先 GET 再听 SSE

- **WHEN** 选用 Pro 的用户刷新预测页
- **THEN** 客户端 MUST 先 GET Pro 快照展示当前数字与状态
- **AND** 随后 MUST 经 App SSE 接收后续更新

#### Scenario: 首训完成后 SSE 补数字

- **WHEN** 选用 Pro 的页面已打开且展示为空，随后服务端首训并 infer 成功
- **THEN** App SSE MUST 推送含新数字的展示快照与就绪态

### Requirement: Pro 快照 MUST 读取展示快照并返回训练态

`GET /device/api/predict/pro/snapshot` 在该 wx 当前选用为 Pro 且权益有效时，MUST 返回展示快照中的桶级事件、预警与 Pro `activeEtas`，以及机器学习展示态与中文说明。非合并子项 MUST 含 `eventId`/`nextAt`/`title`/可选 `parentEventName` 与已存 expect；合并根项 MUST NOT 带 expect。未选用 Pro 或无有效权益时 MUST NOT 返回该正文。更新中或失败时 MUST 仍可返回上一份桶级数字。MUST NOT 在推送键暂时为空时把有上一份的展示说成暂无。

#### Scenario: 选用 Pro 的用户拉到快照

- **WHEN** 有效 Pro 且当前选用为 Pro 的用户请求当前宝宝 Pro 快照
- **THEN** 响应 MUST 含 Pro 轨事件预测
- **AND** MUST 含 `alerts` 数组（可为空）
- **AND** MUST 含机器学习展示态与中文说明

#### Scenario: 非合并快照含子项 expect

- **WHEN** 选用 Pro 的用户拉取快照，展示快照含叶子 A 的 amount expect
- **THEN** 快照 events MUST 含 A 及其 expect 字段

#### Scenario: 快照含进行中 Pro ETA

- **WHEN** 选用 Pro 且展示快照已写入 Pro active-eta
- **THEN** 快照 MUST 含对应 `activeEtas`

#### Scenario: 已开通但未选用 Pro 不返回快照正文

- **WHEN** 用户持有有效 Pro，但当前选用为基础
- **THEN** 系统 MUST NOT 返回 Pro 轨预测正文作为展示轨数据

#### Scenario: 更新中快照仍含上一份数字

- **WHEN** 选用 Pro 的用户在 CUD 重算尚未完成时 GET 快照，展示快照仍有上一份
- **THEN** 响应 MUST 仍含该上一份事件
- **AND** 展示态 MUST 为更新中
- **AND** MUST 带中文说明

### Requirement: 切到 Pro 且结果为空时 PUT MUST 先返回并异步补 infer

切到 Pro 且 Pro 展示快照与推送待办均为空时，系统 MUST 在持久化选用后立即返回 `PUT` 成功。系统 MUST 异步启动首训（若尚无可用模型）或 infer。该次 `PUT` MUST NOT 等待模型完成。当时 Pro 待办为空时 MUST NOT 用基础轨时刻补发。完成后 MUST 写入推送键与展示快照，MUST Refresh 该 wx 锁屏，并对已进窗 Pro 项按既有切轨补发规则补发，同时经 SSE 通知。历史不足或模型不可用时 MUST 经 SSE 给出未完成或失败中文说明。

#### Scenario: 空 Redis 切 Pro 立即成功

- **WHEN** 有效 Pro 用户 PUT 选用为 Pro，当时展示与推送均为空
- **THEN** 响应 MUST 立即成功
- **AND** 服务端 MUST 已接受异步补 infer 或首训
- **AND** MUST NOT 阻塞等待 prediction 首训或 infer
- **AND** MUST NOT 用基础轨时刻补发

#### Scenario: 补 infer 成功后 SSE 补数字

- **WHEN** 上述 PUT 已返回，随后 infer 成功
- **THEN** 系统 MUST 写入 Pro 展示快照与推送待办
- **AND** 已连接的 App SSE MUST 收到新数字

#### Scenario: 异步 infer 成功后再补发进窗

- **WHEN** 切到 Pro 的 `PUT` 已返回，随后服务端 infer 成功并写入含已进窗项的 Pro 待办
- **THEN** 系统 MUST Refresh 该 wx 锁屏为 Pro 轨
- **AND** MUST 对该 wx 按 Pro 轨补发规则处理已进窗项

### Requirement: Pro 快照与 SSE MUST 携带机器学习展示态

Pro 快照与 App / Hub SSE MUST 携带展示态，取值 MUST 能区分：训练中、重训中、更新中、就绪、失败、未完成。每种非就绪态 MUST 附带给用户或运维看的中文说明。未完成 MUST 能带门槛进度。系统 MUST NOT 只下发 `no_model` 一类机器码作为唯一说明。已开通但未选用 Pro 的账号 MUST NOT 收到该展示态。

#### Scenario: 训练中带中文说明

- **WHEN** 宝宝正在首训且选用 Pro 的用户 GET 快照
- **THEN** 展示态 MUST 为训练中
- **AND** MUST 含中文说明

#### Scenario: 失败带中文说明

- **WHEN** 最近一次 infer 失败
- **THEN** 展示态 MUST 为失败
- **AND** MUST 含中文说明

### Requirement: infer 失败后展示 MUST 保留上一份直至下次成功

infer 失败后，App 快照、Hub 总览与选用 Pro 的锁屏 MUST 继续展示上一份展示快照，并标明失败与中文说明。Pro 推送待办与 Pro active-eta 推送键 MUST 保持空或缺失，MUST NOT 用上一份展示数字恢复推送权威，MUST NOT 用基础轨回填。下一次 infer 成功 MUST 用新结果覆盖展示快照并恢复推送键。无上一份可展示时 MUST 显示空结果与失败或未完成说明。「短暂」在本能力中表示：上一份仅作为失败或更新中的展示，MUST NOT 被当作新的推理成功。

#### Scenario: CUD 后 infer 失败仍显示上一份

- **WHEN** CUD 前展示快照非空，随后 infer 失败
- **THEN** 选用 Pro 的用户 GET 快照 MUST 仍看到上一份数字
- **AND** 展示态 MUST 为失败
- **AND** Pro 推送待办 MUST 保持空或缺失

#### Scenario: 失败不恢复旧 nextAt 推送

- **WHEN** infer 失败且展示仍显示上一份
- **THEN** 系统 MUST NOT 为该上一份 `nextAt` 重新投递 Pro 延时叫醒

### Requirement: 已开通但未选用 Pro MUST NOT 提前收到训练态

App Pro SSE 与 Pro 快照 MUST 仅在该 wx 当前选用为 Pro 且 Pro 权益仍有效时提供。已开通但当前选用为基础的账号 MUST NOT 订阅到训练中、重训中或其它 Pro 展示态。开通成功触发的首训 MUST NOT 仅因此向未选用 Pro 的账号推送训练态。

#### Scenario: 未选用连接被拒绝

- **WHEN** 持有有效 Pro 但当前选用为基础的用户请求 App Pro SSE
- **THEN** 系统 MUST 拒绝建立可接收 Pro 展示的流
- **AND** MUST NOT 推送训练态

#### Scenario: 开通后未切 Pro 收不到训练态

- **WHEN** 用户开通 Pro 成功但尚未选用 Pro，服务端开始首训
- **THEN** 该账号 MUST NOT 经 Pro SSE 收到训练中状态

### Requirement: 锁屏在展示更新中或失败时 MUST 仍投影上一份 Pro 展示

对当前选用为 Pro 且权益有效的 wx，统一 Live Activity Refresh 的预测段与进行中 `expectEndAt` MUST 以 Pro 展示快照为展示来源；推送权威仍以 Pro 推送键对账。当展示态为更新中或失败且展示快照仍有上一份时，Refresh MUST 仍投影该上一份，MUST NOT 因推送键为空而把锁屏 Pro 数字清空。Pro 展示快照与推送键均空时，预测段 MUST 为空或未就绪，MUST NOT 回填基础轨。CUD 本身 MUST NOT 因此触发 Refresh。

#### Scenario: 更新中 Refresh 仍显示上一份

- **WHEN** 选用 Pro 的 wx 触发 Refresh，推送键已空，展示快照仍有上一份且展示态为更新中
- **THEN** 该 wx 锁屏预测段 MUST 仍含上一份 Pro 项
- **AND** MUST NOT 改读基础轨

#### Scenario: 失败后锁屏仍显示上一份

- **WHEN** infer 失败后因其它合法原因触发 Refresh，展示快照仍有上一份
- **THEN** 选用 Pro 的锁屏 MUST 仍投影该上一份
- **AND** MUST NOT 用基础预测项替换

### Requirement: 后台重训完成后 MUST 立刻再 infer 并改写 Pro 数字

距上次成功训练又新增满约定条数后的后台静默重训 MUST NOT 阻塞 history 写入、本次 CUD 推理、临近提醒或 Live Activity。重训成功后，prediction MUST 通知 Go；Go MUST 立刻再 infer，并 MUST 用该次 infer 结果改写 Pro 待办与展示快照，再经 SSE 通知选用 Pro 的展示端。重训进行中 MUST NOT 仅因重训启动而改写数字。本要求覆盖「重训成功后不得仅因重训完成而再次重写 Pro 待办」的既有双轨表述。

#### Scenario: 满额新增先推理再静默重训

- **WHEN** 已有模型，某次新增非预约记录后距上次成功训练新增达到重训门槛
- **THEN** 系统 MUST 立即按当时窗口为该次推理写出 Pro 待办
- **AND** 后台重训 MUST NOT 阻塞该次推理或日常记录写入

#### Scenario: 重训完成后立刻再推理并改数字

- **WHEN** 后台重训成功完成
- **THEN** Go MUST 立刻再请求 infer
- **AND** 成功后 MUST 用新 infer 结果重写 Pro 待办与展示快照
- **AND** MUST 经 SSE 通知当前选用 Pro 的展示端

### Requirement: python-prediction 重训完成后 MUST 回调 Go 且禁止对外暴露

`python-prediction` 在后台重训成功或失败后 MUST 回调 voice 内部接口。回调 MUST 校验与 train/infer 相同的内部密钥。成功回调后 Go MUST 立刻 infer 并改写 Pro 数字。失败回调 MUST 将展示态标为失败并保留上一份展示。该回调 MUST NOT 经 App 网关对公网暴露。Go MUST NOT 以新增业务 ticker 轮询重训完成作为本能力的默认实现。

#### Scenario: 重训成功触发再 infer

- **WHEN** prediction 后台重训成功并回调 Go
- **THEN** Go MUST 立刻请求 infer
- **AND** MUST NOT 仅因重训完成而跳过 infer

#### Scenario: 无密钥拒绝回调

- **WHEN** 重训完成回调缺少有效内部密钥
- **THEN** Go MUST 拒绝
- **AND** MUST NOT 改写 Pro 待办或展示快照

### Requirement: 设备预测总览 MUST 读取 Pro 展示快照

voice Admin 设备预测总览在返回 Pro 预测、预警与 ETA 时 MUST 读取展示快照，并 MUST 返回展示态。Pro 展示为空时 MUST NOT 用基础轨回填。Pro 推送键为空但展示快照仍有上一份时，MUST 返回该上一份。接口 MUST 仍只读，MUST NOT 因本变更去改写选用、投递 MQ 或触发训练。

#### Scenario: Pro 展示皆空

- **WHEN** Pro 展示快照与 Pro 推送键均缺失且基础键有数据
- **THEN** 总览中 Pro 预测 MUST 为空列表
- **AND** MUST NOT 填入基础轨条目

#### Scenario: 失败后总览仍显示上一份

- **WHEN** infer 失败且展示快照仍有上一份 Pro 预测
- **THEN** 总览 Pro 预测 MUST 仍含该上一份
- **AND** 展示态 MUST 为失败并带中文说明
