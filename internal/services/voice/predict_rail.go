// 预测轨选用：按 wx 持久化 basic|pro。有 Pro 权益不得自动切到 Pro。
package voice

import (
	"context"
	"strings"

	cashclient "hello/internal/clients/cash"
	deviceclient "hello/internal/clients/device"
	"hello/internal/platform/cachekit"
	"hello/internal/services/cash"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/glog"
)

const (
	PredictRailBasic = "basic"
	PredictRailPro   = "pro"
)

func normalizePredictRail(rail string) string {
	switch strings.ToLower(strings.TrimSpace(rail)) {
	case PredictRailPro:
		return PredictRailPro
	default:
		return PredictRailBasic
	}
}

// LoadStoredPredictRail 读取已存选用；无记录返回 basic。不复核权益。
func LoadStoredPredictRail(ctx context.Context, wxID int64) string {
	if wxID <= 0 {
		return PredictRailBasic
	}
	key, err := cachekit.PredictRailChoiceKey(wxID)
	if err != nil {
		return PredictRailBasic
	}
	val, ok, getErr := predictImminentCache.Get(ctx, key)
	if getErr != nil || !ok {
		return PredictRailBasic
	}
	return normalizePredictRail(val)
}

func persistPredictRail(ctx context.Context, wxID int64, rail string) error {
	key, err := cachekit.PredictRailChoiceKey(wxID)
	if err != nil {
		return err
	}
	return predictImminentCache.Set(ctx, key, normalizePredictRail(rail))
}

func wxHasActivePredictPro(ctx context.Context, wxID int64) bool {
	if wxID <= 0 {
		return false
	}
	active, _, err := cashclient.RemoteFeatureEntitlement(ctx, wxID, cash.FeatureIDPredictCapabilityPro)
	if err != nil {
		glog.Warningf(ctx, "[predict-rail] entitlement_err wxId=%d err=%v", wxID, err)
		return false
	}
	return active
}

const (
	// PredictProStatusActive cash 确认 Pro 未过期。
	PredictProStatusActive = "active"
	// PredictProStatusInactive cash 确认未开通或已过期。
	PredictProStatusInactive = "inactive"
	// PredictProStatusUnknown cash 查询失败，开通态不可当成未开通。
	PredictProStatusUnknown = "unknown"
)

// decidePeekPredictRail 只读计算有效轨与开通态。cash 失败时有效轨按基础，开通态为 unknown。
func decidePeekPredictRail(stored string, proActive bool, entitlementErr error) (rail, proStatus string) {
	if entitlementErr != nil {
		return PredictRailBasic, PredictProStatusUnknown
	}
	proStatus = PredictProStatusInactive
	if proActive {
		proStatus = PredictProStatusActive
	}
	if normalizePredictRail(stored) == PredictRailPro && proActive {
		return PredictRailPro, proStatus
	}
	return PredictRailBasic, proStatus
}

// PeekEffectivePredictRail 只读有效轨：读选用 + cash Pro 权益。
// 不 persistPredictRail，不 ApplyPredictProExpiryRollback，不 Refresh。
func PeekEffectivePredictRail(ctx context.Context, wxID int64) (rail, proStatus string) {
	if wxID <= 0 {
		return PredictRailBasic, PredictProStatusInactive
	}
	stored := LoadStoredPredictRail(ctx, wxID)
	active, _, err := cashclient.RemoteFeatureEntitlement(ctx, wxID, cash.FeatureIDPredictCapabilityPro)
	if err != nil {
		glog.Warningf(ctx, "[predict-rail] peek_entitlement_err wxId=%d err=%v", wxID, err)
	}
	return decidePeekPredictRail(stored, active, err)
}

// ResolveEffectivePredictRail 推送/LA/内部 GET/snapshot 使用的有效轨。
// 无 wxId → basic。选用 Pro 但权益失效 → 回写 basic 并返回 basic。
func ResolveEffectivePredictRail(ctx context.Context, wxID int64) (rail string, expiredRollback bool) {
	if wxID <= 0 {
		return PredictRailBasic, false
	}
	stored := LoadStoredPredictRail(ctx, wxID)
	if stored != PredictRailPro {
		return PredictRailBasic, false
	}
	if wxHasActivePredictPro(ctx, wxID) {
		return PredictRailPro, false
	}
	_ = persistPredictRail(ctx, wxID, PredictRailBasic)
	return PredictRailBasic, true
}

// ApplyPredictProExpiryRollback 到期回基础后 Refresh 并按基础轨补发该 wx 进窗项。
func ApplyPredictProExpiryRollback(ctx context.Context, deviceNo string, wxID int64) {
	deviceNo = strings.TrimSpace(deviceNo)
	if deviceNo == "" || wxID <= 0 {
		return
	}
	refreshUnifiedLiveActivity(ctx, deviceNo)
	catchUpImminentForWx(ctx, deviceNo, wxID, PredictRailBasic)
	if !DeviceHasActivePredictProBinding(ctx, deviceNo) {
		deletePredictMlHistoryWindow(ctx, deviceNo)
	}
}

func deletePredictMlHistoryWindow(ctx context.Context, deviceNo string) {
	key, err := cachekit.PredictMlHistoryKey(deviceNo)
	if err != nil || key == "" {
		return
	}
	if delErr := predictImminentCache.Del(ctx, key); delErr != nil {
		glog.Warningf(ctx, "[predict-rail] del ml window failed deviceNoLen=%d err=%v", len(deviceNo), delErr)
	}
}

// DeviceHasActivePredictProBinding 宝宝任一绑定 wx 持有有效 Pro。
func DeviceHasActivePredictProBinding(ctx context.Context, deviceNo string) bool {
	wxIDs, _, err := deviceclient.RemoteListWxIDsByDeviceNo(ctx, deviceNo)
	if err != nil {
		glog.Warningf(ctx, "[predict-rail] list_wx_err deviceNoLen=%d err=%v", len(deviceNo), err)
		return false
	}
	for _, wxID := range wxIDs {
		if wxHasActivePredictPro(ctx, wxID) {
			return true
		}
	}
	return false
}

// PutPredictRail 已登录选用。选 Pro 须有效权益；普通请求不得调用本函数改写选用。
func PutPredictRail(ctx context.Context, wxID int64, deviceNo, rail string) (string, error) {
	deviceNo = strings.TrimSpace(deviceNo)
	rail = normalizePredictRail(rail)
	if wxID <= 0 {
		return "", gerror.NewCode(gcode.CodeInvalidParameter, "缺少登录用户")
	}
	if deviceNo == "" {
		return "", gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	bound, err := deviceclient.FetchDeviceNoByWxID(ctx, wxID)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(bound) != deviceNo {
		return "", gerror.NewCode(gcode.CodeNotAuthorized, "deviceNo 与当前绑机不一致")
	}
	prev, _ := ResolveEffectivePredictRail(ctx, wxID)
	if rail == PredictRailPro && !wxHasActivePredictPro(ctx, wxID) {
		return "", gerror.NewCode(gcode.CodeNotAuthorized, "无有效预测 Pro 权益，无法选用 Pro")
	}
	if err := persistPredictRail(ctx, wxID, rail); err != nil {
		return "", gerror.WrapCode(gcode.CodeInternalError, err, "保存选用失败")
	}
	if prev != rail {
		refreshUnifiedLiveActivity(ctx, deviceNo)
		catchUpImminentForWx(ctx, deviceNo, wxID, rail)
	}
	if rail == PredictRailPro && prev != PredictRailPro && PredictProPushAndDisplayEmpty(ctx, deviceNo) {
		startPredictProCatchUpNotify(deviceNo, wxID)
	}
	return rail, nil
}

// startPredictProCatchUpNotify 切到 Pro 且结果为空时通知 Python；PUT 立即返回，不写 Pro 键。
func startPredictProCatchUpNotify(deviceNo string, wxID int64) {
	deviceNo = strings.TrimSpace(deviceNo)
	if deviceNo == "" || wxID <= 0 {
		return
	}
	NotifyPredictProDeliver(context.Background(), deviceNo, "switch", false, wxID)
}
