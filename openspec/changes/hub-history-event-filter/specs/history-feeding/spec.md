# Spec Delta

## ADDED Requirements

### Requirement: 运维历史分页列表 SHALL 支持可选多事件过滤

`GET /device/admin/api/history/list` MUST 接受可选查询参数 `eventIds`（逗号分隔的正整数）。未传或空串时 MUST 保持现网按 `deviceNo` 分页、不按事件过滤。有有效 id 时，返回的 `list` 与 `total` MUST 都只统计这些 `eventId` 的历史行，再按既有分页与 `id` 倒序。非法片段 MUST 跳过。MUST NOT 改变 App `GET /device/history/api/list` 与 `GET /device/history/api/filter` 的路径或必填契约。

#### Scenario: 多事件过滤后分页

- **WHEN** 运维以 `deviceNo=D`、`eventIds=1,2`、`page=1`、`pageSize=20` 请求 admin list
- **THEN** 返回行的 `eventId` MUST 仅为 1 或 2
- **AND** `total` MUST 等于该设备下 `eventId` 为 1 或 2 的历史行数

#### Scenario: 不传 eventIds 与现网一致

- **WHEN** 运维以 `deviceNo=D`、`page=1`、`pageSize=20` 请求 admin list 且不传 `eventIds`
- **THEN** 结果 MUST 与变更前该设备分页列表一致

#### Scenario: App list 不受影响

- **WHEN** App 调用 `GET /device/history/api/list?deviceNo=D&page=1`
- **THEN** 系统 MUST 仍返回该设备未按事件过滤的分页结果
- **AND** MUST NOT 要求 App 传入 `eventIds`
