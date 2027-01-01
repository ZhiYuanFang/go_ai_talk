# Spec Delta

## ADDED Requirements

### Requirement: 影响本事件的事件 SHALL 默认收起并展示已选 Logo

Hub 事件新增与编辑弹窗中的「影响本事件的事件」MUST 默认收起。收起态 MUST 展示当前已选事件的 logo 与名称；无 logo 时 MUST 用与有图相同固定宽高的占位，并仍能识别名称。空名单时 MUST 能看出尚未选择。打开弹窗时 MUST NOT 在编辑面板内直接铺开全部候选。

#### Scenario: 编辑已有名单时收起态看到已选图

- **WHEN** 运维打开已保存影响名单的事件编辑弹窗，且名单含「配方奶」
- **THEN** 收起态 MUST 展示「配方奶」的 logo（若有）与名称
- **AND** 编辑面板 MUST NOT 直接列出全部候选

#### Scenario: 新增默认收起且尚未选择

- **WHEN** 运维打开新增根事件或新增子事件弹窗
- **THEN** 「影响本事件的事件」MUST 为收起态
- **AND** MUST 能看出尚未选择任何影响事件

### Requirement: 影响事件候选 SHALL 经点击后以浮层网格打开

运维 MUST 点击选择入口后才打开候选列表。候选列表 MUST 以浮层出现，MUST NOT 作为编辑面板内的常驻列表。浮层内候选 MUST 以网格排列。每一格 MUST 同时展示该候选事件的 logo 与事件名。候选集合 MUST 仍为全部子事件与无子根，MUST NOT 含有子根，MUST NOT 含当前正在编辑的事件自身。

#### Scenario: 未点击时不出现候选网格

- **WHEN** 运维打开新增或编辑事件弹窗且尚未点击选择入口
- **THEN** 页面 MUST NOT 展示影响事件候选网格

#### Scenario: 点击选择后浮层网格打开

- **WHEN** 运维在事件弹窗中点击「影响本事件的事件」选择入口
- **THEN** 页面 MUST 打开浮层
- **AND** 浮层内 MUST 以网格展示候选，每格含 logo（若有）与名称

#### Scenario: 浮层仍排除有子根与自身

- **WHEN** 字典含有子根「喂养」、其子事件「配方奶」，且运维正在编辑「配方奶」并打开影响事件浮层
- **THEN** 网格 MUST 含其它子事件与无子根
- **AND** MUST NOT 含「喂养」
- **AND** MUST NOT 含「配方奶」自身

### Requirement: 影响事件选择器 Logo SHALL 固定宽高且勾选立刻回写收起态

收起态已选图、浮层网格 logo 与无图占位 MUST 使用固定宽高，MUST NOT 随原图比例改变盒子尺寸。运维在浮层中勾选或取消后，当前选择 MUST 立刻反映到收起态已选图。关闭浮层后，当前勾选 MUST 保持，提交新增或编辑时 MUST 仍把该勾选写入 `influenceEventIds`。

#### Scenario: 有图与无图占位盒子同大

- **WHEN** 浮层网格同时含有 logo 的事件与无 logo 的事件
- **THEN** 两者展示盒 MUST 为相同固定宽高

#### Scenario: 浮层勾选后收起态更新

- **WHEN** 运维在浮层勾选「母乳」与「配方奶」并关闭浮层
- **THEN** 收起态 MUST 展示这两项的 logo（若有）与名称
- **AND** 随后成功保存后该事件 `influenceEventIds` MUST 含这两个 id

#### Scenario: 关闭浮层不清空已选

- **WHEN** 某事件编辑弹窗已选非空影响名单，运维打开浮层后关闭且未改勾选
- **THEN** 收起态已选图 MUST 仍为关闭前内容
- **AND** 提交时 MUST NOT 把 `influenceEventIds` 写成空数组
