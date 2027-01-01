# Spec Delta

## ADDED Requirements

### Requirement: 事件 options 与列表 MUST 附带影响本事件的事件

凡返回事件字典项的 App/内部 options 与后台列表路径，MUST 包含 `influenceEventIds`。字段缺失 MUST 被消费方视为空数组。该字段 MUST 与事件字典持久化名单一致，供 Pro 机器学习判断跨事件影响。

#### Scenario: 预测侧可从 options 读到名单

- **WHEN** 消费方请求历史事件 options，且某叶子已保存非空影响名单
- **THEN** 响应列表中对应项 MUST 包含相同的 `influenceEventIds`

#### Scenario: 缺字段视为空名单

- **WHEN** 某事件 options 项缺少 `influenceEventIds`
- **THEN** 消费方 MUST 视该事件影响名单为空
- **AND** MUST NOT 把缺字段解释为全部事件都影响它

### Requirement: Pro 跨事件影响 SHALL 只按影响本事件的事件判断

对某个预测叶子，学习、推理特征、钉扎量、中间样本以及该叶原因与进行中 ETA 原因中的其它事件，MUST 只看见该叶子自身，以及该叶子 `influenceEventIds` 所列出的事件。空名单时 MUST 只看见自身。系统 MUST NOT 再因混合历史默认让所有事件互相进入该叶特征或原因影响。有子根出口仍按既有胜出叶规则给出；推理该胜出叶时 MUST 使用该胜出叶自己的名单。

#### Scenario: 空名单时睡眠看不见配方奶

- **WHEN** 睡眠叶影响名单为空，该宝宝最近有配方奶用量，随后推理睡眠
- **THEN** 该次睡眠推理特征 MUST NOT 含这次配方奶用量或配方奶记录
- **AND** MUST 仍能使用睡眠自身的历史

#### Scenario: 已配置名单后睡眠能看见配方奶

- **WHEN** 睡眠叶 `influenceEventIds` 含配方奶，该宝宝最近有配方奶用量，随后推理睡眠
- **THEN** 该次睡眠推理特征 MUST 能含这次配方奶用量
- **AND** MUST NOT 因此让未列入名单的其它事件进入该次睡眠特征

#### Scenario: 未列入名单的记录不进入原因影响

- **WHEN** 某叶上次开始之后又记下一条未列入该叶影响名单的其它事件，且该叶推理成功并给出原因
- **THEN** 该条原因的影响事件 MUST NOT 把这条未列入记录当作影响本叶的其它事件

### Requirement: 变更影响本事件的事件 MUST NOT 触发重训

管理员成功新增或更新事件的 `influenceEventIds` 后，系统 MUST 重建事件选项缓存，MUST NOT 因此对任一宝宝启动 Pro 首训、重建或异步重训。下一次既有 train、infer、deliver 或历史 CUD 学习时，MUST 按当时目录中的最新名单过滤特征。

#### Scenario: 只改名单不训推

- **WHEN** 运维只更新某事件的影响名单且保存成功
- **THEN** 系统 MUST NOT 因这次保存向 prediction 发起该宝宝或全部宝宝的训练或推理送达
- **AND** 随后事件 options MUST 返回新名单

#### Scenario: 下一次既有推理使用新名单

- **WHEN** 某叶影响名单刚被更新，随后因历史 CUD、快照刷新或其它既有路径发生一次 Pro 推理
- **THEN** 该次推理 MUST 按更新后的名单过滤跨事件特征
