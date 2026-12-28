# Spec Delta

## MODIFIED Requirements

### Requirement: 总览机器学习状态 SHALL 透传进度健康与中文说明

设备预测总览中的机器学习状态 MUST 来自 prediction 只读查询，MUST NOT 调用 train 或 infer。MUST 透传门槛进度、学习健康与中文 `message`。状态 MUST 仍能区分已完成、未完成与查询失败。缺新字段时 MUST 仍能判断完成态。查询失败时 MUST 仍返回两轨结果，并将训练态标为不可达且给出中文说明。总览中的 Pro 预测、预警与进行中 ETA MUST 读取展示快照；推送键为空但展示快照仍有上一份时，MUST 仍返回该上一份，MUST NOT 把更新中或失败中的上一份说成暂无。总览 MUST 同时返回展示态（就绪 / 更新中 / 训练中 / 重训中 / 失败 / 未完成）。总览 MUST NOT 因本查询去写 Pro 键或触发训练推理。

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

### Requirement: Pro 数字权威 MUST 由 python-prediction 写入 Redis

Pro 轨 imminent、alerts、active-eta 与展示快照 MUST 由 `python-prediction` 在学习或推理完成后整表写入 Redis。Go MUST NOT 再拉取 infer 后权威回写这些键。Go 快照、总览、内部 GET 与 SSE MUST 只读这些 Redis 键。基础轨 MUST NOT 被本权威迁移改写。

#### Scenario: 推理成功后键由 Python 写入

- **WHEN** 某宝宝有效 Pro 且 Python 完成本次学习与推理
- **THEN** 该宝宝 Pro 推送键与展示快照 MUST 已被 Python 覆盖为本次结果
- **AND** Go MUST NOT 再对该次结果做权威回写

#### Scenario: Go 读路径只读 Redis

- **WHEN** 选用 Pro 的用户 GET Pro 快照
- **THEN** 响应 MUST 来自 Redis 展示快照
- **AND** 该 GET MUST NOT 触发 Go 向 Python 拉取 infer

### Requirement: Go MUST 删除废弃的 Pro 拉取与回写路径

系统 MUST 删除 Go 侧以 infer 回写 Pro、开通/切轨/CUD 时 Go Ensure 或 Recompute、以及重训完成后再由 Go infer 的路径。开通、切轨、CUD 与重训后的数字 MUST 只由 Python 写入。删除后 MUST NOT 留下可再次由 Go 权威写 Pro 键的业务入口。

#### Scenario: CUD 不再走 Go infer 回写

- **WHEN** history CUD 成功且该宝宝有有效 Pro 绑定
- **THEN** Go MUST NOT 调用 prediction infer 后再写 Pro 键
- **AND** MUST 通知 Python 由 Python 覆盖

### Requirement: 历史 CUD MUST 同时作废 Pro 推送键

history 对某宝宝 CUD 成功后，MUST 同时作废该宝宝 Pro imminent 与 Pro active-eta 推送键，MUST 保留 Pro 展示快照，MUST NOT 因该次 CUD 本身 Refresh Live Activity。基础 imminent 作废规则保持不变。

#### Scenario: CUD 作废 Pro 推送键并保留展示

- **WHEN** 某宝宝 Pro 推送待办、Pro ETA 与展示快照均非空，随后 history CUD 成功
- **THEN** Pro 推送待办与 Pro ETA MUST 被删除或等价清空
- **AND** 展示快照 MUST 仍含 CUD 前的预测数字
- **AND** MUST NOT 因该次 CUD 本身刷新 Live Activity

### Requirement: CUD 作废后有 Pro 绑定 MUST 通知 Python

history 在作废基础与 Pro 推送键之后，若该宝宝至少有一名有效 Pro 绑定，MUST 通知 `python-prediction`，载荷 MUST 能区分 create/update/delete 以及是否新增非预约。无有效 Pro 绑定 MUST NOT 仅为该次 CUD 训推。通知 MUST NOT 等待 Python 完成。CUD MUST NOT 改写既有 history Redis 通知的 `device_no`/`action`/`payload` 契约。

#### Scenario: 有绑定则通知 Python

- **WHEN** 宝宝仍有有效 Pro wx，且新增一条非预约历史成功
- **THEN** Pro 推送键 MUST 已作废
- **AND** Python MUST 收到该次 CUD 通知
- **AND** history MUST NOT 等待 Python 写回

#### Scenario: 无绑定不训推

- **WHEN** 该宝宝全部绑定 wx 均无有效 Pro，history 写入成功
- **THEN** 系统 MUST 仍作废基础 imminent
- **AND** MUST NOT 仅为该次 CUD 调用 prediction 训练或推理

### Requirement: Python 覆盖前 MUST 先标展示更新中并通知

`python-prediction` 接受 Pro 学习/推理通知后，MUST 先保留上一份展示数字并把展示态标为更新中或训练中，再 PUBLISH 既有 Pro 展示频道。学习或推理完成前 MUST NOT 清空展示快照中的上一份数字。

#### Scenario: CUD 后先推更新中

- **WHEN** 选用 Pro 的展示端已连接，随后 CUD 触发 Python 重算且此前展示非空
- **THEN** 展示端 MUST 能先收到更新中状态
- **AND** 所附展示数字 MUST 仍为上一份

### Requirement: Python 写 Pro 待办前 MUST 合并预约并剥合并根 expect

Python 整表写 Pro imminent 前 MUST 读取当前有效预约约定 `nextAt` 并并入待办，MUST NOT 用间隔模型改写预约时刻。`mergePredict=true` 且有子的根 MUST 只保留根级正 `nextAt`，MUST 去掉 expect。MUST NOT 把基础轨 PUT 语义改到 Python。

#### Scenario: Pro 待办含预约约定项

- **WHEN** 某预约根存在 `nextAt=T>0`，Python 成功重写该宝宝 Pro imminent
- **THEN** Pro 待办 MUST 含该根且 `nextAt` 为 T
- **AND** MUST NOT 使用间隔模型输出替换该约定时刻

#### Scenario: 合并根不带 expect

- **WHEN** 喂养根为合并预测且 Python 写入成功
- **THEN** 该根待办 MUST 含正 `nextAt`
- **AND** MUST NOT 含 expect 字段

### Requirement: Python 写 Pro 待办后 MUST 投递延时叫醒

Python 成功整表写入 Pro imminent 后，MUST 按与基础轨相同的 leadSeconds 与延时上限，为可调度窗内的 Pro 项投递延时叫醒，消息 MUST 能与基础轨区分（`rail=pro`）。Go MUST 继续消费该延时消息，并以 Pro Redis 对账后发送。Python MUST NOT 自行对用户做临近扇出。

#### Scenario: Pro 写入后入队

- **WHEN** Python 成功写入含可调度 Pro 项的待办
- **THEN** 系统 MUST 为该 Pro 事件投递延时叫醒
- **AND** 消费时 MUST 对账 Pro 键而非基础键

### Requirement: Python 写 Pro 数字成功后 MUST Refresh Live Activity

Python 成功写入 Pro 推送键与展示快照后，MUST 经 history 内部统一 Refresh 契约刷新该宝宝 Live Activity。CUD 本身仍 MUST NOT Refresh。更新中或失败且展示仍有上一份时，合法 Refresh MUST 仍投影该上一份，MUST NOT 回填基础轨。

#### Scenario: 推理成功后刷新锁屏

- **WHEN** CUD 已作废推送键，随后 Python 写入成功
- **THEN** 系统 MUST Refresh 该宝宝 Live Activity
- **AND** 选用 Pro 的锁屏预测段 MUST 反映新的 Pro 展示

### Requirement: Python 写 Redis 后 MUST PUBLISH 展示通知

Python 在展示态或 Pro 数字写入 Redis 之后，MUST PUBLISH 既有频道 `app:predict:pro:notify`。Go gateway MUST 只订阅该频道并扇出 SSE。Python MUST NOT 对 App 或 Hub 提供 SSE，MUST NOT 要求 Go 再拉 infer 才能通知展示端。

#### Scenario: 写回后 SSE 收到新数字

- **WHEN** 选用 Pro 的 App 已连接 Pro SSE，随后 Python 写入成功并 PUBLISH
- **THEN** 该连接 MUST 收到含新数字的展示帧

### Requirement: 学习或推理失败 MUST 保留上一份展示

Python 学习或推理失败后，推送键 MUST 保持空或缺失，MUST NOT 用上一份展示恢复推送权威，MUST NOT 用基础轨回填。展示快照 MUST 保留上一份并标失败与中文说明，再 PUBLISH。无上一份时 MUST 为空结果加失败或未完成说明。

#### Scenario: CUD 后失败仍显示上一份

- **WHEN** CUD 前展示快照非空，随后 Python 推理失败
- **THEN** 选用 Pro 的用户 GET 快照 MUST 仍看到上一份数字
- **AND** 展示态 MUST 为失败
- **AND** Pro 推送待办 MUST 保持空或缺失

### Requirement: 开通 Pro 后 MUST 通知 Python 首训

当某 wx 新获得有效 Pro，且该宝宝尚无可用模型、最近非预约历史不少于门槛时，Go MUST 通知 Python 首训并写 Pro 键。开通成功 MUST NOT 自动把该 wx 选用改为 Pro。Go MUST NOT 再同步拉 train/infer 后回写。未选用 Pro 的账号 MUST NOT 因此收到训练态。

#### Scenario: 开通只通知 Python

- **WHEN** 宝宝历史满足门槛且首个 wx 开通 Pro 成功
- **THEN** Go MUST 通知 Python 首训
- **AND** MUST NOT 由 Go 权威写入 Pro 待办
- **AND** 该 wx 当前选用 MUST 仍为基础轨，直到用户显式选用 Pro

### Requirement: 切到 Pro 且结果为空时 PUT MUST 先返回并通知 Python

切到 Pro 且 Pro 展示快照与推送待办均为空时，系统 MUST 在持久化选用后立即返回 PUT 成功，并 MUST 通知 Python 补训或补算。该次 PUT MUST NOT 等待模型完成，MUST NOT 用基础轨时刻补发。Python 写回成功后 MUST Refresh 该 wx 锁屏，并对已进窗 Pro 项按既有切轨补发规则补发。

#### Scenario: 空 Redis 切 Pro 立即成功

- **WHEN** 有效 Pro 用户 PUT 选用为 Pro，当时展示与推送均为空
- **THEN** 响应 MUST 立即成功
- **AND** 系统 MUST 已通知 Python
- **AND** MUST NOT 阻塞等待 Python 完成
- **AND** MUST NOT 用基础轨时刻补发

### Requirement: Pro 快照 MUST 读取展示快照并返回训练态

`GET /device/api/predict/pro/snapshot` 在该 wx 当前选用为 Pro 且权益有效时，MUST 返回展示快照中的桶级事件、预警与 Pro `activeEtas`，以及机器学习展示态与中文说明。未选用 Pro 或无有效权益时 MUST NOT 返回该正文。更新中或失败时 MUST 仍可返回上一份桶级数字。

#### Scenario: 选用 Pro 的用户拉到快照

- **WHEN** 有效 Pro 且当前选用为 Pro 的用户请求当前宝宝 Pro 快照
- **THEN** 响应 MUST 含 Pro 轨事件预测
- **AND** MUST 含 `alerts` 数组（可为空）
- **AND** MUST 含机器学习展示态与中文说明

#### Scenario: 未选用不返回快照正文

- **WHEN** 用户持有有效 Pro，但当前选用为基础
- **THEN** 系统 MUST NOT 返回 Pro 轨预测正文作为展示轨数据

### Requirement: 选用 Pro 的预测页 MUST 先拉快照再经 SSE 更新

当前选用为 Pro 且权益有效的 App 在预测页刷新时，MUST 主动 GET 一次 Pro 快照。此后数字与展示态 MUST 经 Go 转发的 App SSE 送达，MUST NOT 要求 App 直连 Python。

#### Scenario: 刷新先 GET 再听 SSE

- **WHEN** 选用 Pro 的用户刷新预测页
- **THEN** 客户端 MUST 先 GET Pro 快照展示当前数字与状态
- **AND** 随后 MUST 经 App SSE 接收后续更新

### Requirement: 已开通但未选用 Pro MUST NOT 提前收到训练态

App Pro SSE 与 Pro 快照 MUST 仅在该 wx 当前选用为 Pro 且 Pro 权益仍有效时提供。已开通但当前选用为基础的账号 MUST NOT 订阅到训练中或其它 Pro 展示态。

#### Scenario: 未选用连接被拒绝

- **WHEN** 持有有效 Pro 但当前选用为基础的用户请求 App Pro SSE
- **THEN** 系统 MUST 拒绝建立可接收 Pro 展示的流
- **AND** MUST NOT 推送训练态

### Requirement: Pro 重训完成后 MUST 由 Python 改写数字

若模型仍存在后台重训，重训 MUST NOT 阻塞 history 写入或本次 CUD 推理。重训成功后 MUST 由 Python 再推理并改写 Pro 键与展示快照，再 PUBLISH。Go MUST NOT 因重训完成再拉 infer 回写。

#### Scenario: 重训完成后 Python 覆盖数字

- **WHEN** 后台重训成功完成
- **THEN** Python MUST 用新模型推理并改写 Pro 数字
- **AND** Go MUST NOT 再请求 infer 后权威回写
- **AND** 已连接的选用 Pro 展示端 MUST 能经 SSE 收到更新
