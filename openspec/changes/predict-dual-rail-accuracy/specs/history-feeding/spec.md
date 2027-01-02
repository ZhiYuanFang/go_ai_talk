# Spec Delta

## ADDED Requirements

### Requirement: History SHALL persist independent Pro expect columns

History 域 MUST 为历史行持久化与基础 `expectStartTime` / `expectEndTime` / `expectAmount` 相互独立的 Pro 预计列：`proExpectStartTime`、`proExpectEndTime`、`proExpectAmount`（JSON lowerCamelCase，库列可空）。这些字段 MUST NOT 复用基础 expect 列。list/get 与 History WS/SSE 在非空时 MUST 回传已存 Pro 预计。启动 MUST 幂等补齐缺列。

#### Scenario: 新增后 Pro 列可为空

- **WHEN** 客户端新增一条历史且 body 不含 Pro 预计
- **THEN** 服务端 MUST 在其它字段合法时成功落库
- **AND** 该行 Pro 预计 MUST 可为空

#### Scenario: 已存 Pro 预计随 list 回传

- **WHEN** 某行已有正 `proExpectStartTime`
- **THEN** 随后 list/get 与 WS 更新 MUST 回传同一 `proExpectStartTime`

### Requirement: Ordinary history writes SHALL ignore client Pro expect fields

普通 add/update、batch CRUD 与 `POST /device/history/api/event/expect-batch` MUST 忽略请求体中的 Pro 预计字段，MUST NOT 用它们写入或覆盖已存 Pro 列。基础 expect 的既有落库与冻结规则 MUST 保持不变。服务端时间轴重放 MUST 是 Pro 列的写者。

#### Scenario: add 误带 Pro 预计不落库

- **WHEN** 客户端 add body 含 `proExpectStartTime`
- **THEN** 服务端 MUST NOT 因该字段写入 Pro 列
- **AND** 基础 `expectStartTime` 若同时合法传入，MUST 仍按既有规则落库

#### Scenario: expect-batch 不改 Pro 列

- **WHEN** 合法 expect-batch 更新某行基础 `expectStartTime`
- **THEN** 该行已存 Pro 预计 MUST 保持不变

#### Scenario: 普通 update 不覆盖 Pro 列

- **WHEN** 某行已有 `proExpectStartTime`，客户端 update 仅改 `endTime` 且 body 误带 Pro 预计
- **THEN** 库中 `proExpectStartTime` MUST 保持重放写入前的值，直到随后的服务端重放改写它

### Requirement: History CUD SHALL restamp Pro expects on the prediction-bucket timeline

历史新增、修改或删除成功后，系统 MUST 异步按预测桶重放并写回受影响行的 Pro 预计。合并预测根下各子事件 MUST 同桶；非合并 MUST 按叶子分桶。桶内 MUST 按实际开始时刻排序，同时刻再按 id。预约根 MUST 跳过。桶内第一条 MUST 省略 Pro 预计。其余行 MUST 用该条之前的前缀窗推理结果打戳。

#### Scenario: 桶首省略 Pro 预计

- **WHEN** 某预测桶按时间序只有一条非预约记录，且随后完成 Pro 重放
- **THEN** 该行 `proExpectStartTime` MUST 为空

#### Scenario: 第二条用前驱前缀打戳

- **WHEN** 同桶已有更早一条记录，随后为第二条完成 Pro 重放且前缀推理给出正开始预计
- **THEN** 该行 MUST 写入该次前缀推理的 Pro 开始预计
- **AND** MUST NOT 使用该条自己发生之后的历史

#### Scenario: 预约桶不打 Pro 间隔戳

- **WHEN** 预约根下新增或补记一条记录
- **THEN** 系统 MUST NOT 为该预约桶写入 Pro 间隔预计

### Requirement: History mutation SHALL cascade restamp later Pro rows

补记插入时间轴中间、修改开始时刻或事件、或删除记录成功后，同桶中该变更点及其后续行的 Pro 预计 MUST 连锁重算。近 7 日窗内该桶仍缺 Pro 戳的更早行 MUST 按各自前缀补算。CRUD HTTP MUST NOT 等待重放完成。无有效 Pro、无当前模型或前缀推理失败时，对应行 Pro 戳 MUST 留空，MUST NOT 用基础 expect 回填。

#### Scenario: 中间补记连锁重算后续行

- **WHEN** 同桶已有早晚两条带 Pro 戳的记录，用户在两者之间补记一条并成功落库
- **THEN** 系统 MUST 为补记行及其后的原后续行重算 Pro 预计
- **AND** 补记行自身 MUST 按插入后的时间序取得前缀戳

#### Scenario: CRUD 返回不等待重放

- **WHEN** 有效 Pro 宝宝成功新增一条非预约历史
- **THEN** 新增 HTTP MUST 已返回
- **AND** MUST NOT 同步等待该行 Pro 预计写完

#### Scenario: 推理失败不拿基础戳填 Pro

- **WHEN** 某行基础 `expectStartTime` 已有值，但本次 Pro 前缀推理失败
- **THEN** 该行 Pro 预计 MUST 保持空或被清空
- **AND** MUST NOT 把基础 `expectStartTime` 写入 Pro 列

### Requirement: App SHALL expose Pro-rail predict accuracy read APIs

已登录客户端 MUST 能调用 `GET /device/history/api/predict-accuracy` 与 `GET /device/history/api/predict-accuracy/day`。Pro 轨 MUST 接受 `rail=pro`；总览 MUST 含 `deviceNo`，日明细 MUST 另含 `rootEventId` 与上海自然日 `day`。鉴权与绑机校验 MUST 与既有 App 历史读接口一致。未登录 MUST 拒绝。这两个 GET MUST 只读已存戳，MUST NOT 触发重放或重训。

#### Scenario: Pro 总览返回七日卡

- **WHEN** 合法 Bearer 请求 `GET /device/history/api/predict-accuracy?deviceNo=&rail=pro`
- **THEN** 响应 MUST 含 `timezone`、`days` 与 `cards`
- **AND** 每张卡 MUST 含 `rootEventId`、`title` 与与 `days` 等长的 `dailyPercents`

#### Scenario: 日明细返回样本列表

- **WHEN** 合法 Bearer 请求 Pro 日明细且该根该日有合格样本
- **THEN** 响应 MUST 含 `samples`
- **AND** 每条 MUST 含 `historyId`、`eventId`、预计开始、实际开始与合成分 `score`

#### Scenario: 准确率 GET 不触发重放

- **WHEN** 客户端拉取 Pro 准确率总览或日明细
- **THEN** 系统 MUST 只读已存 Pro 预计
- **AND** MUST NOT 因该次 GET 启动 Pro 重放、近窗重训或写回展示键

### Requirement: Pro accuracy SHALL score stored Pro expects with the App composite

Pro 样本 MUST 仅在已存 `proExpectStartTime > 0` 且实际开始有效时合格。`S_time` MUST 在 |实际−预计|≤1800 秒为 100、≥7200 秒为 0，中间线性。有用量或时长维时合成分 MUST 为 `0.7*S_time+0.3*S_qty`，否则 MUST 仅为 `S_time`。日 % MUST 为当日合成分均值四舍五入。归日 MUST 用实际开始的 `Asia/Shanghai` 自然日。近窗 MUST 含今天共 7 日。MUST NOT 用基础预计充当 Pro 样本。

#### Scenario: 无 Pro 戳不计样本

- **WHEN** 某行仅有基础 `expectStartTime`，没有正 `proExpectStartTime`
- **THEN** Pro 准确率 MUST NOT 将该行计入任何日

#### Scenario: 无样本日为 null

- **WHEN** 某根在窗口某日零条合格 Pro 样本
- **THEN** 该日 `dailyPercents` MUST 为 null
- **AND** MUST NOT 返回 `0` 冒充有样本

#### Scenario: 时间满分窗计入日百分比

- **WHEN** 某日某根仅有一条合格 Pro 样本，且 |实际开始−预计开始|≤1800 秒、无量维
- **THEN** 该日对该根的日 % MUST 为 `100`
