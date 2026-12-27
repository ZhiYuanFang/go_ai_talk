# Spec Delta

## ADDED Requirements

### Requirement: voice Admin SHALL 提供设备预测总览只读聚合

voice-service MUST 提供 Admin 鉴权只读接口（路径以实现为准，例如 `GET /voice/admin/api/predict/device-overview?deviceNo=`），按 `deviceNo` 返回：对应 wx 列表（每项至少 `wxId`、在用版本、是否开通 Pro）、基础轨下次预测、Pro 轨下次预测、Pro 预警、该宝宝机器学习状态。鉴权 MUST 与既有 voice Admin 相同。接口 MUST NOT 修改预测 Redis、MUST NOT 改写选用、MUST NOT 投递 MQ、MUST NOT 推送或 Refresh。缺键或空载荷 MUST 返回空列表。Pro 待办或预警为空时 MUST NOT 用基础轨回填。

#### Scenario: 已登录运维读取总览

- **WHEN** 运维持有效 Admin 口令请求该宝宝总览
- **THEN** 响应 MUST 含账号列表、两轨预测、预警与机器学习状态

#### Scenario: 未授权拒绝

- **WHEN** 请求缺少有效 voice Admin 口令
- **THEN** 系统 MUST 拒绝且 MUST NOT 返回总览正文

#### Scenario: Pro 键为空

- **WHEN** Pro imminent 键缺失且基础键有数据
- **THEN** 总览中 Pro 预测 MUST 为空列表
- **AND** MUST NOT 填入基础轨条目

### Requirement: 总览中的在用版本 MUST 只读计算有效轨

对每个对应 wx，在用版本 MUST 为有效轨：已存选用为 Pro 且 `predict_capability_pro` 仍有效则为 `pro`，否则为 `basic`。无选用记录 MUST 视为基础。该计算 MUST 只读，MUST NOT 因 Pro 失效而回写选用，MUST NOT 触发到期回退的 Refresh 或补发。是否开通 Pro MUST 取 cash 人权益是否未过期。cash 查询失败时该行开通态 MUST 可区分于「未开通」，MUST NOT 把整页总览当成失败而丢弃已读到的预测。

#### Scenario: 选用 Pro 且权益有效

- **WHEN** 某 wx 已存选用为 Pro 且 Pro 权益未过期
- **THEN** 总览中该行在用版本 MUST 为 `pro` 且开通为是

#### Scenario: 权益失效只读显示基础

- **WHEN** 某 wx 已存选用为 Pro 但权益已失效
- **THEN** 总览中该行在用版本 MUST 为 `basic`
- **AND** 该次 Admin 读取 MUST NOT 改写该 wx 已存选用

### Requirement: 总览机器学习状态 MUST 来自 prediction 只读查询

总览中的机器学习状态 MUST 来自对 `python-prediction` 的只读查询，MUST NOT 调用 train 或 infer。状态 MUST 能区分已完成、未完成与查询失败。已完成 MUST 表示该宝宝已有可用在线模型。查询失败时 MUST 仍返回两轨 Redis 结果，并将训练态标为不可达。Go MUST NOT 用 Pro Redis 是否为空推断训练是否完成。

#### Scenario: 已有在线模型

- **WHEN** prediction 只读查询返回该宝宝模型可用
- **THEN** 总览机器学习状态 MUST 为已完成

#### Scenario: prediction 不可达

- **WHEN** 只读状态查询失败
- **THEN** 总览 MUST 将训练态标为不可达
- **AND** MUST 仍返回已加载的基础与 Pro Redis 预测

### Requirement: python-prediction SHALL 提供只读模型状态且禁止借查询训练

`python-prediction` MUST 提供内部只读状态接口，按 `deviceNo` 返回该宝宝是否已有可用在线模型及未完成原因（若有）。该接口 MUST 校验与 train/infer 相同的内部密钥。查询 MUST NOT 训练、MUST NOT 推理、MUST NOT 写入或替换模型文件。Go 调用该接口 MUST 携带 `deviceNo` 与内部密钥。

#### Scenario: 无模型只读返回未完成

- **WHEN** Go 查询尚无已发布在线模型的宝宝
- **THEN** 响应 MUST 表明未完成
- **AND** MUST NOT 因此创建模型文件

#### Scenario: 无密钥拒绝

- **WHEN** 状态查询缺少有效内部密钥
- **THEN** prediction MUST 拒绝该请求
