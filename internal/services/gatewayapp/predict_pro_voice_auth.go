package gatewayapp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"hello/internal/platform/httpmeta"
)

func voiceInternalBaseURL() string {
	if v := strings.TrimRight(strings.TrimSpace(os.Getenv("VOICE_SERVICE_URL")), "/"); v != "" {
		return v
	}
	return strings.TrimRight(strings.TrimSpace(os.Getenv("VOICE_API_PROXY_URL")), "/")
}

// VoicePredictProSSEAllowed 只读询问 voice：该 wx 当前是否选用 Pro 且权益有效。失败视为不可订阅。
func VoicePredictProSSEAllowed(ctx context.Context, wxID int64, deviceNo string) (bool, error) {
	if wxID <= 0 {
		return false, nil
	}
	base := voiceInternalBaseURL()
	secret := strings.TrimSpace(os.Getenv("DEVICE_GATEWAY_INTERNAL_SECRET"))
	if base == "" || secret == "" {
		return false, fmt.Errorf("voice internal base or secret missing")
	}
	u, err := url.Parse(base + "/voice/internal/api/predict/pro/sse-auth")
	if err != nil {
		return false, err
	}
	q := u.Query()
	q.Set("wxId", strconv.FormatInt(wxID, 10))
	q.Set("deviceNo", strings.TrimSpace(deviceNo))
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return false, err
	}
	req.Header.Set(httpmeta.HeaderDeviceGatewayInternalSecret, secret)
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 16*1024))
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("sse-auth http=%d", resp.StatusCode)
	}
	var env struct {
		Code int `json:"code"`
		Data struct {
			Allowed bool `json:"allowed"`
		} `json:"data"`
		Allowed bool `json:"allowed"`
	}
	if json.Unmarshal(body, &env) != nil {
		return false, fmt.Errorf("sse-auth decode")
	}
	if env.Code != 0 && env.Data.Allowed == false && !env.Allowed {
		return false, nil
	}
	if env.Data.Allowed || env.Allowed {
		return true, nil
	}
	return false, nil
}
