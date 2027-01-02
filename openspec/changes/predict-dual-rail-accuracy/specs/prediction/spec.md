# Spec Delta

## ADDED Requirements

### Requirement: Pro accuracy replay SHALL use the current model and prefix window

Go 为历史行重放 Pro 预计时 MUST 使用该宝宝当前在线 Pro 模型，以及按发生时刻截到该条之前的历史前缀窗。MUST NOT 还原该条发生当时的旧模型。前缀窗 MUST 去掉预约。推理 as-of MUST 以该条发生前的前驱为锚，MUST NOT 用墙钟 now 把预计裁成仅未来时刻。

#### Scenario: 补记行看不见自己和后续

- **WHEN** 同桶在补记行之后已有更晚记录，系统为该补记行重放 Pro 预计
- **THEN** 本次推理样本 MUST 只含该补记发生之前的历史
- **AND** MUST NOT 把补记行自身或更晚记录送进该次前缀窗

#### Scenario: 历史行仍能得到已过点预计

- **WHEN** 某历史行的实际开始早于当前墙钟，且当前模型按该行前缀窗给出正 unix 秒开始预计
- **THEN** 重放 MUST 接受该预计并允许写入该行 Pro 列
- **AND** MUST NOT 仅因该预计已早于当前时刻而丢弃

#### Scenario: 不还原当时旧模型

- **WHEN** 该宝宝当前在线模型已比某历史行发生当时更新，系统为该行重放 Pro 预计
- **THEN** 系统 MUST 使用当前在线模型
- **AND** MUST NOT 加载该行发生当时的旧模型文件

### Requirement: Pro accuracy replay SHALL NOT retrain or rewrite display

Pro 准确率重放 MUST 只读当前模型并写 history Pro 列。MUST NOT 因重放近窗重训，MUST NOT 改写 Pro 展示、pending、alerts 或进行中 ETA。历史 CUD 后既有展示写回 MUST 仍按原路径进行。`GET /device/api/predict/pro/snapshot` MUST 仍只读当前展示。

#### Scenario: 重放不改展示键

- **WHEN** 有效 Pro 宝宝补记一条非预约历史并完成 Pro 预计重放
- **THEN** 系统 MUST NOT 仅因该次重放改写 Pro 展示 Redis
- **AND** MUST NOT 因该次重放启动近窗重训

#### Scenario: CUD 后展示写回仍在

- **WHEN** 有效 Pro 宝宝成功新增一条非预约历史
- **THEN** 系统 MUST 仍按既有路径异步写回 Pro 展示
- **AND** CRUD HTTP MUST NOT 等待写回或 Pro 重放完成

#### Scenario: 快照 GET 仍只读

- **WHEN** 已选用 Pro 的客户端请求 Pro 快照
- **THEN** 该次 GET MUST 只返回当前展示
- **AND** MUST NOT 因该次 GET 启动 Pro 预计重放或近窗重训

### Requirement: Go SHALL call a prefix-window infer that does not train

Go 重放 Pro 预计 MUST 经 prediction 内部只读前缀推理契约取数，请求 MUST 带内部密钥与 `deviceNo`，并 MUST 能指定截止到目标行之前的样本边界。成功响应 MUST 给出目标桶的 unix 秒开始预计，有结束或用量时 MUST 一并给出。该契约 MUST NOT 训练、MUST NOT 写 Pro Redis。现网仅返回墙钟之后 `nextAt` 的 infer/deliver MUST NOT 直接当作历史行打戳源。

#### Scenario: 无密钥拒绝前缀推理

- **WHEN** 前缀推理请求缺少有效内部密钥
- **THEN** 系统 MUST 拒绝
- **AND** MUST NOT 改写 Pro Redis 或 history Pro 列

#### Scenario: 直播 infer 不能代替历史打戳

- **WHEN** 现网 infer 因「只返回当前之后 nextAt」省略了某历史行发生前本应给出的预计
- **THEN** Pro 重放 MUST NOT 把该次直播 infer 的空结果当成该行无预计的最终结论
- **AND** MUST 改走前缀窗推理契约
