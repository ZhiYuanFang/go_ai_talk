# Design

## Context

见 `proposal.md`。当前 Hub 事件弹窗在 `admin.html` 用竖向勾选列表直接渲染「影响本事件的事件」，`admin-pages.css` 给该列表 `max-height: 220px`。事件弹窗 `max-width: 640px`。行内改色已有 `position:fixed`、高于事件弹窗的浮层。提交仍走既有 multipart `influenceEventIds`。候选规则与名单字段由已实现的 `event-influence-allowlist` 提供。

## Goals / Non-Goals

**Goals:**
- 收起态看见已选 logo 与名称。
- 点击后用浮层网格多选。
- 选择器内 logo 与占位固定宽高。
- 关闭浮层后已选 id 仍可提交。

**Non-Goals:**
- 不改事件 API、库列、缓存或 Python 过滤。
- 不改候选集合规则。
- 不改事件表行内 Logo/色调交互。
- 不把选择器做成第二个完整 modal。

## Decisions

1. **收起态用已选 chips，点击「选择」开浮层**  
   打开新增/编辑弹窗时只渲染已选图与选择按钮，不渲染候选网格。备选：面板内向下展开网格。用户已锁定浮层。空名单显示「未选择」。

2. **浮层对齐现有色调浮层，而不是再叠一层 modal**  
   浮层 `position:fixed`，z-index 高于事件弹窗，避免被遮挡。点「完成」或点浮层外关闭。不在打开浮层时提交事件。

3. **已选 id 存在独立内存，不依赖浮层 DOM**  
   当前实现从列表 checkbox 收集 id。浮层关闭后网格会卸掉，因此用内存数组保存当前勾选；打开浮层时按该数组回显；提交时读该数组。关闭浮层不得把名单清成 `[]`。

4. **网格用 CSS grid，logo 盒 32×32**  
   弹窗约 640px，网格 `auto-fill` 约 4～5 列。收起态与网格内 `img` 和占位都写死宽高，`object-fit: contain`。备选继续 24px：偏小，不利于辨认。事件表 Logo 列仍用现有 max 约束，本变更不改列表缩略图。

5. **点格子立刻切换，收起态同步更新**  
   多选不必等「确定」才写入内存。浮层提供「完成」只负责关闭。取消事件弹窗则丢弃本次未提交勾选，与现有取消行为一致。

## Risks / Trade-offs

- [浮层被事件弹窗挡住] → z-index 高于 `.modal`。  
- [关闭浮层后提交变空名单] → 提交读内存已选 id，不读已卸载的 checkbox。  
- [已选很多时收起态变高] → chips 可换行，仍远低于铺开全部候选。  
- [与未归档的 allowlist 规格并存] → 本变更只加交互要求；归档顺序先 allowlist 再本变更。

## Migration Plan

只发 gateway-app 静态页。回滚：恢复竖向常驻列表即可。无需数据迁移。

## Open Questions

无。收起态看已选图、弹出层用浮层，均已按用户决定锁定。
