# Spec Delta

## ADDED Requirements

### Requirement: Pro 缓存键与展示频道 MUST 保持既有命名

Pro imminent、active-eta、alerts、展示快照与选用键 MUST 继续使用既有 `voice:predict:*` 键名（小写 `domain:module:kind:identifier`）。展示通知频道 MUST 继续为 `app:predict:pro:notify`。Go 业务读写 MUST 仍经 cachekit / redismsgkit。`python-prediction` 写入这些键与频道时 MUST 使用与 Go builder 相同的键名与频道名，MUST NOT 另起一套 Pro 键空间。

#### Scenario: Python 写入既有 Pro 待办键

- **WHEN** Python 为某 `deviceNo` 整表写入 Pro imminent
- **THEN** 键 MUST 为既有 `voice:predict:propending` 标识该宝宝的键
- **AND** Go 读路径 MUST 能按原 builder 读到该列表

#### Scenario: Go 业务包仍禁止字面量拼键

- **WHEN** 审查 Go `internal/services` 与 `internal/controller` 的 Redis 访问
- **THEN** 业务包 MUST 仍经 cachekit / redismsgkit
- **AND** MUST NOT 因 Python 成为写入方而改回 Go 业务包直连 Redis

### Requirement: Python 写 Pro 键 MUST NOT 改写基础轨键

`python-prediction` 写入 Pro 数字时 MUST NOT 改写基础 imminent 或基础 active-eta 键。基础轨客户端 PUT 仍 MUST 只写基础键。CUD 作废基础键仍由 Go history 执行。

#### Scenario: Python 写 Pro 不碰基础键

- **WHEN** Python 成功覆盖某宝宝 Pro 待办
- **THEN** 该宝宝基础 imminent 键内容 MUST 保持不变
