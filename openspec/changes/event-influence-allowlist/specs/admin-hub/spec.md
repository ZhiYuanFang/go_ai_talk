# Spec Delta

## ADDED Requirements

### Requirement: 事件弹窗 SHALL 可多选影响本事件的事件

Hub 事件管理页（`resource/public/admin.html`）在新增与编辑事件弹窗中 MUST 提供「影响本事件的事件」多选。运维 MUST 能同时勾选多个选项，也 MUST 能全部不选。标签文案 MUST 使用「影响本事件的事件」或等价中文，MUST 表达「这些事件影响正在编辑的事件」。提交新增或编辑时 MUST 把当前勾选经既有 multipart 管理接口写入 `influenceEventIds`。

#### Scenario: 编辑已有名单时回显勾选

- **WHEN** 运维打开已保存影响名单的事件编辑弹窗
- **THEN** 多选控件 MUST 勾上该名单中的事件

#### Scenario: 新增默认全部不选

- **WHEN** 运维打开新增根事件或新增子事件弹窗
- **THEN** 「影响本事件的事件」MUST 默认全部不选

#### Scenario: 保存勾选后列表可读

- **WHEN** 运维勾选两个选项并成功保存
- **THEN** 随后事件列表中该行 `influenceEventIds` MUST 含这两个 id

### Requirement: 影响事件多选选项 SHALL 为子事件与无子根并展示 Logo 与名称

多选选项 MUST 包含当前字典中全部子事件，以及全部无子根。选项 MUST NOT 包含有子节点的根，MUST NOT 包含当前正在编辑的事件自身。每一选项 MUST 同时展示该候选事件的 logo 与事件名；无 logo 时 MUST 仍能识别名称。预约事件若属于子事件或无子根，MAY 出现在选项中。

#### Scenario: 无子根出现在选项中

- **WHEN** 字典含无子根「洗澡」，且运维正在编辑其它事件
- **THEN** 多选选项 MUST 含「洗澡」，并展示其 logo（若有）与名称

#### Scenario: 有子的根不出现在选项中

- **WHEN** 字典含有子根「喂养」及其子事件「配方奶」
- **THEN** 多选选项 MUST 含「配方奶」
- **AND** MUST NOT 含有子根「喂养」

#### Scenario: 编辑时不出现自身

- **WHEN** 运维编辑叶子「配方奶」
- **THEN** 多选选项 MUST NOT 含「配方奶」自身

### Requirement: 行内色调与 Logo 更新 SHALL 保留影响本事件的事件

事件管理页行内改色、行内更换 Logo 等局部更新 MUST 继续提交该行当前已保存的 `influenceEventIds`。MUST NOT 因只改色或只换图而清空影响名单。

#### Scenario: 改色后名单不变

- **WHEN** 某事件已保存非空影响名单，运维仅通过行内色调确认保存新颜色
- **THEN** 更新成功后该事件 `influenceEventIds` MUST 仍为改色前内容
