// 经 device internal API 反查 wxId（voice 等跨进程使用）。
package device

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"hello/internal/platform/httpmeta"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

var (
	userInternalHTTPOnce sync.Once
	userInternalHTTPIns  *userInternalHTTPClient
)

type userInternalHTTPClient struct {
	base   string
	secret string
	client *http.Client
}

type userInternalGFEnvelope struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func userInternalHTTP() *userInternalHTTPClient {
	userInternalHTTPOnce.Do(func() {
		base := strings.TrimRight(strings.TrimSpace(os.Getenv("DEVICE_SERVICE_URL")), "/")
		if base == "" {
			if v, err := g.Cfg().Get(context.Background(), "deviceServiceUrl"); err == nil && v != nil && !v.IsEmpty() {
				base = strings.TrimRight(strings.TrimSpace(v.String()), "/")
			}
		}
		if base == "" {
			base = "http://127.0.0.1:9803"
		}
		userInternalHTTPIns = &userInternalHTTPClient{
			base:   base,
			secret: resolveGatewayInternalSecret(),
			client: &http.Client{Timeout: 8 * time.Second},
		}
	})
	return userInternalHTTPIns
}

func resolveGatewayInternalSecret() string {
	if v := strings.TrimSpace(os.Getenv("DEVICE_GATEWAY_INTERNAL_SECRET")); v != "" {
		return v
	}
	ctx := context.Background()
	for _, key := range []string{"gatewayApp.deviceInternalSecret", "ucg.deviceInternalSecret"} {
		v, err := g.Cfg().Get(ctx, key)
		if err != nil || v == nil || v.IsEmpty() {
			continue
		}
		if s := strings.TrimSpace(v.String()); s != "" {
			return s
		}
	}
	return ""
}

func (c *userInternalHTTPClient) doJSON(ctx context.Context, path string, query map[string]string, out interface{}) error {
	if c == nil || c.base == "" {
		return gerror.NewCode(gcode.CodeInternalError, "DEVICE_SERVICE_URL 未配置")
	}
	if strings.TrimSpace(c.secret) == "" {
		return gerror.NewCode(gcode.CodeInternalError, "DEVICE_GATEWAY_INTERNAL_SECRET 未配置")
	}
	u, err := url.Parse(c.base + path)
	if err != nil {
		return err
	}
	if len(query) > 0 {
		q := u.Query()
		for k, v := range query {
			if strings.TrimSpace(v) != "" {
				q.Set(k, strings.TrimSpace(v))
			}
		}
		u.RawQuery = q.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return err
	}
	req.Header.Set(httpmeta.HeaderDeviceGatewayInternalSecret, c.secret)
	resp, err := c.client.Do(req)
	if err != nil {
		return gerror.NewCode(gcode.CodeOperationFailed, fmt.Sprintf("device user internal 不可达: %v", err))
	}
	defer resp.Body.Close()
	rawBody, err := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if err != nil {
		return err
	}
	var env userInternalGFEnvelope
	if len(rawBody) > 0 {
		if err = json.Unmarshal(rawBody, &env); err != nil {
			return gerror.NewCode(gcode.CodeInternalError, "device user internal 响应非 JSON")
		}
	}
	if resp.StatusCode >= 400 || env.Code != 0 {
		msg := strings.TrimSpace(env.Message)
		if msg == "" {
			msg = fmt.Sprintf("device user internal HTTP %d", resp.StatusCode)
		}
		return gerror.NewCode(gcode.CodeOperationFailed, msg)
	}
	if out != nil && len(env.Data) > 0 && string(env.Data) != "null" {
		if err = json.Unmarshal(env.Data, out); err != nil {
			return gerror.NewCode(gcode.CodeInternalError, "解析 device user internal 响应失败")
		}
	}
	return nil
}

// RemoteWxIDByDeviceNo 经 device user 域 internal API 按 deviceNo 反查 wxId。
func RemoteWxIDByDeviceNo(ctx context.Context, deviceNo string) (int64, error) {
	deviceNo = strings.TrimSpace(deviceNo)
	if deviceNo == "" {
		return 0, nil
	}
	var data struct {
		WxId int64 `json:"wxId"`
	}
	err := userInternalHTTP().doJSON(ctx, "/device/app/api/user/internal/wx-id-by-device-no", map[string]string{
		"deviceNo": deviceNo,
	}, &data)
	return data.WxId, err
}

// RemoteListWxIDsByDeviceNo 经 device internal API 列出同 deviceNo 全部绑定 wxId。
// Returns: ids、是否截断、错误。
func RemoteListWxIDsByDeviceNo(ctx context.Context, deviceNo string) (ids []int64, truncated bool, err error) {
	deviceNo = strings.TrimSpace(deviceNo)
	if deviceNo == "" {
		return nil, false, nil
	}
	var data struct {
		WxIds     []int64 `json:"wxIds"`
		Truncated bool    `json:"truncated"`
	}
	err = userInternalHTTP().doJSON(ctx, "/device/app/api/user/internal/wx-ids-by-device-no", map[string]string{
		"deviceNo": deviceNo,
	}, &data)
	if err != nil {
		return nil, false, err
	}
	if data.WxIds == nil {
		data.WxIds = []int64{}
	}
	return data.WxIds, data.Truncated, nil
}

// BabyWxAccount 宝宝对应账号（成员关系 ∪ 焦点漏网）。
type BabyWxAccount struct {
	WxId    int64  `json:"wxId"`
	Account string `json:"account"`
}

// RemoteListBabyWxAccountsByDeviceNo 经 device internal API 列出宝宝对应 wx 与账号。
// Returns: 账号行、是否截断、错误。
func RemoteListBabyWxAccountsByDeviceNo(ctx context.Context, deviceNo string) (items []BabyWxAccount, truncated bool, err error) {
	deviceNo = strings.TrimSpace(deviceNo)
	if deviceNo == "" {
		return nil, false, nil
	}
	var data struct {
		Items     []BabyWxAccount `json:"items"`
		Truncated bool            `json:"truncated"`
	}
	err = userInternalHTTP().doJSON(ctx, "/device/app/api/user/internal/baby-wx-accounts-by-device-no", map[string]string{
		"deviceNo": deviceNo,
	}, &data)
	if err != nil {
		return nil, false, err
	}
	if data.Items == nil {
		data.Items = []BabyWxAccount{}
	}
	return data.Items, data.Truncated, nil
}
