package gatewayappctrl

import (
	"strconv"
	"strings"
	"time"

	"hello/internal/services/gatewayapp"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/glog"
)

const predictProSSEHeartbeatInterval = 25 * time.Second

func writePredictProSSEHeaders(r *ghttp.Request) {
	r.Response.Header().Set("Content-Type", "text/event-stream")
	r.Response.Header().Set("Cache-Control", "no-cache")
	r.Response.Header().Set("Connection", "keep-alive")
	r.Response.Header().Set("X-Accel-Buffering", "no")
	r.Response.WriteHeader(200)
	r.Response.Flush()
}

func holdPredictProSSE(r *ghttp.Request, deviceNo string, conn *gatewayapp.PredictProSSEConn) {
	ctx := r.Context()
	gatewayapp.PredictProSSE().Register(deviceNo, conn)
	defer gatewayapp.PredictProSSE().Unregister(deviceNo, conn)
	defer conn.Close()

	ticker := time.NewTicker(predictProSSEHeartbeatInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-conn.Done:
			return
		case <-ticker.C:
			if conn.WxID > 0 {
				allowed, err := gatewayapp.VoicePredictProSSEAllowed(ctx, conn.WxID, deviceNo)
				if err != nil || !allowed {
					return
				}
			}
			if err := conn.WriteComment("ping"); err != nil {
				glog.Warningf(ctx, "[gateway-app-predict-pro-sse] 心跳失败 deviceNo=%s err=%v", deviceNo, err)
				return
			}
		}
	}
}

// gatewayAppPredictProSSE GET /device/app/sse/predict-pro
func gatewayAppPredictProSSE(r *ghttp.Request) {
	ctx := r.Context()
	deviceNoFromJWT := strings.TrimSpace(r.Header.Get(gatewayapp.HeaderInternalDeviceNo))
	if deviceNoFromJWT == "" {
		WriteAuthJSON(r, 401, "未绑定设备，无法订阅 Pro 预测")
		return
	}
	want := strings.TrimSpace(r.Get("deviceNo").String())
	if want == "" {
		want = strings.TrimSpace(r.Get("device_no").String())
	}
	if want == "" || want != deviceNoFromJWT {
		WriteAuthJSON(r, 400, "device_no 与 token 不一致")
		return
	}
	wxRaw := strings.TrimSpace(r.Header.Get(gatewayapp.HeaderInternalWxId))
	wxID, _ := strconv.ParseInt(wxRaw, 10, 64)
	if wxID <= 0 {
		WriteAuthJSON(r, 401, "未登录，无法订阅 Pro 预测")
		return
	}
	allowed, err := gatewayapp.VoicePredictProSSEAllowed(ctx, wxID, want)
	if err != nil {
		glog.Warningf(ctx, "[gateway-app-predict-pro-sse] 鉴权失败 wxId=%d err=%v", wxID, err)
		WriteAuthJSON(r, 503, "暂时无法确认 Pro 选用")
		return
	}
	if !allowed {
		WriteAuthJSON(r, 403, "当前未选用 Pro 或权益无效")
		return
	}
	writePredictProSSEHeaders(r)
	conn := gatewayapp.NewPredictProSSEConn(r.Response, wxID)
	glog.Infof(ctx, "[gateway-app-predict-pro-sse] App 已订阅 deviceNo=%s wxId=%d", want, wxID)
	holdPredictProSSE(r, want, conn)
}

// gatewayAppAdminPredictProSSE GET /device/admin/sse/predict-pro
func gatewayAppAdminPredictProSSE(r *ghttp.Request) {
	ctx := r.Context()
	want := strings.TrimSpace(r.Get("deviceNo").String())
	if want == "" {
		WriteAuthJSON(r, 400, "缺少 deviceNo")
		return
	}
	writePredictProSSEHeaders(r)
	conn := gatewayapp.NewPredictProSSEConn(r.Response, 0)
	glog.Infof(ctx, "[gateway-app-predict-pro-sse] Hub 已订阅 deviceNo=%s", want)
	holdPredictProSSE(r, want, conn)
}
