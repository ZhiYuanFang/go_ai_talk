package history

import (
	"context"
	"strings"

	cashclient "hello/internal/clients/cash"
	voiceclient "hello/internal/clients/voice"
	"hello/internal/platform/cachekit"

	"github.com/gogf/gf/v2/os/glog"
)

const historyPredictProFeatureID = "predict_capability_pro"

// historyEffectivePredictRail 读 wx 已存选用并复核 Pro 权益；失效回基础。
func historyEffectivePredictRail(ctx context.Context, wxID int64, deviceNo string) string {
	if wxID <= 0 {
		return "basic"
	}
	key, err := cachekit.PredictRailChoiceKey(wxID)
	if err != nil {
		return "basic"
	}
	val, ok, getErr := historyLACache.Get(ctx, key)
	if getErr != nil || !ok || strings.ToLower(strings.TrimSpace(val)) != "pro" {
		return "basic"
	}
	active, _, entErr := cashclient.RemoteFeatureEntitlement(ctx, wxID, historyPredictProFeatureID)
	if entErr != nil {
		glog.Warningf(ctx, "[history-la] entitlement_err wxId=%d err=%v", wxID, entErr)
		return "basic"
	}
	if !active {
		_ = historyLACache.Set(ctx, key, "basic")
		_ = voiceclient.NotifyPredictProExpiryRollback(ctx, wxID, deviceNo)
		return "basic"
	}
	return "pro"
}
