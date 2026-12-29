# Tasks

## 1. 写回失败写入 Hub 定位字段

- [x] 1.1 让 prediction `DeliverJSON` 失败可区分未配置、调用失败、HTTP 非成功、JSON 解析失败，并在 HTTP 失败时取出 Python `detail` 或截断正文。用单测覆盖：缺配置、模拟超时、HTTP 502 且 body 含 `detail`、非法 JSON
- [x] 1.2 扩展展示快照结构与失败标记：失败时写入 `displayFailReason` / `displayFailMessage` / `displayFailDetail`，App 可见 `message` 仍为既有通用句；非失败态清空这三字段。用单测覆盖失败写入、成功或更新中清空、detail 超长截断
- [x] 1.3 写回四处失败入口分别归类：deliver 错误按 1.1 映射；关闭推演集合读失败、写 pending 失败、写展示快照失败使用 design 锁定的原因码与中文。用单测或可注入错误的测试确认四类 reason 与中文不会串类
- [x] 1.4 PUBLISH 载荷在失败时带上上述 Hub 字段，成功时不带或为空。用单测核对失败帧含 `displayFailDetail`，就绪帧不含有效定位字段

## 2. 总览透传与 App 快照剥离

- [x] 2.1 `GET /voice/admin/api/predict/device-overview` 在失败时返回三字段，就绪时为空或省略。用总览组装测试或等价单测核对失败透传、就绪不回放上一轮 detail
- [x] 2.2 确认 `GET /device/api/predict/pro/snapshot` 响应结构仍不含这三字段，失败时仍返回通用 `message`。用快照组装测试或字段检查确认 JSON 无 `displayFailReason` / `displayFailMessage` / `displayFailDetail`

## 3. SSE 按 App 与 Hub 分流

- [x] 3.1 gateway 扇出时 Hub 连接保留 Hub 定位字段，App 连接删除这三字段且仍保留 `displayStatus` 与 `message`。用扇出单测输入同一失败载荷，断言 App 帧无定位字段、Hub 帧有

## 4. Hub 运维页展示

- [x] 4.1 `history.html` 在展示态失败时展示中文 `displayFailMessage` 与 `displayFailDetail`，不得只剩通用失败句；非失败时去掉这两行。用总览失败样例与 Hub SSE 失败帧分别核对页面文案，就绪帧后失败行消失
- [x] 4.2 确认页面仍只走 Admin JWT 调总览与 Hub SSE，不请求 prediction 内部口。用页面请求核对无 internal secret

## 5. 集成核对

- [x] 5.1 在可写回环境制造一次 prediction HTTP/送达失败，打开对应宝宝运维页，确认失败原因与 Python detail 可见，且随后成功写回后定位行消失。记录需重部署进程：先 gateway-app，再 voice-service

## Workflow follow-up

- 发版顺序：先 gateway-app，再 voice-service。
- apply 收尾列出需重部署进程：gateway-app、voice-service。
- 归档前将本 change 的 delta 合并进主规格，然后删除 `openspec/changes/hub-predict-pro-fail-reason/`。
