# Spec Delta

## MODIFIED Requirements

### Requirement: Go SHALL 按 1 小时裁定 nextAt 并写回 Pro 键

Go MUST 作为 Pro pending、alerts、activeEtas 与展示快照的唯一写者。写回前 MUST 向 prediction 取得 JSON，读取上一份展示，并按桶裁定 `nextAt`：旧猜仍未超过 1 小时则留旧；`now - 旧 nextAt > 3600` 且 Python 给出未来时刻则用新；超过 1 小时且 Python 未给出该桶则省略。无旧猜而 Python 给出未来时刻 MUST 直接用新。该桶自上次写回后已有新的真实发生时，MUST 立即作废旧猜。预约 MUST NOT 套该滚动。`activeEtas.expectEndAt` MUST NOT 套该 1 小时规则。裁定换用新 `nextAt` 时 MUST 把被替换的旧猜记入该桶漏记点，最多保留最近 3 个。关闭推演根 MUST NOT 仅因开关从展示快照去掉。写回成功后 MUST PUBLISH `app:predict:pro:notify`。

#### Scenario: 未满 1 小时留旧猜

- **WHEN** 某桶旧 `nextAt` 已过点但尚未超过 1 小时，且该桶尚未记下新发生
- **THEN** 写回后的展示与 pending MUST 仍为该旧 `nextAt`
- **AND** MUST NOT 仅因 Python 已给出更晚时刻而提前换猜

#### Scenario: 超过 1 小时改用新猜

- **WHEN** 某桶旧 `nextAt` 已超过 1 小时仍未记下，且 Python 给出未来正 `nextAt`
- **THEN** 写回 MUST 使用 Python 的新 `nextAt`
- **AND** 展示 MUST 带上被替换的旧猜作为漏记点

#### Scenario: 真记下后立刻作废旧猜

- **WHEN** 该桶在旧猜之后新增了一条真实发生并完成写回
- **THEN** MUST NOT 再因 1 小时宽限保留旧 `nextAt`
- **AND** 该桶漏记点 MUST 清空

#### Scenario: 关闭根仍进入展示裁定

- **WHEN** 某根推演已关闭，且该根下已发生桶仍有未来正 `nextAt`
- **THEN** 写回后的展示 `events` MUST 仍可含该桶正 `nextAt`
- **AND** MUST NOT 仅因该根关闭而跳过该桶的 1 小时裁定

### Requirement: 预测推演关闭根 SHALL 按宝宝上报并持久化

已登录客户端 MUST 能按 `deviceNo` 全量上报当前关闭推演的根 `eventId` 集合。系统 MUST 暴露 `PUT /device/api/predict/forecast-off`。Go MUST 按宝宝覆盖写入 Redis 键 `voice:predict:forecastoff:{deviceNo}`，MUST NOT 按 `wxId` 分存，MUST NOT 设 TTL。键缺失、空串、无法解析或读取失败 MUST 可读成空集合。空列表 MUST 表示全部根推演开启。上报成功且该宝宝仍有有效 Pro 绑定时，Go MUST 异步向 prediction 取数且 `mutation=none`，再按关闭集合过滤 Pro pending 并写回展示与推送键，MUST NOT 等待该重算完成才返回上报 HTTP。未登录 MUST 拒绝。history CUD 后 MUST 仍触发写回，关闭集合由 Go 写回前读取。写回 MUST NOT 仅因关闭集合读取失败而失败。

#### Scenario: 关闭根上报后触发 Pro 重写

- **WHEN** 已登录用户关闭某根推演并成功上报该宝宝关闭集合
- **THEN** Go MUST 持久化该集合
- **AND** MUST 异步取数并写回，且不得把这次当成新增学习
- **AND** 上报 HTTP MUST 已返回，MUST NOT 同步等待写回完成

#### Scenario: 空集合表示全部开启

- **WHEN** 客户端上报关闭集合为空
- **THEN** Go MUST 将该宝宝关闭根集合写成空列表
- **AND** MUST NOT 仅因该次上报改写 Pro pending

#### Scenario: CUD 后由 Go 写回 Pro pending

- **WHEN** 有效 Pro 宝宝成功新增、修改或删除历史
- **THEN** Go MUST 仍异步取数并写回
- **AND** CUD 当下 MUST 先作废 Pro pending

#### Scenario: 读取失败按全部开启继续写回

- **WHEN** 写回前关闭集合 Redis 读取失败，且 prediction 已返回可用 JSON
- **THEN** Go MUST 视为全部根推演开启并继续写回
- **AND** MUST NOT 仅因该次读取失败把展示标为失败

## MODIFIED Requirements

### Requirement: 关闭推演根 SHALL 只从 Pro 推送出口拿掉

Go MUST 按宝宝读取关闭推演根集合。成功写回时，展示快照 `events` 与 `alerts` MUST 保留关闭根已算出的结果。Pro pending、延时叫醒、fire 匹配与切轨补发 MUST 去掉这些根；非合并根 MUST 同时去掉全部子桶。关闭预约根 MUST NOT 进入 Pro pending。进行中 `activeEtas` MUST NOT 仅因关推演而删除。

#### Scenario: 关闭根不进 pending

- **WHEN** 用户关闭某非合并根推演，且该根子桶本可给出正 `nextAt`
- **THEN** 随后成功写入的 Pro pending MUST NOT 含这些子桶
- **AND** 展示 `events` MUST 仍可含这些子桶的正 `nextAt`

#### Scenario: 关闭根告警仍留在展示

- **WHEN** 某根推演已关闭，且该根按裁定后展示时刻仍构成节律告警
- **THEN** 展示快照 `alerts` MUST 仍可含该根告警

### Requirement: Pro Live Activity 临近候选 SHALL 使用已过滤 pending

选用 Pro 时，统一 Live Activity 的临近预测候选 MUST 读取 Pro pending，MUST NOT 直接把展示快照 `events` 当作临近候选。关闭推演根 MUST NOT 仅因仍留在展示快照而进入 Imminent Live Activity。进行中项仍按既有 active-eta 规则处理。

#### Scenario: 关闭根不上 Pro 锁屏候选

- **WHEN** 某根推演已关闭，展示快照仍含该根未来 `nextAt`，且该时刻已进入临近窗
- **THEN** Pro Live Activity 临近候选 MUST NOT 含该根
- **AND** 其它开启根若已在 pending 且进窗，MUST 仍可进入候选

#### Scenario: pending 空时不拿展示根补锁屏

- **WHEN** 选用 Pro 且 Pro pending 为空，展示快照仍含关闭根或开启根数字
- **THEN** Live Activity MUST NOT 改用展示 `events` 作为临近候选
