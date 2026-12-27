package voice

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"hello/internal/platform/httpmeta"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/glog"
)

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

// RecomputePredictPro CUD 后通知 voice 按各预测桶最近至多 30 条非预约 infer 并回写 Pro 待办。
func RecomputePredictPro(ctx context.Context, deviceNo string, createdNonAppointment bool) error {
	return voiceInternalPOST(ctx, "/voice/internal/api/predict/pro/recompute", map[string]interface{}{
		"deviceNo":              strings.TrimSpace(deviceNo),
		"createdNonAppointment": createdNonAppointment,
	})
}

// EnsurePredictProModel 开通成功后若无模型则首训并写 Pro 待办；不改选用。
func EnsurePredictProModel(ctx context.Context, deviceNo string) error {
	return voiceInternalPOST(ctx, "/voice/internal/api/predict/pro/ensure", map[string]string{
		"deviceNo": strings.TrimSpace(deviceNo),
	})
}

// NotifyPredictProExpiryRollback history 发现 Pro 失效后通知 voice Refresh 并按基础轨补发。
func NotifyPredictProExpiryRollback(ctx context.Context, wxID int64, deviceNo string) error {
	return voiceInternalPOST(ctx, "/voice/internal/api/predict/pro/expiry-rollback", map[string]interface{}{
		"wxId":     wxID,
		"deviceNo": strings.TrimSpace(deviceNo),
	})
}
