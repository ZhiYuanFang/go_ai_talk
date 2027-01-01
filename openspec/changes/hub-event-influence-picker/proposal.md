# Proposal

## Why

Hub 事件新增/编辑弹窗把「影响本事件的事件」候选一次性竖向铺开，候选一多就会把父事件、Logo、色调和提交按钮挤出可视区。运营需要收起态就能看见已选事件的 logo，点选后再用浮层网格勾选，减少面板高度占用。

## What Changes

- 事件弹窗中「影响本事件的事件」默认收起。收起态 MUST 展示当前已选事件的 logo（无 logo 时用固定占位）与名称；空名单 MUST 能看出尚未选择。
- 运维 MUST 点击选择入口后才打开候选列表。候选 MUST 以浮层出现，MUST NOT 在编辑面板内直接铺开全部选项。
- 浮层内候选 MUST 以网格排列，以降低高度占用。每一格 MUST 展示该事件 logo 与名称；logo 与无图占位 MUST 使用相同的固定宽高。
- 点选后当前勾选 MUST 立刻反映到收起态已选图。提交新增或编辑时仍把当前勾选写入既有 `influenceEventIds`。
- 候选集合、排除自身与有子根、空名单语义、行内改色/换 Logo 保留名单，均沿用既有影响名单约定。本变更不改后端字段、不改 Python 过滤、不触发重训。

## Capabilities

### New Capabilities

（无。选择交互归入既有 Hub 事件管理。）

### Modified Capabilities

- `admin-hub`：事件弹窗影响名单改为收起态展示已选 logo，点击后以浮层网格多选；选择器 logo 固定宽高。

## Impact

- `resource/public/admin.html`、`resource/public/admin-pages.css`：收起摘要、选择入口、浮层网格、固定 logo 盒、关闭浮层后仍保留已选 id。
- 不改 `POST /device/admin/api/event/add|update`、事件 list/options、库列或 Redis 缓存结构。
- 依赖 `event-influence-allowlist` 已落地的 `influenceEventIds` 字段与候选规则；该 change 尚未归档时，本变更以当前 Hub 实现为基线改交互。
- 需重部署：gateway-app（静态页）。device-service 与 python-prediction 不必因本变更重部署。
- Flutter 无需发版。
