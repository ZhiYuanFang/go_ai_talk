# Spec Delta

## MODIFIED Requirements

### Requirement: CORS 方法与请求头

`gateway-app-server` SHALL 在 CORS 响应中声明允许方法包含 `GET`、`POST`、`PUT`、`OPTIONS`，并 SHALL 在 `Access-Control-Allow-Headers`（或对预检的等价响应）中允许 `Content-Type`、`Authorization` 与选用头 `X-Predict-Rail`，以满足常见 JSON、Bearer 联调与预测轨选用声明。

#### Scenario: 预检请求获得方法与头

- **WHEN** 浏览器发送 `OPTIONS` 预检，且 `Origin` 通过主机白名单校验，且带有 `Access-Control-Request-Method: POST` 与 `Access-Control-Request-Headers: content-type, authorization`
- **THEN** 响应状态码为成功（2xx），且包含允许上述方法与头的 CORS 响应头（具体头名大小写遵循实现，语义须满足浏览器识别）

#### Scenario: 预检允许选用头

- **WHEN** 浏览器预检声明 `Access-Control-Request-Headers` 含 `x-predict-rail`
- **THEN** 响应 MUST 允许该请求头

## ADDED Requirements

### Requirement: gateway-app MUST 反代 Pro 预测快照与选用接口

`gateway-app` MUST 将 App 读取 Pro 预测快照与告警的 HTTP 路径 `GET /device/api/predict/pro/snapshot`（或 design 锁定的等价路径）以及声明预测轨选用的路径（例如 `PUT /device/api/predict/rail`）反代到 voice-service。上述路由 MUST 要求登录 JWT，MUST 计入 usage（除非既有同类预测读接口明确豁免）。内部 prediction 训练端口 MUST NOT 对 App 暴露。

#### Scenario: 登录用户经网关拉快照

- **WHEN** 已登录 App 请求 Pro 快照路径
- **THEN** gateway-app MUST 将请求转到 voice-service
- **AND** 未登录 MUST 被拒绝

#### Scenario: 登录用户经网关切换选用

- **WHEN** 已登录 App 请求预测轨选用路径
- **THEN** gateway-app MUST 将请求转到 voice-service
- **AND** 该请求 MUST 计入 usage
