# Spec Delta

## ADDED Requirements

### Requirement: 事件字典 MUST 持久化影响本事件的事件且默认空

系统 MUST 在全局事件字典（`event`）为每一个事件持久化「影响本事件的事件」名单。对外 JSON 字段名 MUST 为 `influenceEventIds`，取值为事件 id 数组。新建或未配置时 MUST 为空数组。该字段 MUST NOT 复用或改写 `eventType`、`isAppointment`、`mergePredict` 或 `parent_id`。空名单 MUST 表示本事件不受其它事件影响。

#### Scenario: 新建事件默认空名单

- **WHEN** 管理员新增事件且未选择任何影响事件
- **THEN** 持久化名单 MUST 为空
- **AND** 后续列表或 options 返回中该事件 `influenceEventIds` MUST 为空数组

#### Scenario: 与预约及合并预测正交

- **WHEN** 某事件同时存在 `isAppointment`、`mergePredict` 与 `influenceEventIds`
- **THEN** 系统 MUST 独立持久化与暴露这些字段
- **AND** MUST NOT 因其一取值而改写名单

### Requirement: 后台 MUST 可写入影响本事件的事件

设备域后台新增与更新事件时，MUST 允许提交 `influenceEventIds`。名单中的每个 id MUST 属于当前事件字典中的子事件或无子根，MUST NOT 含自身。非法 id、已删除 id 与自身 MUST 被拒绝或丢弃，且 MUST NOT 写入不存在的 id。更新成功后，系统 MUST 按既有约定重建 EventOptions 缓存。更新若未提交该字段，MUST 保留库内原名单。

#### Scenario: 更新写入多个影响事件

- **WHEN** 管理员为叶子「睡眠」提交影响名单含「配方奶」与「母乳」且保存成功
- **THEN** 之后经事件列表或 options 读取「睡眠」时 `influenceEventIds` MUST 含这两个 id

#### Scenario: 未提交字段保留原名单

- **WHEN** 某事件已保存非空影响名单，随后一次更新未提交 `influenceEventIds`
- **THEN** 该事件名单 MUST 仍为更新前内容

#### Scenario: 自身不得进入名单

- **WHEN** 管理员提交的名单含正在保存的事件自身 id
- **THEN** 系统 MUST NOT 把自身写入该事件的 `influenceEventIds`

### Requirement: 事件 options 与列表 MUST 附带影响本事件的事件

凡返回 `entity.Event`（或等价事件字典项）的 App/内部 options 与后台列表路径，MUST 包含 `influenceEventIds`。字段缺失 MUST 被消费方视为空数组。Redis 事件选项缓存 MUST 持久化该名单；HTTP 响应边界 MUST 在旧缓存淘汰或重建后返回与库一致的名单。

#### Scenario: 历史 options 返回非空名单

- **WHEN** 客户端请求 `GET /device/history/api/event/options`，且某事件已保存非空影响名单
- **THEN** 响应列表中对应项 MUST 包含相同的 `influenceEventIds`

#### Scenario: 管理端列表返回空名单

- **WHEN** 客户端请求 `GET /device/admin/api/event/list`，且某事件尚未配置影响事件
- **THEN** 该项 `influenceEventIds` MUST 为空数组

### Requirement: 删除事件后 MUST 清理其它事件名单中的引用

当删除事件成功后，系统 MUST 从其余事件的影响名单中去掉被删 id，并 MUST 触发与既有事件变更一致的 EventOptions 缓存重建。

#### Scenario: 删除被引用事件后名单不再含该 id

- **WHEN** 事件 A 的 `influenceEventIds` 含事件 B，管理员成功删除 B
- **THEN** 随后读取事件 A 时 `influenceEventIds` MUST NOT 再含 B
