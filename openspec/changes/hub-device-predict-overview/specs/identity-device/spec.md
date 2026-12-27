# Spec Delta

## ADDED Requirements

### Requirement: device 内部 SHALL 按宝宝精确列出对应 wx 及账号展示字段

device-service MUST 提供内部契约：输入非空 `deviceNo`，返回对应该宝宝的 wx 列表。对应关系 MUST 以成员关系表为准，并 MUST 包含焦点 `wx.device_no` 等于该值但成员边缺失的历史行。每项 MUST 含 `wxId`，以及可空的 `account`。MUST NOT 用 Admin `wx/list` 模糊搜索代替本契约。单次返回 MUST 设上限；超出 MUST 截断并给出截断标记。无对应账号 MUST 返回空列表。voice 聚合 MUST 经 device 契约调用，MUST NOT 直查 device 库。本契约 MUST NOT 改变既有「按焦点 device_no 列 wxId」扇出接口的语义。

#### Scenario: 成员账号全部返回

- **WHEN** 两个 wx 均为该 `deviceNo` 的成员，即使其中一人当前焦点是另一宝宝
- **THEN** 列表 MUST 包含这两个 `wxId`

#### Scenario: 无账号返回空列表

- **WHEN** 该 `deviceNo` 既无成员边也无焦点绑定
- **THEN** 接口 MUST 成功返回空列表

#### Scenario: 禁止模糊列表冒充

- **WHEN** 调用方需要某宝宝的对应 wx
- **THEN** MUST 使用本精确契约
- **AND** MUST NOT 仅以 `wx/list?q=` 的模糊命中当作完整对应集合
