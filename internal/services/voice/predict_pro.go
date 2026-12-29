// Pro 轨只读：数字与展示快照由 python-prediction 权威写入。Go 只通知 Python、读 Redis、消费叫醒。
package voice

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	historyclient "hello/internal/clients/history"
	predictionclient "hello/internal/clients/prediction"
	"hello/internal/platform/cachekit"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/glog"
)

// PredictProAlert Redis/snapshot 告警项。
type PredictProAlert struct {
	Level   int    `json:"level"`
	EventId int64  `json:"eventId"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func loadJSONList[T any](ctx context.Context, key string) []T {
	val, ok, err := predictImminentCache.Get(ctx, key)
	if err != nil || !ok || strings.TrimSpace(val) == "" {
		return []T{}
	}
	var list []T
	if json.Unmarshal([]byte(val), &list) != nil || list == nil {
		return []T{}
	}
	return list
}

// LoadPredictProImminentPending 读 Pro imminent；缺键空列表。
func LoadPredictProImminentPending(ctx context.Context, deviceNo string) ([]PredictImminentPendingItem, error) {
	deviceNo = strings.TrimSpace(deviceNo)
	if deviceNo == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	key, err := cachekit.PredictProImminentPendingKey(deviceNo)
	if err != nil {
		return nil, err
	}
	return loadJSONList[PredictImminentPendingItem](ctx, key), nil
}

// LoadPredictProActiveEta 读 Pro active-eta。
func LoadPredictProActiveEta(ctx context.Context, deviceNo string) ([]PredictActiveEtaItem, error) {
	deviceNo = strings.TrimSpace(deviceNo)
	if deviceNo == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	key, err := cachekit.PredictProActiveEtaKey(deviceNo)
	if err != nil {
		return nil, err
	}
	return loadJSONList[PredictActiveEtaItem](ctx, key), nil
}

// LoadPredictProAlerts 读 Pro 告警。
func LoadPredictProAlerts(ctx context.Context, deviceNo string) []PredictProAlert {
	key, err := cachekit.PredictProAlertsKey(strings.TrimSpace(deviceNo))
	if err != nil {
		return []PredictProAlert{}
	}
	return loadJSONList[PredictProAlert](ctx, key)
}

// InvalidatePredictProImminent CUD 立刻作废 Pro imminent；不 Refresh。
func InvalidatePredictProImminent(ctx context.Context, deviceNo string) {
	deviceNo = strings.TrimSpace(deviceNo)
	if deviceNo == "" {
		return
	}
	key, err := cachekit.PredictProImminentPendingKey(deviceNo)
	if err != nil {
		return
	}
	if delErr := predictImminentCache.Del(ctx, key); delErr != nil {
		glog.Warningf(ctx, "[predict-pro] del pending failed deviceNoLen=%d err=%v", len(deviceNo), delErr)
	}
}

// NotifyPredictProDeliver 异步预热 ML 窗后通知 Python 学习送达；失败只打日志，不写 Pro 键。
func NotifyPredictProDeliver(ctx context.Context, deviceNo, mutation string, createdNonAppointment bool, wxID int64) {
	_ = ctx
	deviceNo = strings.TrimSpace(deviceNo)
	if deviceNo == "" {
		return
	}
	mut := strings.TrimSpace(mutation)
	go func() {
		bg, cancel := context.WithTimeout(context.Background(), 120*time.Second)
		defer cancel()
		if err := historyclient.WarmupPredictMlHistoryWindow(bg, deviceNo); err != nil {
			glog.Warningf(bg, "[predict-pro] ml window warmup failed deviceNoLen=%d err=%v", len(deviceNo), err)
		}
		predictionclient.NotifyDeliverAsync(predictionclient.DeliverNotify{
			DeviceNo:              deviceNo,
			Mutation:              mut,
			CreatedNonAppointment: createdNonAppointment,
			WxID:                  wxID,
		})
	}()
}

// NotifyPredictProRecompute 内部兼容入口：有有效 Pro 绑定才通知 Python，MUST NOT 写 Pro 键。
func NotifyPredictProRecompute(ctx context.Context, deviceNo string, createdNonAppointment bool) {
	deviceNo = strings.TrimSpace(deviceNo)
	if deviceNo == "" {
		return
	}
	if !DeviceHasActivePredictProBinding(ctx, deviceNo) {
		return
	}
	mut := "update"
	if createdNonAppointment {
		mut = "create"
	}
	NotifyPredictProDeliver(ctx, deviceNo, mut, createdNonAppointment, 0)
}

// ApplyPredictProAfterWrite Python 写回后只 Refresh 并对指定 wx 做 Pro 进窗补发，MUST NOT 写 Pro 键。
func ApplyPredictProAfterWrite(ctx context.Context, deviceNo string, wxID int64) {
	deviceNo = strings.TrimSpace(deviceNo)
	if deviceNo == "" || wxID <= 0 {
		return
	}
	refreshUnifiedLiveActivity(ctx, deviceNo)
	catchUpImminentForWx(ctx, deviceNo, wxID, PredictRailPro)
}

// LoadPredictImminentPendingForWx 内部 GET：按 wx 有效选用读对应轨；Pro 空键不回填基础。
func LoadPredictImminentPendingForWx(ctx context.Context, deviceNo string, wxID int64) ([]PredictImminentPendingItem, error) {
	rail, expired := ResolveEffectivePredictRail(ctx, wxID)
	if expired {
		refreshUnifiedLiveActivity(ctx, deviceNo)
		catchUpImminentForWx(ctx, deviceNo, wxID, PredictRailBasic)
	}
	if rail == PredictRailPro {
		return LoadPredictProImminentPending(ctx, deviceNo)
	}
	return LoadPredictImminentPending(ctx, deviceNo)
}

// LoadPredictActiveEtaForWx 内部 GET active-eta 按轨。
func LoadPredictActiveEtaForWx(ctx context.Context, deviceNo string, wxID int64) ([]PredictActiveEtaItem, error) {
	rail, expired := ResolveEffectivePredictRail(ctx, wxID)
	if expired {
		refreshUnifiedLiveActivity(ctx, deviceNo)
		catchUpImminentForWx(ctx, deviceNo, wxID, PredictRailBasic)
	}
	if rail == PredictRailPro {
		return LoadPredictProActiveEta(ctx, deviceNo)
	}
	return LoadPredictActiveEta(ctx, deviceNo)
}
