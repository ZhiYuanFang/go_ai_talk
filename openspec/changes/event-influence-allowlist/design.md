# Design

## Context

见 `proposal.md`。事件字典在 `event` 表，Hub 管理在 `admin.html` 弹窗 multipart 新增/更新。Python 每次 train/infer/deliver 都会 `EventCatalog.load()` 拉 `GET /device/history/api/event/options`。当前 `build_features` 把最近 `FEATURE_TAPE`（32）条混合记录和全部钉扎量交给每一个预测叶子；时刻头还在该叶两次发生之间的任意其它记录上补中间样本；`reason.py` 的 leave-one-out 也会抽任意其它行。Go 写回、进度预警按根合计、1 小时裁定都不做跨事件 ML。

## Goals / Non-Goals

**Goals:**
- 每个事件可配置「影响本事件的事件」，Hub 多选带 logo 与名称。
- Python 按预测叶子自己的名单过滤跨事件可见性。
- 改名单只刷新事件缓存，不重训。
- 特征维保持全局钉扎槽，避免每个叶子一套长度。

**Non-Goals:**
- 不改 Flutter 字段、基础轨、预约时刻、进度预警口径。
- 不因改名单扇出全部宝宝重建。
- 不把有子根放进多选选项。
- 不在 Go 里做机器学习过滤。

## Decisions

1. **列存 JSON 文本，JSON 暴露 id 数组**  
   库列 `influence_event_ids`，默认 `[]`。HTTP/实体字段 `influenceEventIds` 为数字数组。备选逗号串：解析边界多、和现有 camelCase 数组惯例不一致。缓存继续整行进 Redis。

2. **可见集合 = 自身 ∪ 该叶名单**  
   自身不必勾选。预测只读正在推理的叶子配置；胜出叶用自己的名单，不用父根名单。中间节点与有子根也可保存名单，但 Pro 不按分组根推理。

3. **Hub 选项 = 全部子事件 + 无子根，排除自身**  
   子事件含中间节点。有子根不进选项，避免选一个分组根却对不上叶子历史行。预约事件若是子事件或无子根，允许出现；Python 本就不把预约送进学习。

4. **multipart 用 JSON 字符串或重复字段**  
   实现选一种并在 Hub 与控制器对齐。更新请求若完全未带该字段，保留原名单，这样旧行内改色只要补传现名单或省略字段都不会被清空。新增缺省空数组。非法 id、自身、有子根 id 丢弃后去重；若丢弃后与提交不一致，MAY 仍保存合法子集，MUST NOT 写入不存在 id。

5. **Python 过滤而不是改全局混合窗**  
   ML 窗仍存混合非预约，30 条门槛仍按合计。构造某叶特征时：tape 取该叶可见记录的最近 32 条；钉扎槽仍按全局 pin id 排列，不可见事件的用量/用时填 0。中间样本只在新记录属于该叶可见集合时收集。原因与 ETA 只把可见其它事件当影响候选。这样 `featureDim` 不随名单变化。

6. **改名单不重训，推理仍立刻过滤**  
   事件写路径保持只 `refreshEventOptionsCacheAfterMutate`。下一次 infer/deliver 因每次重载目录，特征立刻按新名单过滤。已拟合权重仍可能带着旧可见性，直到既有 CUD 重建或刷新重训。按用户锁定：不因改配置重训。特征维不变，本次不为此升 `MODEL_VERSION`。

7. **删除时扫其余行去掉被删 id**  
   字典规模小，删成功后扫全表清理引用，再重建缓存。

## Risks / Trade-offs

- [上线即空名单，跨事件影响立刻消失] → 规格已锁定空名单只看自身；运营需尽快按业务勾选。  
- [改名单后权重仍是旧可见性学的] → 推理先按新名单遮特征；权重等下一次自然重建。  
- [先发 Hub、后发 device 列] → 先 device-service 补列，再发静态页。Python 须在 options 已返回新字段后再按名单过滤，否则缺字段会被当成空名单。  
- [行内更新漏传名单] → 后端「未提交则保留」；Hub 行内路径仍显式带回。  
- [兄弟仓 Python 规格仍要求全可见与全钉扎] → `python_ai_talk` 需同主题变更改 prediction 规格后再发版。

## Migration Plan

1. 发 device-service：启动补列，options/list 返回空数组。  
2. 发 gateway-app：Hub 多选。  
3. 发 python-prediction：按名单过滤。部署后下一次既有推理即按空名单或已配名单过滤；不主动全量重训。  
回滚：停用 Python 过滤并忽略新字段后，行为回到全可见；列可留着。

## Open Questions

无。字段名、空名单语义、无子根进选项、改配置不重训，均已按用户决定锁定。
