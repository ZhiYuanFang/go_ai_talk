// Pro 展示快照：页面/Hub/锁屏只读本键；数字与展示态由 Go 裁定后写入。
package voice

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	predictionclient "hello/internal/clients/prediction"
	"hello/internal/platform/cachekit"
)

const (
	PredictProDisplayIncomplete = "incomplete"
	PredictProDisplayTraining   = "training"
	PredictProDisplayRetraining = "retraining"
	PredictProDisplayUpdating   = "updating"
	PredictProDisplayReady      = "ready"
	PredictProDisplayFailed     = "failed"

	PredictProFailPredictionUnconfigured = "prediction_unconfigured"
	PredictProFailPredictionUnreachable  = "prediction_unreachable"
	PredictProFailPredictionHTTP         = "prediction_http"
	PredictProFailPredictionParse        = "prediction_parse"
	PredictProFailForecastOffUnreadable  = "forecast_off_unreadable"
	PredictProFailRedisPendingWrite      = "redis_pending_write"
	PredictProFailRedisDisplayWrite      = "redis_display_write"
)

// PredictProDisplay 展示快照。
type PredictProDisplay struct {
	Events             []PredictImminentPendingItem `json:"events"`
	Alerts             []PredictProAlert            `json:"alerts"`
	ActiveEtas         []PredictActiveEtaItem       `json:"activeEtas"`
	DisplayStatus      string                       `json:"displayStatus"`
	Message            string                       `json:"message"`
	SampleCount        int                          `json:"sampleCount,omitempty"`
	SampleGate         int                          `json:"sampleGate,omitempty"`
	DisplayFailReason  string                       `json:"displayFailReason,omitempty"`
	DisplayFailMessage string                       `json:"displayFailMessage,omitempty"`
	DisplayFailDetail  string                       `json:"displayFailDetail,omitempty"`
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
	if strings.TrimSpace(d.DisplayStatus) != PredictProDisplayFailed {
		d.DisplayFailReason = ""
		d.DisplayFailMessage = ""
		d.DisplayFailDetail = ""
	}
	d.Events = applyIntegerExpectAmountList(d.Events)
	return d
}

func predictProDisplayFailMessage(reason string) string {
	switch strings.TrimSpace(reason) {
	case PredictProFailPredictionUnconfigured:
		return "预测服务未配置"
	case PredictProFailPredictionUnreachable:
		return "预测服务调用失败"
	case PredictProFailPredictionHTTP:
		return "预测服务返回错误"
	case PredictProFailPredictionParse:
		return "预测服务响应无法解析"
	case PredictProFailForecastOffUnreadable:
		return "关闭推演集合读不到"
	case PredictProFailRedisPendingWrite:
		return "Pro 推送待办写入失败"
	case PredictProFailRedisDisplayWrite:
		return "展示快照写入失败"
	default:
		return "这次预测更新失败"
	}
}

func applyPredictProDisplayFail(d *PredictProDisplay, reason, detail string) {
	if d == nil {
		return
	}
	d.DisplayFailReason = strings.TrimSpace(reason)
	d.DisplayFailMessage = predictProDisplayFailMessage(reason)
	d.DisplayFailDetail = predictionclient.SanitizeFailDetail(detail)
}

func clearPredictProDisplayFail(d *PredictProDisplay) {
	if d == nil {
		return
	}
	d.DisplayFailReason = ""
	d.DisplayFailMessage = ""
	d.DisplayFailDetail = ""
}

func classifyPredictProDeliverFail(err error) (reason, detail string) {
	if err == nil {
		return PredictProFailPredictionParse, "prediction deliver 返回空结果"
	}
	var callErr *predictionclient.CallError
	if errors.As(err, &callErr) && callErr != nil {
		detail = callErr.Detail
		if detail == "" {
			detail = callErr.Error()
		}
		switch callErr.Kind {
		case predictionclient.FailKindUnconfigured:
			return PredictProFailPredictionUnconfigured, detail
		case predictionclient.FailKindUnreachable:
			return PredictProFailPredictionUnreachable, detail
		case predictionclient.FailKindHTTP:
			return PredictProFailPredictionHTTP, detail
		case predictionclient.FailKindParse:
			return PredictProFailPredictionParse, detail
		}
	}
	return PredictProFailPredictionUnreachable, err.Error()
}

func predictProNotifyPayload(deviceNo string, disp PredictProDisplay) map[string]interface{} {
	disp = normalizePredictProDisplay(disp)
	payload := map[string]interface{}{
		"deviceNo":      deviceNo,
		"events":        disp.Events,
		"alerts":        disp.Alerts,
		"activeEtas":    disp.ActiveEtas,
		"displayStatus": disp.DisplayStatus,
		"message":       disp.Message,
		"sampleCount":   disp.SampleCount,
		"sampleGate":    disp.SampleGate,
	}
	if disp.DisplayStatus == PredictProDisplayFailed {
		payload["displayFailReason"] = disp.DisplayFailReason
		payload["displayFailMessage"] = disp.DisplayFailMessage
		payload["displayFailDetail"] = disp.DisplayFailDetail
	}
	return payload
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

// PredictProPushAndDisplayEmpty 切轨补算的空结果判定。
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
