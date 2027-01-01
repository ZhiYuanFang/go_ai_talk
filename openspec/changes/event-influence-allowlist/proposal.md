# Proposal

## Why

Pro 机器学习现在把混合历史里的其它事件一律当作互相影响：预测睡眠也能看见配方奶，原因里也会抽出任意其它记录。运营需要按事件声明「哪些事件影响本事件」，让学习和推理只看这份名单，而不是继续默认全可见。

## What Changes

- 事件字典为每一个事件增加字段「影响本事件的事件」，持久化为可多选的事件 id 列表。新建或未配置时默认空名单。
- Hub 事件新增/编辑弹窗提供多选：选项为全部子事件以及无子根；每项展示该事件 logo 与事件名。MUST NOT 把当前正在编辑的自身放进选项。空选表示本事件不受其它事件影响。
- 事件列表、内部/历史 options 与 Redis 事件缓存 MUST 带回该字段。行内改色、改 Logo 等局部更新 MUST 保留已保存名单。删除某事件后，其它事件名单中对该 id 的引用 MUST 去掉。
- **BREAKING**（Pro 跨事件可见性）：Python 对某个预测叶子学习、推理、中间样本与原因/ETA 影响，MUST 只把「该叶子自身 + 该叶子配置的影响本事件的事件」视为可见。空名单 MUST 只看自身。MUST NOT 再按现状让所有事件互相进入该叶特征。
- Hub 保存名单成功后 MUST 只重建事件缓存，MUST NOT 因此触发该宝宝或全部宝宝重训。下一次既有 train/infer/deliver 或历史 CUD 重建时再按新名单学习。推理读取目录时 MUST 使用最新名单做特征过滤。
- 预约事件、进度预警按根合计、Go 写回 1 小时裁定、Flutter 展示契约，本变更不改。

## Capabilities

### New Capabilities

（无。事件影响名单归入既有事件字典、Hub 与预测域。）

### Modified Capabilities

- `history-feeding`：事件表持久化影响名单；options/list/缓存带回该字段；删除后清理引用。
- `admin-hub`：事件新增/编辑多选「影响本事件的事件」，选项含全部子事件与无子根，并展示 logo 与名称。
- `prediction`：事件 options 附带影响名单；Pro 跨事件影响只按该名单判断；改名单不触发重训。

## Impact

- `internal/model/entity/event.go`、DAO/DO、`internal/services/device` 启动补列、Add/Update/Delete、事件缓存重建与 `eventListFields`。
- `POST /device/admin/api/event/add|update` multipart 增加名单字段；`GET /device/admin/api/event/list` 与 `GET /device/history/api/event/options`（及内部 options）返回 `influenceEventIds`。
- `resource/public/admin.html`：弹窗多选与行内更新保留名单。
- 兄弟仓 `python_ai_talk`：`prediction/catalog.py`、`trainer.py`、`reason.py` 按名单过滤特征、钉扎、中间样本与原因影响。Go 不实现 ML。
- 需重部署：device-service、gateway-app（静态页）；python-prediction 由兄弟仓发布。Flutter 无需为该字段发版。
- 不新增 App HTTP 路径。上线后既有事件空名单即只看自身，跨事件互相影响会立刻从特征里拿掉；已学权重要等到下一次自然重建才按新名单重学。
