package gatewayappctrl

import (
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gfile"
)

// RegisterGatewayAppHTTP 注册 App 专用网关：代理链 + Bearer 注入 + App 自有 API + 历史 WS/SSE。
func RegisterGatewayAppHTTP(s *ghttp.Server) {
	s.SetFileServerEnabled(true)
	s.SetIndexFolder(true)
	s.BindHandler("/apple-app-site-association", gatewayAppAppleAppSiteAssociation)
	s.BindHandler("/.well-known/apple-app-site-association", gatewayAppAppleAppSiteAssociation)
	s.BindHandler("/wx/ulink/*", gatewayAppUniversalLinksLanding)
	s.BindHandler("/vendor/qrcode.min.js", func(r *ghttp.Request) {
		r.Response.Header().Set("Cache-Control", "public, max-age=604800")
		r.Response.ServeFile("resource/public/vendor/qrcode.min.js")
	})
	s.BindHandler("/", func(r *ghttp.Request) {
		r.Response.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
		r.Response.ServeFile("resource/public/pangbao-home.html")
	})
	s.BindHandler("/user-agreement.html", func(r *ghttp.Request) {
		r.Response.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
		r.Response.ServeFile("resource/public/user-agreement.html")
	})
	s.BindHandler("/privacy-policy.html", func(r *ghttp.Request) {
		r.Response.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
		r.Response.ServeFile("resource/public/privacy-policy.html")
	})
	// 微信域名归属校验 TXT：供公众平台业务域名等后台爬虫匿名拉取，须纯文本无业务 envelope。
	s.BindHandler("/90fafbe9bf8308ecbd2063d7b479a309.txt", func(r *ghttp.Request) {
		r.Response.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
		r.Response.ServeFile("resource/public/90fafbe9bf8308ecbd2063d7b479a309.txt")
	})

	RegisterAdminStaticPages(s)

	// 商户 Vue SPA（静态壳匿名；API 仍走商户 JWT）。
	// GoFrame 将 "/merchant" 与 "/merchant/" 视为同一路由，不可重复 Bind。
	s.BindHandler("/merchant", func(r *ghttp.Request) {
		r.Response.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
		r.Response.ServeFile("resource/public/merchant-spa/index.html")
	})
	s.BindHandler("/merchant/index.html", func(r *ghttp.Request) {
		r.Response.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
		r.Response.ServeFile("resource/public/merchant-spa/index.html")
	})

	s.BindHandler("/device/app/api/version/admin/upload", gatewayAppVersionAdminUpload)
	s.BindHandler("/device/app/api/version/admin/list", gatewayAppVersionAdminList)
	s.BindHandler("/device/app/api/version/admin/get", gatewayAppVersionAdminGet)
	s.BindHandler("/device/app/api/version/admin/update", gatewayAppVersionAdminUpdate)
	s.BindHandler("/device/app/api/version/admin/delete", gatewayAppVersionAdminDelete)
	s.BindHandler("/device/app/api/invite-group-qr/upload", gatewayAppInviteGroupQrUpload)
	s.BindHandler("/device/app/apk/*filename", gatewayAppApkDownload)

	installGatewayAppCORSMiddleware(s)
	installGatewayCrosscuttingMiddlewares(s)
	installGatewayAppBearerMiddleware(s)
	installDeviceAPIAccessTouchMiddleware(s)
	installGatewayAppAPIUsageStatsMiddleware(s)
	installDomainProxyMiddlewares(s)
	installVoiceWSProxyMiddleware(s)
	installUcgWSProxyMiddleware(s)

	s.BindHandler("/device/app/ws/history", gatewayAppHistoryWS)
	s.BindHandler("GET:/device/app/sse/history", gatewayAppHistorySSE)
	s.BindHandler("GET:/device/app/sse/predict-pro", gatewayAppPredictProSSE)
	s.BindHandler("GET:/device/admin/sse/predict-pro", gatewayAppAdminPredictProSSE)
	s.BindHandler("GET:/device/merchant/sse/babies", gatewayAppMerchantSSE)

	s.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(ghttp.MiddlewareHandlerResponse)
		group.Bind(NewGatewayAppCtrl())
		group.Bind(NewGatewayAppUsageAdminCtrl())
		group.Bind(NewGatewayAppClientUsageCtrl())
		group.Bind(NewGatewayAdminLoginCtrl())
	})

	s.SetServerRoot(gfile.MainPkgPath())
}
