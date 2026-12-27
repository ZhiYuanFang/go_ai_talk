package cash

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"hello/internal/platform/httpmeta"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
)

// RemoteFeatureEntitlement 内部查询账号某功能权益是否未过期。
func RemoteFeatureEntitlement(ctx context.Context, wxID int64, featureID string) (active bool, expiresAt int64, err error) {
	featureID = strings.TrimSpace(featureID)
	if wxID <= 0 || featureID == "" {
		return false, 0, gerror.NewCode(gcode.CodeInvalidParameter, "wxId/featureId 无效")
	}
	c := remoteHTTP()
	if c == nil || c.base == "" {
		return false, 0, gerror.NewCode(gcode.CodeInternalError, "CASH_SERVICE_URL 未配置")
	}
	if strings.TrimSpace(c.secret) == "" {
		return false, 0, gerror.NewCode(gcode.CodeInternalError, "DEVICE_GATEWAY_INTERNAL_SECRET 未配置")
	}
	u, err := url.Parse(c.base + "/cash/internal/api/feature/entitlement")
	if err != nil {
		return false, 0, err
	}
	q := u.Query()
	q.Set("wxId", strconv.FormatInt(wxID, 10))
	q.Set("featureId", featureID)
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return false, 0, err
	}
	req.Header.Set(httpmeta.HeaderDeviceGatewayInternalSecret, c.secret)
	resp, err := c.client.Do(req)
	if err != nil {
		return false, 0, gerror.NewCode(gcode.CodeOperationFailed, fmt.Sprintf("cash-service 不可达: %v", err))
	}
	defer resp.Body.Close()
	rawBody, err := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if err != nil {
		return false, 0, err
	}
	var env gfEnvelope
	if len(rawBody) > 0 {
		if err = json.Unmarshal(rawBody, &env); err != nil {
			return false, 0, gerror.NewCode(gcode.CodeInternalError, "cash entitlement 响应非 JSON")
		}
	}
	if resp.StatusCode >= 400 || env.Code != 0 {
		msg := strings.TrimSpace(env.Message)
		if msg == "" {
			msg = fmt.Sprintf("cash entitlement HTTP %d", resp.StatusCode)
		}
		return false, 0, gerror.NewCode(gcode.CodeOperationFailed, msg)
	}
	var data struct {
		Active    bool  `json:"active"`
		ExpiresAt int64 `json:"expiresAt"`
	}
	if len(env.Data) > 0 && string(env.Data) != "null" {
		if err = json.Unmarshal(env.Data, &data); err != nil {
			return false, 0, gerror.NewCode(gcode.CodeInternalError, "解析 cash entitlement 失败")
		}
	}
	return data.Active, data.ExpiresAt, nil
}
