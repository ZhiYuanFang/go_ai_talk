# Tasks

## 1. 事件字典持久化与读出影响名单

- [x] 1.1 启动时幂等补上 `event.influence_event_ids`（默认 `[]`），实体/DAO/DO/`eventListFields` 映射 `influenceEventIds`。启动后查 information_schema 确认列存在，新建事件读出空数组
- [x] 1.2 Add/Update 接受并校验名单：只保留现存子事件或无子根、去掉自身与非法 id；更新未提交该字段时保留原名单。用新增空名单、更新两个合法 id、更新省略字段三次读写核对
- [x] 1.3 删除事件后从其余行名单去掉该 id，再重建事件缓存。先让事件 A 引用 B，删除 B 后 A 的 options/list 不再含 B
- [x] 1.4 `GET /device/admin/api/event/list`、`GET /device/history/api/event/options` 与内部 options 均返回 `influenceEventIds`；旧缓存重建后与库一致。缺字段消费按空数组的约定写进接口核对

## 2. Hub 事件弹窗多选

- [x] 2.1 `admin.html` 新增/编辑弹窗增加「影响本事件的事件」多选，默认全不选；每项展示候选 logo 与名称。打开新增与编辑各一次，确认标签、空默认与回显
- [x] 2.2 选项含全部子事件与无子根，不含有子根、不含自身。用「喂养/配方奶」与无子根「洗澡」核对选项集合
- [x] 2.3 保存勾选后列表 `influenceEventIds` 与勾选一致；行内改色或换 Logo 后名单保持不变
- [x] 2.4 确认事件保存成功后没有向 prediction 发起训推或全量重训；事件 options 已是新名单

## 3. Python 按名单过滤跨事件影响

- [x] 3.1 兄弟仓目录加载 `influenceEventIds`；缺字段视为空。用含/不含该字段的 options 夹具核对可见集合为自身加名单
- [x] 3.2 按叶构造特征：tape 只用可见事件最近记录；全局钉扎槽保留，不可见事件用量/用时为 0。空名单睡眠特征不含配方奶量；名单含配方奶时睡眠能看见该量
- [x] 3.3 中间样本与原因/ETA 影响只接受可见其它事件。睡眠名单不含尿布时，尿布中间记录不补睡眠中间样本，原因影响列表也不出现该尿布
- [x] 3.4 30 条门槛与混合 ML 窗保持现状；特征维不随名单变化；本次不因改名单升模型版本或扇出重训。用维数核对与一次「只改 options 名单」的推理路径确认

## 4. 集成核对

- [ ] 4.1 发版后打开 Hub 事件管理：多选、回显、无子根可选、行内改色保留名单均可核对。记录需重部署：device-service、gateway-app、python-prediction

## Workflow follow-up

- 发版顺序：先 device-service，再 gateway-app 静态页，再 python-prediction。
- apply 收尾列出需重部署进程：device-service、gateway-app、python-prediction。
- 归档前将本 change 的 delta 合并进主规格，然后删除 `openspec/changes/event-influence-allowlist/`。
- 兄弟仓 `python_ai_talk` 需同步改 prediction 规格中「混合全可见 / 钉扎对所有叶子可见」后再发版。
