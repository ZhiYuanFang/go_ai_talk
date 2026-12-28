package usagestats

import (
	"strings"
	"unicode"
)

// 维护型 / 探测型 App HTTP API：不计入使用统计（登录、注册、绑定与业务 API 仍记录）。
// 新增排除项时在此维护精确 apiKey 或 path 前缀即可。
// 流程约束：新增 App HTTP 接口 MUST 先向负责人确认是否统计，见 openspec/project.md「App API 使用统计约定」。

var maintenanceExactAPI = map[string]struct{}{
	"POST /device/app/api/token/refresh": {},
	// 内部会话吊销：服务间密钥调用，不计入 App usage（hub-rename-baby-device-no）。
	"POST /device/app/api/internal/sessions/revoke": {},
	"GET /device/app/api/version/check":             {},
	"GET /device/app/api/site/home":                 {},
	// 小智引导视频清单：官网匿名只读 + App 同源 list；负责人确认不计入 usage（refresh-pangbao-home-capability-story）。
	"GET /cash/app/api/xiaozhi-mcp/guide-videos": {},
	// 全局推送注册/注销：负责人确认不计入 usage（extract-push-service）。
	"POST /app/api/push/register":   {},
	"POST /app/api/push/unregister": {},
	// Live Activity token 注册：负责人确认不计入 usage（predict-live-activity-push；对标 push register）。
	"POST /app/api/push/live-activity/register": {},
	// Live Activity clear activity token：负责人确认不计入 usage（live-activity-clear-activity-on-app-open；对标 register）。
	"POST /app/api/push/live-activity/activity/clear": {},
	"GET /device/history/api/event/options":           {},
	// 历史 SSE 长连接：对标 WS Upgrade 排除；不计入短请求 usage（add-history-sse-channel）。
	"GET /device/app/sse/history": {},
	// Pro 预测 SSE 长连接：对标历史 SSE；不计入短请求 usage（notify-predict-pro-sse）。
	"GET /device/app/sse/predict-pro": {},
	// expect-batch：负责人确认不计入 usage（history-expect-batch-patch-go；Flutter 锚点链后台补丁）。
	"POST /device/history/api/event/expect-batch": {},
	"GET /ucg/app/api/conversations":              {},
	"GET /device/app/api/user/get":                {},
	"GET /device/history/api/list":                {},
	// Apple ASN / 支付宝 notify：渠道机器回调，不计入 App usage（负责人确认）；路径仍为历史 /vip/*。
	"POST /cash/app/api/vip/apple/notifications": {},
	"POST /cash/app/api/vip/alipay/notify":       {},
	// 客户端功能上报：统计基础设施，不计入 App API 使用统计（负责人确认）。
	"POST /device/app/api/client-usage/report": {},
	// 商业功能：查询链路不计入 usage；开通意图 POST（建单/兑码/广告）仍统计。
	"GET /cash/app/api/ucg/eligibility": {},
	"GET /cash/app/api/feature/catalog": {},
	// 邀请码/原力：非开通意图的查询不计入；redeem 仍统计（invite-peer-force-ucg）。
	"GET /cash/app/api/invite/mine":     {},
	"GET /cash/app/api/invite/invitees": {},
	"GET /ucg/app/api/force/ledger":     {},
	// 负责人确认：下列不计入 usage，仅精确匹配该方法与路径。
	"GET /device/history/api/filter": {},
	// 按事件批量最近发生：负责人确认不计入 usage（predict-merge-predict-contract；对标 filter）。
	"GET /device/history/api/event/latest-by-event": {},
	"GET /ucg/app/api/notifications/comments":       {},
	"PUT /device/api/predict/imminent/pending":      {},
	// 进行中计时 ETA 全量同步：负责人确认不计入 usage（predict-active-timing-eta；对标 imminent pending）。
	"PUT /device/api/predict/active-eta/pending": {},
	// 预约下次约定读写：负责人确认不计入 usage（appointment-event-next-at；客户端日历备忘同步）。
	"GET /device/app/api/appointment/next": {},
	"PUT /device/app/api/appointment/next": {},
	// 满意度问卷：负责人确认不计入 usage（device-satisfaction-survey）。
	"GET /device/app/api/survey/current": {},
	"POST /device/app/api/survey/submit": {},
}

var maintenancePathPrefixes = []string{
	"/device/app/api/version/admin/",
}

// isMaintenanceAPI 判断是否为不应计入统计的维护型接口。
func isMaintenanceAPI(method, path string) bool {
	method = strings.ToUpper(strings.TrimSpace(method))
	path = normalizeUsagePath(path)
	if path == "" {
		return false
	}
	if _, ok := maintenanceExactAPI[method+" "+path]; ok {
		return true
	}
	for _, prefix := range maintenancePathPrefixes {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	// GET 评论列表：负责人确认进入帖子详情时高频读，不计入 usage 统计。
	// 归一化 apiKey：GET /ucg/app/api/posts/{id}/comments（见 api/v1/ucg_app_http.go UcgPostCommentsGetReq）。
	// POST 同路径（发表评论）仍走上方精确表或默认统计逻辑，不在此排除。
	if isUcgPostCommentsListGET(method, path) {
		return true
	}
	return false
}

// isUcgPostCommentsListGET 匹配 GET /ucg/app/api/posts/<numericPostId>/comments（gateway 原始 path）。
// 不误匹配 mine、单帖 GET /posts/{id}、likes 等同前缀子路径。
func isUcgPostCommentsListGET(method, path string) bool {
	if method != "GET" {
		return false
	}
	const prefix = "/ucg/app/api/posts/"
	if !strings.HasPrefix(path, prefix) {
		return false
	}
	rest := strings.TrimPrefix(path, prefix)
	slash := strings.Index(rest, "/")
	if slash <= 0 {
		return false
	}
	postID := rest[:slash]
	suffix := rest[slash+1:]
	if suffix != "comments" {
		return false
	}
	if len(postID) == 0 {
		return false
	}
	for _, c := range postID {
		if !unicode.IsDigit(c) {
			return false
		}
	}
	return true
}

func normalizeUsagePath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return ""
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	if len(p) > 1 && strings.HasSuffix(p, "/") {
		p = strings.TrimRight(p, "/")
	}
	return p
}
