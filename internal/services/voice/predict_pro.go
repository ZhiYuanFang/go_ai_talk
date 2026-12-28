// Pro 轨权威写入：prediction 推理成功后整表替换 Pro pending/alerts，并合并预约约定。
// 同时写展示快照。推理失败保持空推送键，展示保留上一份，禁止用基础轨回填。本文件不改基础 PUT 键。
package voice

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	predictionclient "hello/internal/clients/prediction"
	"hello/internal/platform/cachekit"
	"hello/internal/platform/eventkit"
	"hello/internal/platform/httpmeta"
	"hello/internal/shared/mq"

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

func writeJSONKey(ctx context.Context, key string, v interface{}) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return predictImminentCache.Set(ctx, key, string(raw))
}

func fetchAppointmentNextAt(ctx context.Context, deviceNo string, eventID int64) int64 {
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("DEVICE_SERVICE_URL")), "/")
	secret := strings.TrimSpace(os.Getenv("DEVICE_GATEWAY_INTERNAL_SECRET"))
	if base == "" || secret == "" || eventID <= 0 {
		return 0
	}
	u, err := url.Parse(base + "/device/internal/api/appointment/next")
	if err != nil {
		return 0
	}
	q := u.Query()
	q.Set("deviceNo", deviceNo)
	q.Set("eventId", strconv.FormatInt(eventID, 10))
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return 0
	}
	req.Header.Set(httpmeta.HeaderDeviceGatewayInternalSecret, secret)
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return 0
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	var env struct {
		Code int `json:"code"`
		Data struct {
			NextAt int64 `json:"nextAt"`
		} `json:"data"`
	}
	if json.Unmarshal(body, &env) != nil || env.Code != 0 {
		return 0
	}
	return env.Data.NextAt
}

func mergeAppointmentPending(ctx context.Context, deviceNo string, items []PredictImminentPendingItem) []PredictImminentPendingItem {
	events, err := DeviceAdmin().ListEvents(ctx)
	if err != nil {
		glog.Warningf(ctx, "[predict-pro] list_events_err err=%v", err)
		return items
	}
	seen := map[int64]struct{}{}
	for _, it := range items {
		seen[it.EventId] = struct{}{}
	}
	for _, ev := range events {
		if ev.IsAppointment != 1 || ev.Id <= 0 {
			continue
		}
		if _, ok := seen[ev.Id]; ok {
			continue
		}
		nextAt := fetchAppointmentNextAt(ctx, deviceNo, ev.Id)
		if nextAt <= 0 {
			continue
		}
		items = append(items, PredictImminentPendingItem{
			EventId: ev.Id,
			NextAt:  nextAt,
			Title:   strings.TrimSpace(ev.Name),
		})
		seen[ev.Id] = struct{}{}
	}
	return items
}

func publishPendingDelays(ctx context.Context, deviceNo, rail string, items []PredictImminentPendingItem) {
	pub, pubErr := mq.NewHTTPPublisherForDelayed()
	if pubErr != nil {
		glog.Warningf(ctx, "[predict-pro] delay publisher unavailable err=%v", pubErr)
		return
	}
	now := time.Now().Unix()
	leadSec := predictImminentLeadSeconds()
	for _, it := range items {
		delayMs := (it.NextAt - leadSec - now) * 1000
		if delayMs < 0 {
			delayMs = 0
		}
		if delayMs > predictImminentMaxDelayMs {
			continue
		}
		payload := predictImminentFirePayload{
			DeviceNo:          deviceNo,
			EventId:           it.EventId,
			NextAt:            it.NextAt,
			Title:             it.Title,
			ExpectKind:        it.ExpectKind,
			ExpectDurationSec: it.ExpectDurationSec,
			ExpectAmount:      it.ExpectAmount,
			ExpectUnit:        it.ExpectUnit,
			Rail:              rail,
		}
		if err := pub.PublishDelayed(ctx, eventkit.RoutingVoicePredictImminentFire.String(), delayMs, payload); err != nil {
			glog.Warningf(ctx, "[predict-pro] PublishDelayed failed eventId=%d err=%v", it.EventId, err)
		}
	}
}

// stripMergeRootExpect 合并根只保留 nextAt，禁止把 expect 写入 Pro imminent。
func stripMergeRootExpect(ctx context.Context, items []PredictImminentPendingItem) {
	events, err := DeviceAdmin().ListEvents(ctx)
	if err != nil {
		return
	}
	childCount := map[int64]int{}
	for _, ev := range events {
		if ev.ParentId > 0 {
			childCount[ev.ParentId]++
		}
	}
	merge := map[int64]struct{}{}
	for _, ev := range events {
		if ev.Id <= 0 || ev.ParentId > 0 || ev.MergePredict != 1 {
			continue
		}
		if childCount[ev.Id] > 0 {
			merge[ev.Id] = struct{}{}
		}
	}
	for i := range items {
		if _, ok := merge[items[i].EventId]; !ok {
			continue
		}
		items[i].ExpectKind = ""
		items[i].ExpectDurationSec = 0
		items[i].ExpectAmount = 0
		items[i].ExpectUnit = ""
	}
}

// WritePredictProFromInfer 推理成功后整表写 Pro 待办与 alerts，合并预约，投递 Pro 延时消息并 Refresh。
func WritePredictProFromInfer(ctx context.Context, deviceNo string, infer *predictionclient.InferResult) error {
	deviceNo = strings.TrimSpace(deviceNo)
	if infer == nil || !infer.Ready {
		return gerror.NewCode(gcode.CodeInternalError, "推理未就绪")
	}
	items := make([]PredictImminentPendingItem, 0, len(infer.Events))
	for _, ev := range infer.Events {
		if ev.EventId <= 0 || ev.NextAt <= 0 {
			continue
		}
		item := PredictImminentPendingItem{
			EventId:         ev.EventId,
			NextAt:          ev.NextAt,
			Title:           strings.TrimSpace(ev.Title),
			ParentEventName: strings.TrimSpace(ev.ParentEventName),
		}
		kind := strings.TrimSpace(ev.ExpectKind)
		if kind == "duration" && ev.ExpectDurationSec > 0 {
			item.ExpectKind = kind
			item.ExpectDurationSec = ev.ExpectDurationSec
		} else if kind == "amount" && ev.ExpectAmount > 0 {
			item.ExpectKind = kind
			item.ExpectAmount = ev.ExpectAmount
			item.ExpectUnit = strings.TrimSpace(ev.ExpectUnit)
		}
		items = append(items, item)
	}
	stripMergeRootExpect(ctx, items)
	items = mergeAppointmentPending(ctx, deviceNo, items)
	pendingKey, err := cachekit.PredictProImminentPendingKey(deviceNo)
	if err != nil {
		return err
	}
	if len(items) == 0 {
		_ = predictImminentCache.Del(ctx, pendingKey)
	} else if err := writeJSONKey(ctx, pendingKey, items); err != nil {
		return err
	}
	alerts := make([]PredictProAlert, 0, len(infer.Alerts))
	for _, a := range infer.Alerts {
		alerts = append(alerts, PredictProAlert{Level: a.Level, EventId: a.EventId, Code: a.Code, Message: a.Message})
	}
	alertKey, err := cachekit.PredictProAlertsKey(deviceNo)
	if err != nil {
		return err
	}
	if err := writeJSONKey(ctx, alertKey, alerts); err != nil {
		return err
	}
	etas := make([]PredictActiveEtaItem, 0, len(infer.ActiveEtas))
	for _, eta := range infer.ActiveEtas {
		if eta.LeafEventId <= 0 || eta.StartAt <= 0 {
			continue
		}
		rootID := eta.RootEventId
		if rootID <= 0 {
			rootID = eta.LeafEventId
		}
		etas = append(etas, PredictActiveEtaItem{
			RootEventId: rootID,
			LeafEventId: eta.LeafEventId,
			HistoryId:   strings.TrimSpace(eta.HistoryId),
			Title:       strings.TrimSpace(eta.Title),
			StartAt:     eta.StartAt,
			ExpectEndAt: eta.ExpectEndAt,
		})
	}
	etaKey, err := cachekit.PredictProActiveEtaKey(deviceNo)
	if err != nil {
		return err
	}
	if err := writeJSONKey(ctx, etaKey, etas); err != nil {
		return err
	}
	publishPendingDelays(ctx, deviceNo, PredictRailPro, items)
	status := PredictProDisplayReady
	if infer.RetrainStarted {
		status = PredictProDisplayRetraining
	}
	disp := PredictProDisplay{
		Events:        items,
		Alerts:        alerts,
		ActiveEtas:    etas,
		DisplayStatus: status,
		Message:       predictProDisplayMessage(status, ""),
		SampleCount:   infer.SampleCount,
	}
	if err := savePredictProDisplay(ctx, deviceNo, disp); err != nil {
		glog.Warningf(ctx, "[predict-pro] save display failed deviceNoLen=%d err=%v", len(deviceNo), err)
	}
	refreshUnifiedLiveActivity(ctx, deviceNo)
	return nil
}

// EnsurePredictProModel 无模型则首训，再 infer 写 Pro 待办。不改任何 wx 选用。
func EnsurePredictProModel(ctx context.Context, deviceNo string) error {
	deviceNo = strings.TrimSpace(deviceNo)
	if deviceNo == "" {
		return gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	MarkPredictProDisplayStatus(ctx, deviceNo, PredictProDisplayTraining, "")
	tr, err := predictionclient.Train(ctx, deviceNo)
	if err != nil {
		MarkPredictProDisplayStatus(ctx, deviceNo, PredictProDisplayFailed, "")
		return err
	}
	if tr == nil || !tr.Trained {
		glog.Warningf(ctx, "[predict-pro] ensure skip train deviceNoLen=%d reason=%s", len(deviceNo), trReason(tr))
		MarkPredictProDisplayStatus(ctx, deviceNo, PredictProDisplayIncomplete, trReason(tr))
		return nil
	}
	return RecomputePredictPro(ctx, deviceNo, false)
}

func trReason(tr *predictionclient.TrainResult) string {
	if tr == nil {
		return "nil"
	}
	return tr.Reason
}

// RecomputePredictPro CUD/开通后：有有效 Pro 绑定才 infer。失败保持空推送键，展示保留上一份。
func RecomputePredictPro(ctx context.Context, deviceNo string, createdNonAppointment bool) error {
	deviceNo = strings.TrimSpace(deviceNo)
	if deviceNo == "" {
		return gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	if !DeviceHasActivePredictProBinding(ctx, deviceNo) {
		return nil
	}
	MarkPredictProDisplayStatus(ctx, deviceNo, PredictProDisplayUpdating, "")
	infer, err := predictionclient.Infer(ctx, deviceNo, createdNonAppointment)
	if err != nil {
		glog.Warningf(ctx, "[predict-pro] infer failed deviceNoLen=%d err=%v (pro push keys stay empty)", len(deviceNo), err)
		MarkPredictProDisplayStatus(ctx, deviceNo, PredictProDisplayFailed, "")
		return err
	}
	if infer == nil || !infer.Ready {
		glog.Warningf(ctx, "[predict-pro] infer not ready deviceNoLen=%d reason=%s", len(deviceNo), inferReason(infer))
		MarkPredictProDisplayStatus(ctx, deviceNo, PredictProDisplayIncomplete, inferReason(infer))
		return nil
	}
	return WritePredictProFromInfer(ctx, deviceNo, infer)
}

// HandlePredictProRetrainDone 重训结束回调：成功则立刻再 infer，失败则保留展示。
func HandlePredictProRetrainDone(ctx context.Context, deviceNo string, ok bool, reason string) error {
	deviceNo = strings.TrimSpace(deviceNo)
	if deviceNo == "" {
		return gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	if !ok {
		MarkPredictProDisplayStatus(ctx, deviceNo, PredictProDisplayFailed, reason)
		return nil
	}
	return RecomputePredictPro(ctx, deviceNo, false)
}

func inferReason(infer *predictionclient.InferResult) string {
	if infer == nil {
		return "nil"
	}
	return infer.Reason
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
