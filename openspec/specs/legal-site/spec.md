# legal-site

## Purpose

隐私政策、用户协议、公司站点法律页与 App 法律文档的行为规格。 Public legal/compliance copy served to clients and official site.

<!-- migrated-from: app-legal-docs, company-site-legal, privacy-policy-company, user-agreement-company -->

## Requirements

### Requirement: 隐私政策 SHALL 披露 Apple 登录数据收集边界

`resource/public/privacy-policy.html` MUST 在「我们收集哪些信息」中说明：使用 Apple 登录时，为建立与识别账户，系统收集并存储 Apple 提供的匿名用户标识符；系统 SHALL NOT 在文案中声称存储 Apple 邮箱、姓名或登录凭证原文。文档 MUST 包含更新后的生效日期。

#### Scenario: 用户阅读隐私政策中的 Apple 登录说明

- **WHEN** 用户通过 App WebView 或浏览器打开 `/privacy-policy.html`
- **THEN** 页面 SHALL 包含 Apple 登录相关收集说明
- **AND** 说明 SHALL 与后端仅持久化 `apple_sub` 的行为一致

### Requirement: 用户协议 SHALL 披露 Apple 登录账号方式

`resource/public/user-agreement.html` MUST 在「账号注册与安全」中说明：iOS 用户可选用「通过 Apple 登录」建立账户。文档 MUST 包含更新后的生效日期。

#### Scenario: 用户阅读用户协议中的 Apple 登录说明

- **WHEN** 用户通过 App WebView 或浏览器打开 `/user-agreement.html`
- **THEN** 页面 SHALL 包含 Apple 登录作为可选登录方式的说明

### Requirement: 合规文档 URL SHALL 保持不变

gateway-app 暴露的合规文档路径 MUST 仍为 `/privacy-policy.html` 与 `/user-agreement.html`，客户端无需因本次修订修改加载 URL。

#### Scenario: 客户端加载合规文档

- **WHEN** 客户端请求既有隐私政策或用户协议 URL
- **THEN** gateway SHALL 返回更新后的 HTML 内容
- **AND** 路径 SHALL 与修订前相同

### Requirement: 隐私政策 SHALL 披露云端语音识别且不点名厂商

`resource/public/privacy-policy.html` MUST 说明语音录入记事或口语查询时，相关音频或识别所需数据可能经**具备相应资质的云端语音识别服务**处理。文档 MUST NOT 点名 DashScope、智谱、DeepSeek 或其他具体大模型/云厂商；MUST NOT 使用「生成回复」「语音 AI」「AIGC」或「不能替代医疗诊断」类措辞；MUST NOT 将已退役的胖宝诊疗、润笔或 7 天喂养摘要/thinking 写成现行收集或处理项。文档 MUST 包含更新后的修订日期。

#### Scenario: 用户阅读语音处理说明

- **WHEN** 用户打开 `/privacy-policy.html` 并阅读音频或第三方技术相关段落
- **THEN** 文案 SHALL 使用「经具备相应资质的云端语音识别服务处理」或等价不点名表述，MUST NOT 出现具体云厂商名、「生成回复」「语音 AI」或就医免责句，且 MUST NOT 将胖宝诊疗写成现行功能

---

### Requirement: 官网页脚 MUST 展示公司主体与备案信息

`resource/public/pangbao-home.html` 页脚 MUST 展示运营主体中文全称「杭州彩逗科技有限公司」、英文名「Hangzhou Caidou Technology Co., Ltd.」、ICP 备案号「浙ICP备2024101366号」（可点击链至工信部备案查询站）、客服邮箱 `pangbao@cuplay.top`，以及隐私政策与用户协议链接。页脚 MUST NOT 再展示「官网事件 logo 与 Android 下载链路均来自系统权威数据」类运维旁白。

#### Scenario: 用户查看官网底部

- **WHEN** 用户打开官网首页并滚动至页脚
- **THEN** 页面 SHALL 可见公司中英文全称、浙ICP备2024101366号与客服邮箱 `pangbao@cuplay.top`，且可进入隐私政策与用户协议

### Requirement: 官网 iOS 下载 MUST 提供 App Store 直达链接

官网 iOS 下载区 MUST 提供可点击链接，目标为  
`https://apps.apple.com/cn/app/%E8%83%96%E5%AE%9D/id6774418472`（或等价已编码的 App Store 胖宝应用页）。MAY 保留「亦可在 App Store 搜索胖宝」作为辅助说明，但 MUST NOT 仅依赖「打开 App Store 首页」而无应用直达。

#### Scenario: 用户点击 iOS 下载

- **WHEN** 用户在官网点击 iOS 下载/打开 App Store 主按钮
- **THEN** 浏览器 SHALL 打开胖宝应用的 App Store 详情页（应用 id 6774418472）

### Requirement: 官网 MUST 简要说明产品由公司运营

官网 MUST 在页脚或独立短段中说明「胖宝」由杭州彩逗科技有限公司运营（文案可简短）。产品能力展示 MUST 至少覆盖宝宝信息记录、预测/提醒、语音记事与查询、实体音箱连接能力；MUST NOT 以同月龄社区、胖宝诊疗或「语音 AI 问答」作为现行主能力；MUST NOT 要求展示 AI 不能替代医疗诊断的免责提示。

#### Scenario: 用户阅读产品能力

- **WHEN** 用户查看官网产品能力区块
- **THEN** 页面 SHALL 展示记录、预测提醒、语音记事/查询、实体音箱等相关要点，MUST NOT 将社区或诊疗作为现行主能力，且 MUST NOT 以就医/AI 免责作为主文案

---

### Requirement: 隐私政策 MUST 披露运营主体与联系方式

`resource/public/privacy-policy.html` MUST 在显著位置（开篇或独立「运营者」节）说明：本应用「胖宝」由**杭州彩逗科技有限公司**（Hangzhou Caidou Technology Co., Ltd.）运营；联系邮箱 MUST 含 `pangbao@cuplay.top`。文档 MUST 更新修订日期（生效日期可保持不变）。路径 MUST 仍为 `/privacy-policy.html`。页面 MUST NOT 要求或展示公司注册地址（含「以市场主体公示为准」或具体地址文案）。

#### Scenario: 用户阅读主体信息

- **WHEN** 用户打开 `/privacy-policy.html`
- **THEN** 页面 SHALL 可见公司中文全称与客服邮箱 `pangbao@cuplay.top`，且 SHALL NOT 将运营者表述为未具名的「个人开发者」或「胖宝团队」作为唯一主体
- **AND** 页面 MUST NOT 出现注册地址相关表述

### Requirement: 隐私政策 MUST 按现网能力披露收集与处理范围

隐私政策 MUST 按客户端现网可触达能力与真实落库范围披露收集与处理。MUST NOT 将仅存用户本地的媒体写成服务端收集项，MUST NOT 将已隐藏的 UCG 社区或已退役 VIP/值得留意/成长轨迹/诊疗写成现行收集项。覆盖项与禁止措辞见下列场景。

#### Scenario: 用户查阅本地媒体与收集边界

- **WHEN** 用户阅读「我们收集哪些信息」与「我们不收集的信息」
- **THEN** 文案 SHALL 将宝宝头像与成长记录配图列为不收集/仅本地，SHALL NOT 声称收集成长记录视频，且 SHALL NOT 将头像或配图写成已上传至服务端的收集项

#### Scenario: 用户查阅语音处理与预测

- **WHEN** 用户阅读音频/第三方技术相关段落
- **THEN** 文案 SHALL 使用「经具备相应资质的云端语音识别服务处理」或等价不点名表述，MUST NOT 出现 DashScope/智谱/DeepSeek、「生成回复」「语音 AI」或「不能替代医疗诊断」；MAY 含「可能发送预测临近提醒」且 MUST NOT 描述客户端同步时间点至服务端的实现

#### Scenario: 用户查阅登录与型号

- **WHEN** 用户阅读「我们收集哪些信息」
- **THEN** 文案 SHALL 说明微信不收集头像/昵称，并 SHALL 提及设备型号用于崩溃排查与运维统计、非广告跟踪

#### Scenario: 用户查阅权限与社区残留

- **WHEN** 用户阅读权限与全文
- **THEN** 文案 SHALL 含扫码/相册识码或记录配图相关的相机相册用途，且 MUST NOT 将现行能力描述为社区广场发帖或位置距离推荐

#### Scenario: 用户查阅商业化

- **WHEN** 用户阅读商业化相关段落
- **THEN** 文案 SHALL 含精简的订单/权益表述且 MUST NOT 以现行 VIP 产品为名

#### Scenario: 用户查阅推送与预测说明

- **WHEN** 用户阅读「我们收集哪些信息」或等价章节
- **THEN** 文案 SHALL 提及推送标识用于提醒，且 MAY 含预测临近提醒；MUST NOT 描述客户端同步时间点至服务端的实现

#### Scenario: 用户查阅主体

- **WHEN** 用户阅读运营者信息
- **THEN** 文案 SHALL 含公司主体全称

---

### Requirement: 隐私政策视觉 MUST 与官网同系

`resource/public/privacy-policy.html` 的视觉（色板、顶栏、字体气质）MUST 与同期 `pangbao-home.html` 高档浅色风格对齐。顶栏 MUST NOT sticky 置顶；品牌链接 MUST 使用 `a.brand` 且 MUST NOT 显示下划线。

#### Scenario: 法律页顶栏不置顶

- **WHEN** 用户在隐私政策页向下滚动
- **THEN** 顶栏 SHALL 随文档滚走，MUST NOT 固定吸附在视口顶部

#### Scenario: 品牌链无下划线

- **WHEN** 用户查看隐私政策顶栏品牌
- **THEN** `a.brand` SHALL 无下划线

### Requirement: 用户协议 MUST 以公司为运营与缔约主体

`resource/public/user-agreement.html` MUST 明确本协议由用户与**杭州彩逗科技有限公司**（Hangzhou Caidou Technology Co., Ltd.）订立；「胖宝」为该公司运营的应用程序。联系方式 MUST 提供客服邮箱 `pangbao@cuplay.top`。路径 MUST 仍为 `/user-agreement.html`。文档 MUST 更新修订日期（生效日期可保持不变）。页面 MUST NOT 要求或展示公司注册地址（含「以市场主体公示为准」或具体地址文案）。

#### Scenario: 用户阅读协议主体

- **WHEN** 用户打开 `/user-agreement.html`
- **THEN** 页面 SHALL 可见公司中文全称作为运营/缔约主体，客服邮箱 SHALL 为 `pangbao@cuplay.top`，且 MUST NOT 将知识产权或运营归属表述为单独的「胖宝团队」而无公司主体
- **AND** 页面 MUST NOT 出现注册地址相关表述

### Requirement: 用户协议 MUST 覆盖知识产权、付费与服务内容要点（无 AIGC/健康免责）

用户协议 MUST：

- 将 App UI、LOGO、软件技术等知识产权归属表述为归杭州彩逗科技有限公司所有（或该公司享有相应权利）；用户宝宝记录数据归用户所有的既有精神 MUST 保留。
- 保留微信登录与 Apple 登录相关账号说明：微信为账号标识（unionid），MUST 明确不收集微信头像、昵称。
- MUST NOT 将 UGC 社区写成现行服务内容；MUST NOT 保留「社区发布内容授权」类现行条款。
- MUST NOT 设立「AI 服务免责」或等价章节；MUST NOT 声称 App 提供 AI 生成回答/AIGC 内容生成；MUST NOT 使用「不能替代就医/医疗诊断」等健康免责表述（产品无健康内容输出）。
- 服务内容描述 MUST 对齐工具化现网能力：成长/喂养记录、统计可视化、基于历史的预测与提醒、语音录入与查询、实体音箱连接等；MUST NOT 以「语音 AI 问答」「智能生成」「小智 MCP」等为主列举；MUST NOT 以已关闭社区或已退役诊疗等为主列举。
- 文档 MUST 更新修订日期。

#### Scenario: 用户阅读服务内容与免责残留

- **WHEN** 用户阅读服务内容与全文
- **THEN** 文案 SHALL 以记录、预测提醒、语音记事/查询、实体音箱等工具能力描述服务，MUST NOT 出现「语音 AI 问答」「AI 生成」「AIGC」或「不能替代就医/医疗诊断」类表述，且 MUST NOT 存在独立「AI 服务免责」节

#### Scenario: 用户阅读知识产权与付费

- **WHEN** 用户阅读知识产权与付费相关段落
- **THEN** 文案 SHALL 将 IP 归属指向公司，并 SHALL 含以 App 内展示与支付渠道规则为准的极简付费说明

#### Scenario: 用户阅读账号与社区残留

- **WHEN** 用户阅读账号与服务内容章节
- **THEN** 文案 SHALL 说明微信不收集头像/昵称，且 MUST NOT 将 UGC 社区列为现行服务内容或独立行为规范章

### Requirement: 用户协议视觉 MUST 与官网同系

`resource/public/user-agreement.html` 的视觉 MUST 与同期 `pangbao-home.html` 高档浅色风格对齐。顶栏 MUST NOT sticky 置顶；品牌链接 MUST 使用 `a.brand` 且 MUST NOT 显示下划线。

#### Scenario: 协议页顶栏不置顶

- **WHEN** 用户在用户协议页向下滚动
- **THEN** 顶栏 SHALL 随文档滚走，MUST NOT 固定吸附在视口顶部

#### Scenario: 品牌链无下划线

- **WHEN** 用户查看用户协议顶栏品牌
- **THEN** `a.brand` SHALL 无下划线

---

### Requirement: 隐私政策 MUST 披露第三方 SDK 目录

`resource/public/privacy-policy.html` MUST 提供独立的「第三方 SDK 目录」（或等价标题）表格式清单，覆盖现网 Android 客户端会集成的 SDK/服务类别。每行 MUST 至少含名称、提供方、用途、可能涉及的个人信息种类，并 MUST 提供对方隐私政策链接或可访问说明入口。目录 MUST NOT 将定位 SDK 列为现行集成项。

#### Scenario: 用户查阅 SDK 目录

- **WHEN** 用户打开隐私政策并阅读第三方 SDK 目录
- **THEN** 页面 SHALL 以表格或等价结构化列表展示微信 OpenSDK、支付宝、华为/小米/荣耀/OPPO/VIVO 推送、不点名的云端语音识别、本地语音唤醒、设备信息与扫码/相册/录音等多媒体组件

#### Scenario: 云端语音识别不点名厂商

- **WHEN** 用户阅读 SDK 目录中的语音识别条目
- **THEN** 该行 MAY 省略具体厂商链，但用途 MUST 说明经具备相应资质的云端语音识别服务处理

#### Scenario: 目录不含定位与应用内下载

- **WHEN** 用户阅读第三方 SDK 目录与全文
- **THEN** 文案 MUST NOT 将定位 SDK（含 `geolocator`）或应用内 APK 下载/自更新描述为现行收集或现行功能
