# Spec Delta

## ADDED Requirements

### Requirement: python-prediction MUST 能访问 Go Redis 与 Pro 投递依赖

test/prod 同网部署 MUST 允许 `python-prediction` 访问与 Go 相同的 Redis、RabbitMQ、device 内部预约约定、history 内部 Live Activity Refresh，以及 voice 只读 Pro 绑定查询（若绑定门落在 Python 侧则 MUST 提供该契约）。MUST 注入与 Go 一致的内部密钥来源。MUST NOT 把 Python 训练/推理/写键端口登记为 App 或 Hub 公网入口。MUST NOT 为此新增独立 Go 进程。

#### Scenario: 同网可写 Redis 并 Refresh

- **WHEN** `python-prediction` 在隔离网络内完成一次 Pro 推理
- **THEN** 部署拓扑 MUST 允许其写入约定 Redis 键、投递延时叫醒并请求 history Refresh
- **AND** MUST NOT 要求 Flutter 或 Hub 直连 Python

#### Scenario: Python 写键口不对公网

- **WHEN** 核对 App 网关对外路由
- **THEN** MUST NOT 出现 python-prediction 训练、推理或 Pro 写键的公网路径

### Requirement: 部署文档 MUST 为 Pro 预测 SSE 精确路径禁缓冲

生产与测试发布 runbook MUST 为 App Pro 预测 SSE 与 Hub Admin Pro 预测 SSE 的精确路径文档化路径级 `proxy_buffering off`（或等价禁缓冲），并与既有历史 SSE 条目并列。MUST NOT 把全局关闭缓冲写成这两条路径的唯一合规方式。

#### Scenario: runbook 列出两条 Pro SSE

- **WHEN** 核对本变更后的发布 runbook SSE 禁缓冲清单
- **THEN** MUST 可见 App Pro SSE 与 Hub Admin Pro SSE 的精确路径
- **AND** MUST 仍保留历史 SSE 的路径级禁缓冲说明

### Requirement: Go MUST 仍能配置 prediction 只读与通知地址

voice、history、cash MUST 仍能配置 `PYTHON_PREDICTION_URL`（或等价）以便通知 Python 与只读查询模型状态。MUST NOT 再把该地址仅用于 Go 拉 infer 后回写。文档 MUST 写明 Pro 数字由 Python 写入 Redis。

#### Scenario: 通知地址仍可配置

- **WHEN** 运维按发布清单填写同网 `PYTHON_PREDICTION_URL`
- **THEN** history/voice/cash MUST 能把 CUD、开通或切轨通知发到 `python-prediction`
- **AND** MUST NOT 要求为此把 Python 端口暴露到公网
