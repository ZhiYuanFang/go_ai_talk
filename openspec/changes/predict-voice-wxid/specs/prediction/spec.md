# Spec Delta

## ADDED Requirements

### Requirement: 语音预测问答 MUST 按握手 wx 的已存选用读轨

经 `/voice/chat/ws` 进入的预测问答，在意图请求带正 `wxId` 时，内部 imminent / active-eta GET MUST 按该 wx 当前已存选用读基础轨或 Pro 轨。无正 `wxId` 时 MUST 读基础轨。选用 Pro 且该轨格子为空时 MUST NOT 用基础轨回填。开通 Pro 或开通小智 MCP MUST NOT 自动改写该 wx 的选用。

#### Scenario: 小智绑定账号选用 Pro

- **WHEN** 小智对话握手带绑定 wx，该 wx 已选用 Pro 且权益有效，Pro 待办已有该事件 `nextAt`
- **THEN** 语音预测回答 MUST 使用该 Pro 时刻
- **AND** MUST NOT 改用基础轨同一事件时刻

#### Scenario: App 登录语音未选用 Pro

- **WHEN** App 语音握手注入的 wx 持有有效 Pro 但当前选用为基础
- **THEN** 语音预测回答 MUST 使用基础轨数据

#### Scenario: 无 wx 的语音仍基础轨

- **WHEN** chat WS 握手没有正 wx
- **THEN** 预测问答 MUST 读基础轨
- **AND** MUST NOT 因该宝宝存在其他 Pro 账号而改返 Pro 轨
