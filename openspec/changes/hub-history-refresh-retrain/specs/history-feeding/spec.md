# Spec Delta

## ADDED Requirements

### Requirement: Hub 历史刷新 rebuild 后 SHALL 异步触发 Pro 近窗重训

当已鉴权的 `GET /device/admin/api/history/list` 带真值 `rebuild`、且该次 MySQL 历史重建已成功时，若该宝宝仍有有效 Pro 绑定，系统 MUST 异步通知 Pro 写回且 `mutation=rebuild`。该列表 HTTP MUST 在历史重建与切页完成后返回，MUST NOT 等待 Python 重训或写回完成。无有效 Pro 绑定 MUST NOT 仅为该次刷新训推。写回通知失败 MUST 记录 warning，MUST NOT 把已成功的列表刷新改成错误。`GET /device/history/api/v2/list` 即使带真值 `rebuild` MUST NOT 因本需求触发重训。admin list 未带真值 `rebuild` 时 MUST NOT 触发重训。

#### Scenario: Hub 刷新触发 rebuild 写回

- **WHEN** 运维对有效 Pro 宝宝点击历史刷新，admin list 带 `rebuild=1` 且 MySQL 重建成功
- **THEN** 系统 MUST 异步通知 `mutation=rebuild` 的 Pro 写回
- **AND** 该次 list HTTP MUST 已返回当前页，MUST NOT 等待重训完成

#### Scenario: 无绑定不训推

- **WHEN** 该宝宝没有任何有效 Pro 绑定，运维带 `rebuild=1` 刷新历史列表
- **THEN** 系统 MUST 仍返回重建后的分页
- **AND** MUST NOT 仅为该次刷新通知 Pro 训推

#### Scenario: App v2 rebuild 不重训

- **WHEN** App 以 `rebuild=1` 请求 `GET /device/history/api/v2/list`
- **THEN** 系统 MUST 仍按既有契约重建历史 list 与 latest
- **AND** MUST NOT 仅因该次 v2 请求通知 Pro 近窗重训

#### Scenario: 翻页不触发重训

- **WHEN** 运维请求 admin list 且未带真值 `rebuild`
- **THEN** 系统 MUST NOT 因该次列表读取通知 Pro 重训

## MODIFIED Requirements

### Requirement: Pro ML 历史窗 SHALL 由 Go 维护

Go MUST 为有效 Pro 宝宝维护 `voice:predict:mlhistory:{deviceNo}`。窗内 MUST 为去掉预约后按 `startTime` 最近最多 1000 条非预约。该键 MUST 无 TTL。ensure 与切到 Pro 且需要训推时 MUST 先异步预热再通知 voice 写回。history 非预约 CUD 后 MUST 维护该窗；窗 miss 且仍有有效 Pro 时 MUST 先重建再通知写回。预约新增 MUST NOT 改窗。该宝宝已无任何有效 Pro 绑定，或宝宝号迁移时 MUST 立刻删除该窗。开通、切轨与 CRUD HTTP MUST NOT 等待写回完成。Hub 历史刷新触发的 `mutation=rebuild` 写回 MUST 先按 MySQL 重建该窗再训推；该次列表 HTTP MUST NOT 等待写回完成。

#### Scenario: 开通后窗可读

- **WHEN** 宝宝完成 Pro 开通 ensure
- **THEN** 随后读取该宝宝 ML 窗 MUST 能得到当时近最多 1000 条非预约

#### Scenario: 到期或迁移立刻删窗

- **WHEN** 该宝宝全部绑定 wx 均已无有效 Pro，或宝宝号发生迁移
- **THEN** Go MUST 删除对应 ML 窗

#### Scenario: Hub 刷新先按库重建 ML 窗

- **WHEN** 有效 Pro 宝宝的 Hub 历史刷新已成功重建历史 Redis，且随后开始 `mutation=rebuild` 写回
- **THEN** Go MUST 先按该宝宝当前 MySQL 非预约近窗重建 ML 窗
- **AND** 再进行近窗重训与写回
