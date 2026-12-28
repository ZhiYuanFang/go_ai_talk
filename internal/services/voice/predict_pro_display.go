// Pro 展示快照：页面/Hub/锁屏读本键；推送对账仍读 propending / proactiveeta。
package voice

import (
	"context"
	"encoding/json"
	"strings"

	"hello/internal/platform/cachekit"
	"hello/internal/platform/redismsgkit"

	"github.com/gogf/gf/v2/os/glog"
)

const (
	PredictProDisplayIncomplete = "incomplete"
	PredictProDisplayTraining   = "training"
	PredictProDisplayRetraining = "retraining"
	PredictProDisplayUpdating   = "updating"
	PredictProDisplayReady      = "ready"
	PredictProDisplayFailed     = "failed"
)

// PredictProDisplay 展示快照。
type PredictProDisplay struct {
	Events        []PredictImminentPendingItem `json:"events"`
	Alerts        []PredictProAlert            `json:"alerts"`
	ActiveEtas    []PredictActiveEtaItem       `json:"activeEtas"`
	DisplayStatus string                       `json:"displayStatus"`
	Message       string                       `json:"message"`
	SampleCount   int                          `json:"sampleCount,omitempty"`
	SampleGate    int                          `json:"sampleGate,omitempty"`
}

func predictProDisplayMessage(status, reason string) string {
	switch strings.TrimSpace(status) {
	case PredictProDisplayTraining:
		return "正在训练预测模型，完成后会自动更新数字"
	case PredictProDisplayRetraining:
		return "正在根据新记录重新学习，当前数字仍可参考"
	case PredictProDisplayUpdating:
		return "正在根据新记录更新预测，当前数字仍可参考"
	case PredictProDisplayFailed:
		return "这次预测更新失败，暂时仍显示上一份结果"
	case PredictProDisplayIncomplete:
		if strings.TrimSpace(reason) == "insufficient_samples" {
			return "喂养记录还不够，暂时无法给出 Pro 预测"
		}
		return "机器学习尚未完成，暂时无法给出 Pro 预测"
	case PredictProDisplayReady:
		return "预测已更新"
	default:
		return "预测状态暂时未知"
	}
}

func emptyPredictProDisplay() PredictProDisplay {
	return PredictProDisplay{
		Events:        []PredictImminentPendingItem{},
		Alerts:        []PredictProAlert{},
		ActiveEtas:    []PredictActiveEtaItem{},
		DisplayStatus: PredictProDisplayIncomplete,
		Message:       predictProDisplayMessage(PredictProDisplayIncomplete, ""),
	}
}

func normalizePredictProDisplay(d PredictProDisplay) PredictProDisplay {
	if d.Events == nil {
		d.Events = []PredictImminentPendingItem{}
	}
	if d.Alerts == nil {
		d.Alerts = []PredictProAlert{}
	}
	if d.ActiveEtas == nil {
		d.ActiveEtas = []PredictActiveEtaItem{}
	}
	if strings.TrimSpace(d.DisplayStatus) == "" {
		d.DisplayStatus = PredictProDisplayIncomplete
	}
	if strings.TrimSpace(d.Message) == "" {
		d.Message = predictProDisplayMessage(d.DisplayStatus, "")
	}
	return d
}

func displayHasNumbers(d PredictProDisplay) bool {
	return len(d.Events) > 0 || len(d.ActiveEtas) > 0
}

// LoadPredictProDisplay 读展示快照；缺键时回落到当前推送键，便于发版过渡。
func LoadPredictProDisplay(ctx context.Context, deviceNo string) (PredictProDisplay, error) {
	deviceNo = strings.TrimSpace(deviceNo)
	out := emptyPredictProDisplay()
	if deviceNo == "" {
		return out, nil
	}
	key, err := cachekit.PredictProDisplayKey(deviceNo)
	if err != nil {
		return out, err
	}
	val, ok, getErr := predictImminentCache.Get(ctx, key)
	if getErr != nil {
		return out, getErr
	}
	if ok && strings.TrimSpace(val) != "" {
		var stored PredictProDisplay
		if json.Unmarshal([]byte(val), &stored) == nil {
			return normalizePredictProDisplay(stored), nil
		}
	}
	events, err := LoadPredictProImminentPending(ctx, deviceNo)
	if err != nil {
		return out, err
	}
	etas, err := LoadPredictProActiveEta(ctx, deviceNo)
	if err != nil {
		return out, err
	}
	out.Events = events
	out.Alerts = LoadPredictProAlerts(ctx, deviceNo)
	out.ActiveEtas = etas
	if displayHasNumbers(out) {
		out.DisplayStatus = PredictProDisplayReady
		out.Message = predictProDisplayMessage(PredictProDisplayReady, "")
	}
	return normalizePredictProDisplay(out), nil
}

func savePredictProDisplay(ctx context.Context, deviceNo string, d PredictProDisplay) error {
	key, err := cachekit.PredictProDisplayKey(deviceNo)
	if err != nil {
		return err
	}
	d = normalizePredictProDisplay(d)
	if err := writeJSONKey(ctx, key, d); err != nil {
		return err
	}
	publishPredictProDisplay(ctx, deviceNo, d)
	return nil
}

// MarkPredictProDisplayStatus 保留上一份数字，只改展示态并通知。
func MarkPredictProDisplayStatus(ctx context.Context, deviceNo, status, reason string) {
	deviceNo = strings.TrimSpace(deviceNo)
	if deviceNo == "" {
		return
	}
	cur, err := LoadPredictProDisplay(ctx, deviceNo)
	if err != nil {
		glog.Warningf(ctx, "[predict-pro] load display failed deviceNoLen=%d err=%v", len(deviceNo), err)
		cur = emptyPredictProDisplay()
	}
	cur.DisplayStatus = strings.TrimSpace(status)
	cur.Message = predictProDisplayMessage(cur.DisplayStatus, reason)
	if err := savePredictProDisplay(ctx, deviceNo, cur); err != nil {
		glog.Warningf(ctx, "[predict-pro] save display status failed deviceNoLen=%d err=%v", len(deviceNo), err)
	}
}

func publishPredictProDisplay(ctx context.Context, deviceNo string, d PredictProDisplay) {
	payload := map[string]interface{}{
		"deviceNo":      deviceNo,
		"events":        d.Events,
		"alerts":        d.Alerts,
		"activeEtas":    d.ActiveEtas,
		"displayStatus": d.DisplayStatus,
		"message":       d.Message,
		"sampleCount":   d.SampleCount,
		"sampleGate":    d.SampleGate,
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return
	}
	if err := redismsgkit.DefaultPublisher().Publish(ctx, redismsgkit.ChannelAppPredictProNotify, string(raw)); err != nil {
		glog.Warningf(ctx, "[predict-pro] publish display failed deviceNoLen=%d err=%v", len(deviceNo), err)
	}
}

// PredictProPushAndDisplayEmpty 切轨异步补 infer 的空结果判定。
func PredictProPushAndDisplayEmpty(ctx context.Context, deviceNo string) bool {
	pending, err := LoadPredictProImminentPending(ctx, deviceNo)
	if err != nil {
		return false
	}
	disp, err := LoadPredictProDisplay(ctx, deviceNo)
	if err != nil {
		return false
	}
	return len(pending) == 0 && !displayHasNumbers(disp)
}

// CanSubscribePredictProSSE 只读：当前选用 Pro 且权益有效。不改写选用。
func CanSubscribePredictProSSE(ctx context.Context, wxID int64) bool {
	rail, _ := PeekEffectivePredictRail(ctx, wxID)
	return rail == PredictRailPro
}
