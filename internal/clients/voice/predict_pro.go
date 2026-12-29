package voice

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"hello/internal/platform/httpmeta"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/glog"
)

func voiceInternalGET(ctx context.Context, path string) ([]byte, error) {
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("VOICE_SERVICE_URL")), "/")
	if base == "" {
		return nil, gerror.NewCode(gcode.CodeInternalError, "未配置 VOICE_SERVICE_URL")
	}
	secret := strings.TrimSpace(os.Getenv("DEVICE_GATEWAY_INTERNAL_SECRET"))
	if secret == "" {
		return nil, gerror.NewCode(gcode.CodeInternalError, "未配置 DEVICE_GATEWAY_INTERNAL_SECRET")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set(httpmeta.HeaderDeviceGatewayInternalSecret, secret)
	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		glog.Warningf(ctx, "[clients/voice] %s 调用失败 err=%v", path, err)
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if resp.StatusCode != http.StatusOK {
		glog.Warningf(ctx, "[clients/voice] %s HTTP=%d body=%s", path, resp.StatusCode, string(body))
		return nil, gerror.NewCode(gcode.CodeInternalError, "voice Pro 只读查询失败")
	}
	return body, nil
}

func voiceInternalPOST(ctx context.Context, path string, payload interface{}) error {
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("VOICE_SERVICE_URL")), "/")
	if base == "" {
		return gerror.NewCode(gcode.CodeInternalError, "未配置 VOICE_SERVICE_URL")
	}
	secret := strings.TrimSpace(os.Getenv("DEVICE_GATEWAY_INTERNAL_SECRET"))
	if secret == "" {
		return gerror.NewCode(gcode.CodeInternalError, "未配置 DEVICE_GATEWAY_INTERNAL_SECRET")
	}
	raw, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+path, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(httpmeta.HeaderDeviceGatewayInternalSecret, secret)
	client := &http.Client{Timeout: 25 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		glog.Warningf(ctx, "[clients/voice] %s 调用失败 err=%v", path, err)
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if resp.StatusCode != http.StatusOK {
		glog.Warningf(ctx, "[clients/voice] %s HTTP=%d body=%s", path, resp.StatusCode, string(body))
		return gerror.NewCode(gcode.CodeInternalError, "voice Pro 重算失败")
	}
	return nil
}

// DeviceHasActivePredictProBinding 只读：该宝宝是否仍有有效 Pro 绑定。
func DeviceHasActivePredictProBinding(ctx context.Context, deviceNo string) bool {
	dn := strings.TrimSpace(deviceNo)
	if dn == "" {
		return false
	}
	body, err := voiceInternalGET(ctx, "/voice/internal/api/predict/pro/device-binding?deviceNo="+url.QueryEscape(dn))
	if err != nil {
		return false
	}
	var env struct {
		Code int `json:"code"`
		Data struct {
			Bound bool `json:"bound"`
		} `json:"data"`
	}
	if json.Unmarshal(body, &env) != nil {
		var flat struct {
			Bound bool `json:"bound"`
		}
		if json.Unmarshal(body, &flat) != nil {
			return false
		}
		return flat.Bound
	}
	if env.Code != 0 {
		return false
	}
	return env.Data.Bound
}

// NotifyPredictProExpiryRollback history 发现 Pro 失效后通知 voice Refresh 并按基础轨补发。
func NotifyPredictProExpiryRollback(ctx context.Context, wxID int64, deviceNo string) error {
	return voiceInternalPOST(ctx, "/voice/internal/api/predict/pro/expiry-rollback", map[string]interface{}{
		"wxId":     wxID,
		"deviceNo": strings.TrimSpace(deviceNo),
	})
}

// PredictProWritebackNotify history CUD 后通知 voice 统一写回。
type PredictProWritebackNotify struct {
	DeviceNo              string
	Mutation              string
	CreatedNonAppointment bool
	WxID                  int64
	HistoryID             int64
	EventID               int64
	EventNumber           int64
	StartTime             int64
	EndTime               int64
}

// NotifyPredictProWriteback 通知 voice 取 Python JSON 并写回 Pro 键；立即返回语义由 voice 内部异步完成。
func NotifyPredictProWriteback(ctx context.Context, n PredictProWritebackNotify) error {
	dn := strings.TrimSpace(n.DeviceNo)
	if dn == "" {
		return gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	payload := map[string]interface{}{
		"deviceNo":              dn,
		"mutation":              strings.TrimSpace(n.Mutation),
		"createdNonAppointment": n.CreatedNonAppointment,
	}
	if n.WxID > 0 {
		payload["wxId"] = n.WxID
	}
	if n.CreatedNonAppointment && n.HistoryID > 0 {
		payload["historyId"] = n.HistoryID
		payload["eventId"] = n.EventID
		payload["eventNumber"] = n.EventNumber
		payload["startTime"] = n.StartTime
		payload["endTime"] = n.EndTime
	}
	return voiceInternalPOST(ctx, "/voice/internal/api/predict/pro/writeback", payload)
}

// NotifyPredictProEnsure 通知 voice 做 ensure 写回。
func NotifyPredictProEnsure(ctx context.Context, deviceNo string) error {
	dn := strings.TrimSpace(deviceNo)
	if dn == "" {
		return gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	return voiceInternalPOST(ctx, "/voice/internal/api/predict/pro/ensure", map[string]interface{}{
		"deviceNo": dn,
	})
}
