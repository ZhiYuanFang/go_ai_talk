package history

import (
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

// NonAppointmentCountData 非预约历史条数（跨事件合计，不含预约）。
type NonAppointmentCountData struct {
	DeviceNo string `json:"deviceNo"`
	Count    int    `json:"count"`
}

type nonApptEnvelope struct {
	Code    int                      `json:"code"`
	Message string                   `json:"message"`
	Data    NonAppointmentCountData  `json:"data"`
}

// FetchNonAppointmentCount 经 HISTORY_SERVICE_URL 统计宝宝非预约历史条数；失败 fail-closed。
func FetchNonAppointmentCount(ctx context.Context, deviceNo string) (int, error) {
	deviceNo = strings.TrimSpace(deviceNo)
	if deviceNo == "" {
		return 0, gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("HISTORY_SERVICE_URL")), "/")
	if base == "" {
		return 0, gerror.NewCode(gcode.CodeInternalError, "未配置 HISTORY_SERVICE_URL")
	}
	secret := strings.TrimSpace(os.Getenv("DEVICE_GATEWAY_INTERNAL_SECRET"))
	if secret == "" {
		return 0, gerror.NewCode(gcode.CodeInternalError, "未配置 DEVICE_GATEWAY_INTERNAL_SECRET")
	}
	u, err := url.Parse(base + "/history/internal/api/non-appointment-count")
	if err != nil {
		return 0, err
	}
	q := u.Query()
	q.Set("deviceNo", deviceNo)
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set(httpmeta.HeaderDeviceGatewayInternalSecret, secret)
	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		glog.Warningf(ctx, "[clients/history] non-appointment-count 调用失败 deviceNo=%s err=%v", deviceNo, err)
		return 0, gerror.WrapCode(gcode.CodeInternalError, err, "history 非预约计数失败")
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		glog.Warningf(ctx, "[clients/history] non-appointment-count HTTP=%d body=%s", resp.StatusCode, string(body))
		return 0, gerror.NewCode(gcode.CodeInternalError, "history 非预约计数失败")
	}
	var env nonApptEnvelope
	if err := json.Unmarshal(body, &env); err != nil {
		return 0, gerror.WrapCode(gcode.CodeInternalError, err, "history 响应解析失败")
	}
	if env.Code != 0 {
		return 0, gerror.NewCode(gcode.CodeInternalError, "history 非预约计数失败: "+env.Message)
	}
	return env.Data.Count, nil
}
