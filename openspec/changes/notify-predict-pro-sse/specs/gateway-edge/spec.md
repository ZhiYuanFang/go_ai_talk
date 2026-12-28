# Spec Delta

## MODIFIED Requirements

### Requirement: SSE proxy buffering disable MUST be path-scoped

禁用响应缓冲的反代/网关配置（若有）MUST 限定于历史 SSE 路径、App Pro 预测 SSE 路径、Hub Admin Pro 预测 SSE 路径，以及既有商户 SSE 精确路径（或等价精确 location 集合），MUST NOT 以「全局关闭 buffering」作为这些 SSE 的默认部署方式，以免改变其它 HTTP/WS 入口特性。SSE proxy buffering disable MUST be scoped to the documented SSE paths.

#### Scenario: 仅 SSE location 禁缓冲

- **WHEN** 运维按部署清单配置反代
- **THEN** 禁缓冲规则 MUST 仅匹配文档明示的 SSE 精确路径集合
- **AND** MUST NOT 要求全局 `proxy_buffering off` 作为唯一合规方式

#### Scenario: 新 Pro SSE 路径纳入集合

- **WHEN** 运维核对本变更新增的 App 与 Hub Pro SSE 路径
- **THEN** 这两条精确路径 MUST 出现在路径级禁缓冲清单中
- **AND** MUST NOT 因此扩大到其它 `/device/api/predict/*` 短请求

## ADDED Requirements

### Requirement: gateway-app-server SHALL expose App Pro predict SSE

`gateway-app-server` MUST 注册已登录 App SSE（路径以实现锁定，例如 `GET /device/app/sse/predict-pro`），鉴权成功后 MUST 返回 `text/event-stream`，MUST NOT Upgrade WebSocket。订阅 MUST 按与历史 SSE 等价规则绑定 `deviceNo` 与 JWT `device_no`。仅当该登录 wx 当前选用为 Pro 且 Pro 权益仍有效时 MUST 建立可接收 Pro 展示的流；否则 MUST 拒绝。该路径 MUST NOT 列入 Bearer 豁免。MUST NOT 把 Python prediction 端口反代给 App。

#### Scenario: 选用 Pro 打开 SSE

- **WHEN** 有效 Pro 且当前选用为 Pro 的用户携带合法 Bearer 请求 App Pro SSE，且 `deviceNo` 与 JWT 一致
- **THEN** 响应 MUST 为 HTTP 200 与 `text/event-stream`
- **AND** 连接 MUST 保持打开直至断开

#### Scenario: 未选用 Pro 拒绝 SSE

- **WHEN** 持有有效 Pro 但当前选用为基础的用户请求 App Pro SSE
- **THEN** 系统 MUST 拒绝建立流
- **AND** MUST NOT 推送训练态或 Pro 数字

#### Scenario: 无 Bearer 拒绝

- **WHEN** 请求缺少有效 Bearer
- **THEN** 响应 MUST 为未授权
- **AND** MUST NOT 建立 SSE 流

### Requirement: App Pro SSE MUST fan out Go-sourced display updates

当 voice 发布某宝宝 Pro 展示快照、预警、ETA 或展示态变更后，gateway-app MUST 向该 `deviceNo` 上仍满足「选用 Pro 且权益有效」的 App Pro SSE 连接推送 JSON 展示帧。推送内容 MUST 与 Pro 快照展示字段同构（事件、预警、ETA、展示态、中文说明）。连接中途选用被改回基础或权益失效后，系统 MUST 停止向该连接推送 Pro 展示。MUST NOT 要求客户端轮询 Python。

#### Scenario: infer 成功推到已连接页面

- **WHEN** 选用 Pro 的 App 已连接 Pro SSE，随后该宝宝 Pro infer 成功
- **THEN** 网关 MUST 向该连接写入含新数字的展示帧

#### Scenario: 切回基础后不再收 Pro 帧

- **WHEN** 某连接建立后该 wx 成功把选用改为基础
- **THEN** 系统 MUST NOT 再向该连接推送后续 Pro 展示帧

### Requirement: gateway-app SHALL expose Hub Admin Pro predict SSE

`gateway-app-server` MUST 注册 Admin 鉴权的 Hub Pro SSE（路径以实现锁定，例如 `GET /device/admin/sse/predict-pro`），供设备运维页订阅指定 `deviceNo` 的 Pro 展示更新。鉴权 MUST 使用 Admin JWT，MUST NOT 使用 App 用户 JWT 代替，MUST NOT 在浏览器持有 internal secret。响应 MUST 为 `text/event-stream`。该路径 MUST NOT 计入 App API usage。

#### Scenario: 已登录运维打开 Hub SSE

- **WHEN** 运维持有效 Admin JWT 请求某 `deviceNo` 的 Hub Pro SSE
- **THEN** 网关 MUST 建立 event-stream
- **AND** 随后该宝宝 Pro 展示变更 MUST 能推到该连接

#### Scenario: App 用户令牌不能打开 Hub SSE

- **WHEN** 仅携带 App 用户 JWT 请求 Hub Pro SSE
- **THEN** 系统 MUST 拒绝
- **AND** MUST NOT 建立流

### Requirement: Pro predict SSE MUST NOT count as short App usage and MUST avoid proxy buffering

App Pro SSE 长连接 MUST 按历史 SSE 同类处理：MUST NOT 计入 App API 短请求 usage。本变更将 usage 结论记录为不统计。Hub Admin Pro SSE 本就不属于 App usage。反代对这两条精确路径 MUST 禁用响应缓冲。新增该 App 路由的 usage 结论：不计入。

#### Scenario: App Pro SSE 不进 usage

- **WHEN** 选用 Pro 的用户成功打开 App Pro SSE 并保持连接
- **THEN** 该长连接 MUST NOT 被记为一次成功的 App 短请求统计

#### Scenario: 事件及时到达

- **WHEN** 网关向 Pro SSE 订阅写入一帧业务 data
- **THEN** 在未缓冲配置下客户端 MUST 能在短时间内收到该帧
