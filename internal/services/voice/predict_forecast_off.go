// 按宝宝持久化预测页关闭推演的根集合；不写 Pro 数字键。
package voice

import (
	"context"
	"encoding/json"
	"sort"
	"strings"

	deviceclient "hello/internal/clients/device"
	"hello/internal/platform/cachekit"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/glog"
)

// LoadPredictForecastOffIDs 读取关闭推演根集合。键缺失、无法解析或读取失败时视为空集合（全部开启）。
func LoadPredictForecastOffIDs(ctx context.Context, deviceNo string) ([]int64, error) {
	deviceNo = strings.TrimSpace(deviceNo)
	if deviceNo == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	key, err := cachekit.PredictForecastOffKey(deviceNo)
	if err != nil {
		return nil, err
	}
	val, ok, getErr := predictImminentCache.Get(ctx, key)
	if getErr != nil {
		// 读失败按全开继续写回，避免关闭集合抖动卡住展示与 pending。
		glog.Warningf(ctx, "[predict-forecast-off] get failed, treat as all-on deviceNoLen=%d err=%v", len(deviceNo), getErr)
		return []int64{}, nil
	}
	if !ok || strings.TrimSpace(val) == "" {
		return []int64{}, nil
	}
	var raw []int64
	if json.Unmarshal([]byte(val), &raw) != nil {
		return []int64{}, nil
	}
	return normalizeForecastOffIDs(raw), nil
}

// PutPredictForecastOff 已登录全量覆盖该宝宝关闭推演根集合。
// 写入成功后若仍有有效 Pro 绑定，异步取数并写回（mutation=none）；本函数立即返回。
func PutPredictForecastOff(ctx context.Context, wxID int64, deviceNo string, eventIDs []int64) ([]int64, error) {
	deviceNo = strings.TrimSpace(deviceNo)
	if wxID <= 0 {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "缺少登录用户")
	}
	if deviceNo == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	bound, err := deviceclient.FetchDeviceNoByWxID(ctx, wxID)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(bound) != deviceNo {
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "deviceNo 与当前绑机不一致")
	}
	cleaned := normalizeForecastOffIDs(eventIDs)
	if err := persistPredictForecastOff(ctx, deviceNo, cleaned); err != nil {
		return nil, err
	}
	// 有有效 Pro 才触发只读重写；上报 HTTP 不等待 Python。
	if DeviceHasActivePredictProBinding(ctx, deviceNo) {
		NotifyPredictProDeliver(ctx, deviceNo, "none", false, wxID)
	}
	return cleaned, nil
}

func persistPredictForecastOff(ctx context.Context, deviceNo string, ids []int64) error {
	key, err := cachekit.PredictForecastOffKey(deviceNo)
	if err != nil {
		return err
	}
	if ids == nil {
		ids = []int64{}
	}
	raw, err := json.Marshal(ids)
	if err != nil {
		return gerror.WrapCode(gcode.CodeInternalError, err, "序列化关闭推演集合失败")
	}
	// 空列表也写 `[]`，与键缺失区分；两者对 deliver 都表示全部开启。
	if setErr := predictImminentCache.Set(ctx, key, string(raw)); setErr != nil {
		glog.Warningf(ctx, "[predict-forecast-off] set failed deviceNoLen=%d err=%v", len(deviceNo), setErr)
		return gerror.WrapCode(gcode.CodeInternalError, setErr, "保存关闭推演集合失败")
	}
	return nil
}

func normalizeForecastOffIDs(ids []int64) []int64 {
	seen := map[int64]struct{}{}
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}
