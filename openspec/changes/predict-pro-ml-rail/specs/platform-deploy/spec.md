# Spec Delta

## ADDED Requirements

### Requirement: Go 服务 MUST 能配置 PYTHON_PREDICTION_URL

voice-service 与 history-service（或实际调用 prediction 的 Go 进程）的部署配置 MUST 提供 `PYTHON_PREDICTION_URL`（或等价键），指向同网 `python-prediction`。test/prod overlay 与 `.env.example` MUST 文档化该变量。MUST NOT 要求 Flutter 直连该地址。本变更 MUST NOT 为预测基础轨或 Pro 轨新增独立 Go 微服务进程；两轨调度 MUST 留在既有 voice-service，锁屏投影 MUST 留在既有 history-service。

#### Scenario: 文档出现 prediction 地址

- **WHEN** 检查 Go 仓 `.env.example` 或对应 overlay 环境说明
- **THEN** MUST 可见 `PYTHON_PREDICTION_URL` 或其文档说明

#### Scenario: 不新增轨级 Go 进程

- **WHEN** 核对本变更的 Compose / ACR 服务清单
- **THEN** MUST NOT 仅因基础轨与 Pro 轨解耦而新增 `predict-basic` 或 `predict-pro` 一类 Go 服务
- **AND** Pro 计算仍 MUST 由既有 `python-prediction` 进程承担
