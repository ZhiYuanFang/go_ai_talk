# Design

## Context

见 `proposal.md`。基础轨：Flutter PUT `voice:predict:pending:{deviceNo}` 与 active-eta；history CUD 删基础 imminent 且不 Refresh LA；推送/LA 按 device 扇出全部绑定 wx。`predict_capability_pro` 已有对人开通与 `predict_pro_entry`。Go 当前不调用 `python-prediction`。最近 30 条非预约样本宜走 `GET /device/history/api/v2/list` 用 `page`+`pageSize` 分页取历史（`pageSize` 上限 100；若传 `limit` 则 page 被固定为 1，MUST NOT 用单次 limit 当全量源），列表行不含 `isAppointment`，须按事件目录去掉预约后，再按 `start_time` 新到旧取最近 30 条。`feeding-day-stats` 只提供按日条数且计入预约，不能单独充当 30 条或训练样本源。产品要求两轨业务解耦、只共享历史事实；去重与限流按轨分开；切换后立刻对齐新轨。

## Goals / Non-Goals

**Goals:**
- 双 Redis 轨；Go 权威写 Pro。
- 用户显式切换基础/Pro；服务端记下选用。
- 按 wx 选用轨：推送、LA Refresh、内部 GET、App 快照。
- 去重、1 分钟闸、延时队列按轨隔离。
- 切换接受后立即投影并补发进窗提醒。
- CUD 立刻作废双轨 imminent；开通驱动 prediction 训推。

**Non-Goals:**
- 不替换基础 PUT。
- 不把 Pro 变成推送发送资格门禁。
- 不改 `predict-pro-idea` 社交墙语义。
- 不把预约事件纳入间隔模型。
- 不新增基础/Pro 两个 Go 微服务。
- 不把 Pro 节律告警写入临近推送或 Live Activity（告警仍只在 App 快照/近窗卡）。

## Decisions

1. **同进程按轨分模块，不拆微服务**  
   基础轨与 Pro 轨都落在既有 voice-service：分键、分 MQ、分去重、分限流、分读写函数。history-service 继续做统一 LA Refresh，但按 wx 选用读对应轨。push-service 只送达。`python-prediction` 只做 Pro 训推。理由：两轨都要列绑定、查 history 闸、调 push、投影 LA；拆两个 Go 进程会复制这些契约，还要新增 CI/ACR。备选「一轨一微服务」否决。

2. **键隔离**  
   基础键保持现状。Pro 使用独立 cachekit 键，例如 `voice:predict:pro:pending:{deviceNo}`、`voice:predict:pro:active-eta:{deviceNo}`、`voice:predict:pro:alerts:{deviceNo}`。去重键例如 `(wxId, rail, eventId)`。1 分钟闸例如 `(wxId, rail)`。Flutter 基础 PUT 不得碰到 Pro 键。

3. **选用由独立接口声明并持久化**  
   App `PUT /device/api/predict/rail`（或等价路径）提交 `basic|pro`。选 `pro` 时该 wx MUST 持有时间有效的 `predict_capability_pro`。无记录默认 `basic`。普通业务请求不再靠每请求头改写选用，避免在途旧请求覆盖新选用。`X-Predict-Rail` 若保留，仅作声明辅助，权威以该次成功写入的选用记录为准。推送、LA、内部 GET 读已存选用。有 Pro 权益 MUST NOT 自动切到 Pro。

4. **内部 GET 增加可选 `wxId`**  
   有正 `wxId` 时按该 wx 已存选用（并复核 Pro 仍有效）读对应轨；无 `wxId` 读基础轨。talk 只传 `wxId`，不查 cash。App 快照：`GET /device/api/predict/pro/snapshot?deviceNo=`，仅当该 wx 当前选用为 Pro 且权益有效时返回。

5. **LA Refresh 按 wx 投影**  
   `RefreshBabyLiveActivity` 对每个绑定 wx 按已存选用取 imminent 与 active-eta。CUD 不 Refresh。基础 PUT、Pro 待办/ETA 重写、显式切换、到期回退、MQ 到点触发 Refresh。Pro 用户继续 PUT 基础列表，供同宝宝基础账号；该 PUT 触发的 Refresh 对 Pro wx 仍投影 Pro 键。

6. **MQ、按轨去重与按轨限流**  
   Pro 写入后投递可区分的延时消息。消费先按消息所属轨对账，再按目标 wx 已存选用决定是否发送。历史闸与进行中闸按宝宝事实，两轨共用。去重和 1 分钟闸按轨，同一 wx 从基础切到 Pro 后允许再发一轮 Pro 提醒。

7. **切换补发**  
   选用写入成功且轨发生变化后：Refresh 该宝宝 LA；扫描新轨待办中已进窗项，只对该 wx 走与到点相同的发送路径。iOS 仍走 Live Activity。切回基础对称处理。新轨待办为空则不回填另一轨时刻。

8. **CUD 编排**  
   history 提交成功 → 立刻作废基础与 Pro imminent → 若存在有效 Pro 绑定 → HTTP 调 prediction 按最近 30 条非预约 infer → 推理成功则整表写 Pro 键（并入预约约定项）并 Refresh。MUST NOT 等待满 30 条新增后的后台重训。推理失败时 Pro 键保持空，MUST NOT 用基础结果回填。重训成功后等下一次 infer。

9. **预约并入两轨待办**  
   预约 `nextAt` 来自既有 `appointment/next`。基础轨继续由 Flutter PUT 带上。Go 写 Pro 待办时合并当前有效预约项，使 Pro 账号提醒不丢约定时刻。间隔模型仍不输出预约。

10. **样本、首训与开通门槛**  
    30 条指该宝宝按发生时刻新到旧的最近非预约历史，跨事件合计，不含预约。开通、试用、建单、邀请除 `predict_pro_entry` 外，非预约历史 MUST ≥ 30 条。训练与推理都只用当时最近 30 条非预约。首训在满 30 条且尚无模型时立即进行。此后每次 CUD 仍立即 infer。距上次成功训练又新增满 30 条非预约时，prediction 后台静默重训：不挡 history 写入、不挡本次 infer、不单独 Refresh。修改/删除仍立即 infer，但不计入「新增 30 条」。开通成功后默认仍为基础选用。

11. **开通/到期**  
    cash 试用/支付/邀请成功后，若该宝宝模型缺失则触发首训。权益过期后该 wx 立即回基础，Refresh 并按基础轨补发进窗项。模型文件可保留。

12. **部署**  
    Go `.env` 增加 `PYTHON_PREDICTION_URL`。gateway-app 登记 snapshot 与 rail 选用路由。不新增 Go 服务清单项。

## Risks / Trade-offs

- [同机双轨推送时刻不同] → 产品要求；文案按该 wx 选用轨对账到的 `nextAt`。  
- [切换后短时间连收基础与 Pro 提醒] → 产品确认允许；各轨自己的去重/限流仍防同轨重复。  
- [CUD 后 pending 已空、基础 PUT 尚未到达] → 与今日 CUD 不刷 LA 一致；基础轨等 PUT，Pro 轨等推理回写后再 Refresh。  
- [prediction 宕机] → Pro 待办保持空，直至下次推理成功；基础轨不受影响。  
- [列表按 id 倒序而非 start_time] → 分页拉取后按发生时刻重排再取最近 30 条非预约；预约标志经事件目录解析。  
- [预约约定与 Flutter 本地缓存短暂不一致] → Go 写 Pro 待办时以服务端当前约定为准。

## Migration Plan

1. 先上 Redis 键、选用接口与内部 GET `wxId`（无 Pro 数据、无选用时行为等同今日基础轨）。  
2. 接通 prediction、Pro 写入、按轨闸与切换补发。  
3. 打开 Flutter 切换、读快照与 CTA。  
回滚：忽略选用接口与 `wxId`，停止 Pro 写入。

## Open Questions

- 无。snapshot 与选用接口挂 voice；alerts 与 Pro 待办分键缓存。告警不进入推送。训练与推理都围绕最近 30 条非预约；每新增 30 条静默重训；修改/删除立即 infer 但不计新增。
