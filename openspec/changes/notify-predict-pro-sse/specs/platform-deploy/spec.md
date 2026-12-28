# Spec Delta

## ADDED Requirements

### Requirement: 部署文档 MUST 为 Pro 预测 SSE 精确路径禁缓冲

生产与测试发布 runbook MUST 为 App Pro 预测 SSE 与 Hub Admin Pro 预测 SSE 的精确路径文档化路径级 `proxy_buffering off`（或等价禁缓冲），并与既有历史 SSE 条目并列。MUST NOT 把全局关闭缓冲写成这两条路径的唯一合规方式。MUST NOT 要求 Flutter 或 Hub 浏览器直连 `python-prediction`。

#### Scenario: runbook 列出两条新 SSE

- **WHEN** 核对本变更后的发布 runbook SSE 禁缓冲清单
- **THEN** MUST 可见 App Pro SSE 与 Hub Admin Pro SSE 的精确路径
- **AND** MUST 仍保留历史 SSE 的路径级禁缓冲说明

### Requirement: voice MUST 能接收 prediction 重训完成内部回调

test/prod 部署 MUST 允许同网 `python-prediction` 访问 voice 内部重训完成回调，MUST NOT 把该内部路径登记为 App 或 Hub 公网入口。回调鉴权 MUST 使用与 train/infer 相同的内部密钥来源。文档 MUST 写明该回调属于内部契约。

#### Scenario: 内部回调不对公网

- **WHEN** 核对 App 网关对外路由
- **THEN** MUST NOT 出现 prediction 重训完成回调的公网路径

#### Scenario: 同网可回调

- **WHEN** `python-prediction` 在隔离网络内携带有效内部密钥请求 voice 回调
- **THEN** 部署拓扑 MUST 允许该请求到达 voice
- **AND** MUST NOT 要求为此新增独立 Go 进程
