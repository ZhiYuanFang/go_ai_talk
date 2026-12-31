// Pro 统一写回：向 Python 取原料 JSON，按 1 小时规则裁定后写 Redis 并 PUBLISH。
package voice

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	historyclient "hello/internal/clients/history"
	predictionclient "hello/internal/clients/prediction"
	"hello/internal/model/entity"
	"hello/internal/platform/cachekit"
	"hello/internal/platform/eventkit"
	"hello/internal/platform/httpmeta"
	"hello/internal/platform/redismsgkit"
	"hello/internal/shared/mq"

	"github.com/gogf/gf/v2/os/glog"
)

const predictProHoldSec int64 = 3600
const predictProMissedTipsMax = 3

// 与当前纪元 unix 秒同量级；16 位等非秒值不得进入写回。
const predictUnixSecMin int64 = 1_000_000_000
const predictUnixSecMax int64 = 1_000_000_000_000

func isPredictUnixSecond(ts int64) bool {
	return ts >= predictUnixSecMin && ts < predictUnixSecMax
}

// PredictProWriteReq 统一写回入参。
type PredictProWriteReq struct {
	DeviceNo              string
	Mutation              string
	CreatedNonAppointment bool
	WxID                  int64
	HistoryID             int64
	EventID               int64
	EventNumber           int64
	StartTime             int64
	EndTime               int64
}

type predictProCatalog struct {
	byID       map[int64]entity.Event
	childCount map[int64]int
}

var (
	predictProWriteMu      sync.Mutex
	predictProWriteGen     = map[string]uint64{}
	predictProWriteRunning = map[string]bool{}
	predictProWriteLatest  = map[string]PredictProWriteReq{}
)

func predictProMutationRank(mut string) int {
	switch strings.ToLower(strings.TrimSpace(mut)) {
	case "update", "delete":
		return 4
	case "create":
		return 3
	case "rebuild", "retrain":
		return 2
	default:
		return 1
	}
}

func mergePredictProWriteReq(old, neu PredictProWriteReq) PredictProWriteReq {
	if predictProMutationRank(neu.Mutation) >= predictProMutationRank(old.Mutation) {
		if neu.WxID <= 0 {
			neu.WxID = old.WxID
		}
		return neu
	}
	if old.WxID <= 0 {
		old.WxID = neu.WxID
	}
	return old
}

// StartPredictProWriteback 异步统一写回；同一宝宝单飞，进行中再来则记最新请求。
func StartPredictProWriteback(req PredictProWriteReq) {
	dn := strings.TrimSpace(req.DeviceNo)
	if dn == "" {
		return
	}
	req.DeviceNo = dn
	predictProWriteMu.Lock()
	if prev, ok := predictProWriteLatest[dn]; ok {
		req = mergePredictProWriteReq(prev, req)
	}
	predictProWriteLatest[dn] = req
	predictProWriteGen[dn]++
	if predictProWriteRunning[dn] {
		predictProWriteMu.Unlock()
		return
	}
	predictProWriteRunning[dn] = true
	predictProWriteMu.Unlock()
	go runPredictProWriteLoop(dn)
}

func runPredictProWriteLoop(deviceNo string) {
	for {
		predictProWriteMu.Lock()
		req := predictProWriteLatest[deviceNo]
		gen := predictProWriteGen[deviceNo]
		predictProWriteMu.Unlock()

		ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
		runPredictProWriteback(ctx, req, gen)
		cancel()

		predictProWriteMu.Lock()
		if predictProWriteGen[deviceNo] == gen {
			predictProWriteRunning[deviceNo] = false
			delete(predictProWriteLatest, deviceNo)
			predictProWriteMu.Unlock()
			return
		}
		predictProWriteMu.Unlock()
	}
}

func predictProWriteStillCurrent(deviceNo string, gen uint64) bool {
	predictProWriteMu.Lock()
	defer predictProWriteMu.Unlock()
	return predictProWriteGen[deviceNo] == gen
}

func isPredictProCUD(mutation string) bool {
	switch strings.ToLower(strings.TrimSpace(mutation)) {
	case "create", "update", "delete":
		return true
	default:
		return false
	}
}

func isPredictProForceReplace(mutation string) bool {
	switch strings.ToLower(strings.TrimSpace(mutation)) {
	case "rebuild", "retrain":
		return true
	default:
		return false
	}
}

func loadPredictProCatalog(ctx context.Context) predictProCatalog {
	out := predictProCatalog{byID: map[int64]entity.Event{}, childCount: map[int64]int{}}
	events, err := DeviceAdmin().ListEvents(ctx)
	if err != nil {
		return out
	}
	for _, ev := range events {
		if ev.Id <= 0 {
			continue
		}
		out.byID[ev.Id] = ev
		if ev.ParentId > 0 {
			out.childCount[ev.ParentId]++
		}
	}
	return out
}

func (c predictProCatalog) rootID(eventID int64) int64 {
	cur := eventID
	seen := map[int64]struct{}{}
	for cur > 0 {
		if _, ok := seen[cur]; ok {
			return cur
		}
		seen[cur] = struct{}{}
		ev, ok := c.byID[cur]
		if !ok || ev.ParentId <= 0 {
			return cur
		}
		cur = ev.ParentId
	}
	return eventID
}

func (c predictProCatalog) appointmentIDs() []int64 {
	out := make([]int64, 0)
	for id, ev := range c.byID {
		if ev.IsAppointment == 1 && ev.ParentId <= 0 {
			out = append(out, id)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func (c predictProCatalog) title(eventID int64) string {
	return strings.TrimSpace(c.byID[eventID].Name)
}

func (c predictProCatalog) parentEventName(eventID int64) string {
	ev, ok := c.byID[eventID]
	if !ok || ev.ParentId <= 0 {
		return ""
	}
	return c.title(c.rootID(eventID))
}

func forecastClosed(eventID int64, closed map[int64]struct{}, cat predictProCatalog) bool {
	if eventID <= 0 || len(closed) == 0 {
		return false
	}
	if _, ok := closed[eventID]; ok {
		return true
	}
	root := cat.rootID(eventID)
	_, ok := closed[root]
	return ok
}

func forecastClosedItem(it PredictImminentPendingItem, closed map[int64]struct{}, cat predictProCatalog) bool {
	root := pendingItemRootID(it, cat)
	if root <= 0 {
		return forecastClosed(it.EventId, closed, cat)
	}
	if _, ok := closed[root]; ok {
		return true
	}
	return forecastClosed(it.EventId, closed, cat)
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
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		glog.Warningf(ctx, "[predict-pro] appointment next failed eventId=%d err=%v", eventID, err)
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
	if json.Unmarshal(body, &env) == nil && env.Data.NextAt > 0 {
		return env.Data.NextAt
	}
	var flat struct {
		NextAt int64 `json:"nextAt"`
	}
	if json.Unmarshal(body, &flat) == nil {
		return flat.NextAt
	}
	return 0
}

func writePredictProJSON(ctx context.Context, key string, v interface{}) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return predictImminentCache.Set(ctx, key, string(raw))
}

func markPredictProDisplay(ctx context.Context, deviceNo, status, reason string) {
	markPredictProDisplayFail(ctx, deviceNo, status, reason, "", "")
}

func markPredictProDisplayFail(ctx context.Context, deviceNo, status, incompleteReason, failReason, failDetail string) {
	cur, _ := LoadPredictProDisplay(ctx, deviceNo)
	cur.DisplayStatus = status
	cur.Message = predictProDisplayMessage(status, incompleteReason)
	if status == PredictProDisplayFailed {
		applyPredictProDisplayFail(&cur, failReason, failDetail)
	} else {
		clearPredictProDisplayFail(&cur)
	}
	if key, err := cachekit.PredictProDisplayKey(deviceNo); err == nil {
		_ = writePredictProJSON(ctx, key, cur)
	}
	publishPredictProDisplay(ctx, deviceNo, cur)
}

func publishPredictProDisplay(ctx context.Context, deviceNo string, disp PredictProDisplay) {
	payload, err := json.Marshal(predictProNotifyPayload(deviceNo, disp))
	if err != nil {
		return
	}
	if pubErr := redismsgkit.DefaultPublisher().Publish(ctx, redismsgkit.ChannelAppPredictProNotify, string(payload)); pubErr != nil {
		glog.Warningf(ctx, "[predict-pro] publish failed deviceNoLen=%d err=%v", len(deviceNo), pubErr)
	}
}

func pendingFromDisplay(items []PredictImminentPendingItem) []PredictImminentPendingItem {
	out := make([]PredictImminentPendingItem, 0, len(items))
	for _, it := range items {
		it.MissedTips = nil
		it.LastStart = 0
		it.MedianSec = 0
		out = append(out, it)
	}
	return out
}

// filterClosedForecastPending 推送待办去掉关闭根及其子桶；展示结果不过滤。
func filterClosedForecastPending(items []PredictImminentPendingItem, closed map[int64]struct{}, cat predictProCatalog) []PredictImminentPendingItem {
	if len(closed) == 0 {
		return items
	}
	out := make([]PredictImminentPendingItem, 0, len(items))
	for _, it := range items {
		if forecastClosedItem(it, closed, cat) {
			continue
		}
		out = append(out, it)
	}
	return out
}

func appendMissedTip(tips []int64, oldNextAt int64) []int64 {
	if oldNextAt <= 0 {
		return tips
	}
	out := append([]int64{}, tips...)
	out = append(out, oldNextAt)
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	if len(out) > predictProMissedTipsMax {
		out = out[len(out)-predictProMissedTipsMax:]
	}
	return out
}

func pendingItemRootID(it PredictImminentPendingItem, cat predictProCatalog) int64 {
	if it.RootEventId > 0 {
		return it.RootEventId
	}
	if it.EventId <= 0 {
		return 0
	}
	if root := cat.rootID(it.EventId); root > 0 {
		return root
	}
	return it.EventId
}

func pythonEventRootID(ev predictionclient.EventPredict, cat predictProCatalog) int64 {
	if ev.RootEventId > 0 {
		return ev.RootEventId
	}
	if ev.EventId <= 0 {
		return 0
	}
	if root := cat.rootID(ev.EventId); root > 0 {
		return root
	}
	return ev.EventId
}

// normalizePredictProLeafIdentity 把旧根形状或叶子结果都写成叶子身份，并补齐 rootEventId。
func normalizePredictProLeafIdentity(item PredictImminentPendingItem, root int64, cat predictProCatalog) PredictImminentPendingItem {
	if root <= 0 {
		root = pendingItemRootID(item, cat)
	}
	if root > 0 {
		item.RootEventId = root
	}
	// 旧快照 eventId 仍是根、胜出子在 leafEventId 时，改回叶子身份，时刻保持裁定结果。
	if item.LeafEventId > 0 && item.EventId > 0 && cat.rootID(item.EventId) == item.EventId && item.LeafEventId != item.EventId {
		item.EventId = item.LeafEventId
		if title := cat.title(item.EventId); title != "" {
			item.Title = title
		}
		if parent := cat.parentEventName(item.EventId); parent != "" {
			item.ParentEventName = parent
		}
	}
	if item.LeafEventId <= 0 && item.EventId > 0 {
		item.LeafEventId = item.EventId
	}
	if strings.TrimSpace(item.Title) == "" && item.EventId > 0 {
		item.Title = cat.title(item.EventId)
	}
	return item
}

func fromPythonEvent(ev predictionclient.EventPredict, cat predictProCatalog) PredictImminentPendingItem {
	item := PredictImminentPendingItem{
		EventId:           ev.EventId,
		NextAt:            ev.NextAt,
		Title:             strings.TrimSpace(ev.Title),
		ParentEventName:   strings.TrimSpace(ev.ParentEventName),
		ExpectKind:        strings.TrimSpace(ev.ExpectKind),
		ExpectDurationSec: ev.ExpectDurationSec,
		ExpectAmount:      roundExpectAmount(ev.ExpectAmount),
		ExpectUnit:        strings.TrimSpace(ev.ExpectUnit),
		LastStart:         ev.LastStart,
		MedianSec:         ev.MedianSec,
		RootEventId:       ev.RootEventId,
	}
	if item.Title == "" {
		item.Title = cat.title(item.EventId)
	}
	if item.ParentEventName == "" {
		item.ParentEventName = cat.parentEventName(item.EventId)
	}
	if ev.LeafEventId > 0 {
		item.LeafEventId = ev.LeafEventId
	}
	return applyIntegerExpectAmount(normalizePredictProLeafIdentity(item, pythonEventRootID(ev, cat), cat))
}

func newOccurrence(old, neu PredictImminentPendingItem, cud bool) bool {
	if neu.LastStart <= 0 {
		return false
	}
	if old.LastStart > 0 && neu.LastStart > old.LastStart {
		return true
	}
	// 旧展示缺 lastStart 时，CUD 且新发生不早于旧猜，视为该桶已真记下。
	if cud && old.LastStart <= 0 && old.NextAt > 0 && neu.LastStart >= old.NextAt {
		return true
	}
	return false
}

// lastStartRolledBack 用本次 lastStart 变小识别历史回退；旧展示缺字段时不走这条。
func lastStartRolledBack(old PredictImminentPendingItem, thisLastStart int64) bool {
	if old.LastStart <= 0 || thisLastStart <= 0 {
		return false
	}
	return thisLastStart < old.LastStart
}

// thisWriteLastStart 优先用本次 Python 的 lastStart；该叶被省略时改看 ML 窗。
func thisWriteLastStart(neu *PredictImminentPendingItem, windowLastStart int64) int64 {
	if neu != nil && neu.LastStart > 0 {
		return neu.LastStart
	}
	if windowLastStart > 0 {
		return windowLastStart
	}
	return 0
}

// loadPredictProWindowLastStarts 读 ML 窗每叶最近一次开始时刻，供 Python 省略该叶时识别回退。
func loadPredictProWindowLastStarts(ctx context.Context, deviceNo string) map[int64]int64 {
	out := map[int64]int64{}
	key, err := cachekit.PredictMlHistoryKey(deviceNo)
	if err != nil || key == "" {
		return out
	}
	raw, ok, getErr := predictImminentCache.Get(ctx, key)
	if getErr != nil {
		glog.Warningf(ctx, "[predict-pro] ml window lastStart load failed deviceNoLen=%d err=%v", len(deviceNo), getErr)
		return out
	}
	if !ok || strings.TrimSpace(raw) == "" {
		return out
	}
	var rows []entity.History
	if json.Unmarshal([]byte(raw), &rows) != nil {
		glog.Warningf(ctx, "[predict-pro] ml window lastStart parse failed deviceNoLen=%d", len(deviceNo))
		return out
	}
	// 窗按 startTime 新到旧；每叶第一次出现就是该叶最近一次开始。
	for _, row := range rows {
		if row.EventId <= 0 || row.StartTime <= 0 {
			continue
		}
		if _, seen := out[row.EventId]; seen {
			continue
		}
		out[row.EventId] = row.StartTime
	}
	return out
}

func adjudicatePredictProItem(old PredictImminentPendingItem, hasOld bool, neu *PredictImminentPendingItem, now int64, cud bool, forceReplace bool, windowLastStart int64) (PredictImminentPendingItem, bool) {
	// 非 unix 秒旧猜立即作废，不套 1 小时留旧，也不写入漏记点。
	if hasOld && !isPredictUnixSecond(old.NextAt) {
		hasOld = false
		old = PredictImminentPendingItem{}
	}
	if neu != nil && !isPredictUnixSecond(neu.NextAt) {
		neu = nil
	}
	if !hasOld {
		if neu == nil || !isPredictUnixSecond(neu.NextAt) {
			return PredictImminentPendingItem{}, false
		}
		return *neu, true
	}
	if neu != nil && newOccurrence(old, *neu, cud) {
		out := *neu
		out.MissedTips = nil
		return out, true
	}
	// lastStart 回退：删除或改早最近一次后立刻换猜；Python 省略该叶则丢掉旧展示。
	if lastStartRolledBack(old, thisWriteLastStart(neu, windowLastStart)) {
		if neu == nil || !isPredictUnixSecond(neu.NextAt) {
			return PredictImminentPendingItem{}, false
		}
		out := *neu
		out.MissedTips = nil
		return out, true
	}
	// 刷新重训与重训完成二次写回强制换猜；未满 1 小时不清空已有漏记。
	if forceReplace {
		if neu == nil || !isPredictUnixSecond(neu.NextAt) {
			return PredictImminentPendingItem{}, false
		}
		out := *neu
		if now-old.NextAt > predictProHoldSec {
			out.MissedTips = appendMissedTip(old.MissedTips, old.NextAt)
		} else if len(old.MissedTips) > 0 {
			out.MissedTips = append([]int64{}, old.MissedTips...)
		}
		return out, true
	}
	// 正好 3600 秒仍留旧；超过 1 小时才换猜或省略。
	if now-old.NextAt <= predictProHoldSec {
		return old, true
	}
	if neu == nil || !isPredictUnixSecond(neu.NextAt) {
		return PredictImminentPendingItem{}, false
	}
	out := *neu
	out.MissedTips = appendMissedTip(old.MissedTips, old.NextAt)
	return out, true
}

func buildPredictProAlerts(items []PredictImminentPendingItem, now int64) []PredictProAlert {
	out := make([]PredictProAlert, 0)
	for _, it := range items {
		if it.EventId <= 0 || it.NextAt <= 0 || it.LastStart <= 0 || it.MedianSec <= 0 {
			continue
		}
		title := strings.TrimSpace(it.Title)
		if title == "" {
			title = "该事件"
		}
		elapsed := now - it.LastStart
		if elapsed > it.MedianSec*3/2 && now <= it.NextAt {
			out = append(out, PredictProAlert{Level: 2, EventId: it.EventId, Code: "long_gap", Message: title + "间隔明显长于近期节律"})
		} else if elapsed > 0 && elapsed < it.MedianSec*2/5 {
			out = append(out, PredictProAlert{Level: 1, EventId: it.EventId, Code: "short_gap", Message: title + "间隔明显短于近期节律"})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Level != out[j].Level {
			return out[i].Level > out[j].Level
		}
		return out[i].EventId < out[j].EventId
	})
	return out
}

func publishPredictProDelays(ctx context.Context, deviceNo string, items []PredictImminentPendingItem) {
	pub, err := mq.NewHTTPPublisherForDelayed()
	if err != nil {
		glog.Warningf(ctx, "[predict-pro] delayed publisher unavailable deviceNoLen=%d err=%v", len(deviceNo), err)
		return
	}
	now := time.Now().Unix()
	lead := predictImminentLeadSeconds()
	for _, it := range items {
		delayMs := (it.NextAt - lead - now) * 1000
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
			Rail:              PredictRailPro,
		}
		if err := pub.PublishDelayed(ctx, eventkit.RoutingVoicePredictImminentFire.String(), delayMs, payload); err != nil {
			glog.Warningf(ctx, "[predict-pro] PublishDelayed failed deviceNoLen=%d eventId=%d err=%v", len(deviceNo), it.EventId, err)
		}
	}
}

func runPredictProWriteback(ctx context.Context, req PredictProWriteReq, gen uint64) {
	deviceNo := strings.TrimSpace(req.DeviceNo)
	if deviceNo == "" {
		return
	}
	if err := historyclient.WarmupPredictMlHistoryWindow(ctx, deviceNo); err != nil {
		glog.Warningf(ctx, "[predict-pro] ml window warmup failed deviceNoLen=%d err=%v", len(deviceNo), err)
	}
	trained := false
	if st, err := predictionclient.Status(ctx, deviceNo); err == nil && st != nil {
		trained = st.Trained
	}
	status := PredictProDisplayTraining
	if trained {
		if strings.EqualFold(strings.TrimSpace(req.Mutation), "rebuild") {
			status = PredictProDisplayRetraining
		} else {
			status = PredictProDisplayUpdating
		}
	}
	if predictProWriteStillCurrent(deviceNo, gen) {
		markPredictProDisplay(ctx, deviceNo, status, "")
	}

	infer, err := predictionclient.DeliverJSON(ctx, predictionclient.DeliverNotify{
		DeviceNo:              deviceNo,
		Mutation:              req.Mutation,
		CreatedNonAppointment: req.CreatedNonAppointment,
		WxID:                  req.WxID,
		HistoryID:             req.HistoryID,
		EventID:               req.EventID,
		EventNumber:           req.EventNumber,
		StartTime:             req.StartTime,
		EndTime:               req.EndTime,
	})
	if !predictProWriteStillCurrent(deviceNo, gen) {
		return
	}
	cud := isPredictProCUD(req.Mutation)
	forceReplace := isPredictProForceReplace(req.Mutation)
	if err != nil || infer == nil {
		glog.Warningf(ctx, "[predict-pro] deliver json failed deviceNoLen=%d err=%v", len(deviceNo), err)
		failReason, failDetail := classifyPredictProDeliverFail(err)
		markPredictProDisplayFail(ctx, deviceNo, PredictProDisplayFailed, "", failReason, failDetail)
		return
	}
	if !infer.Ready {
		markPredictProDisplay(ctx, deviceNo, PredictProDisplayIncomplete, infer.Reason)
		return
	}

	closedIDs, ferr := LoadPredictForecastOffIDs(ctx, deviceNo)
	if ferr != nil {
		// 仅 deviceNo 非法等参数错误会走到这里；按全开继续，不卡写回。
		glog.Warningf(ctx, "[predict-pro] forecast-off load failed, treat as all-on deviceNoLen=%d err=%v", len(deviceNo), ferr)
		closedIDs = nil
	}
	closed := map[int64]struct{}{}
	for _, id := range closedIDs {
		closed[id] = struct{}{}
	}
	cat := loadPredictProCatalog(ctx)
	oldDisp, _ := LoadPredictProDisplay(ctx, deviceNo)
	oldByID := map[int64]PredictImminentPendingItem{}
	for _, it := range oldDisp.Events {
		// 旧一根一条先还原成叶子身份，再按叶裁定。
		norm := normalizePredictProLeafIdentity(it, pendingItemRootID(it, cat), cat)
		if norm.EventId > 0 {
			oldByID[norm.EventId] = norm
		}
	}
	pyByID := map[int64]PredictImminentPendingItem{}
	for _, ev := range infer.Events {
		if ev.EventId <= 0 || !isPredictUnixSecond(ev.NextAt) {
			continue
		}
		item := fromPythonEvent(ev, cat)
		if item.EventId <= 0 {
			continue
		}
		// 关闭根仍进入展示裁定，便于重新打开后立刻显示。
		pyByID[item.EventId] = item
	}

	now := time.Now().Unix()
	windowLastStarts := loadPredictProWindowLastStarts(ctx, deviceNo)
	seen := map[int64]struct{}{}
	displayEvents := make([]PredictImminentPendingItem, 0)
	consider := func(eventID int64) {
		if eventID <= 0 {
			return
		}
		if _, ok := seen[eventID]; ok {
			return
		}
		seen[eventID] = struct{}{}
		old, hasOld := oldByID[eventID]
		var neu *PredictImminentPendingItem
		if item, ok := pyByID[eventID]; ok {
			cp := item
			neu = &cp
		}
		// 预约只合并用户约定时刻，不套 1 小时滚动。
		if ev, ok := cat.byID[eventID]; ok && ev.IsAppointment == 1 {
			return
		}
		if ev, ok := cat.byID[cat.rootID(eventID)]; ok && ev.IsAppointment == 1 {
			return
		}
		item, keep := adjudicatePredictProItem(old, hasOld, neu, now, cud, forceReplace, windowLastStarts[eventID])
		if keep && isPredictUnixSecond(item.NextAt) {
			rootID := pendingItemRootID(item, cat)
			displayEvents = append(displayEvents, applyIntegerExpectAmount(normalizePredictProLeafIdentity(item, rootID, cat)))
		}
	}
	for id := range oldByID {
		consider(id)
	}
	for id := range pyByID {
		consider(id)
	}
	for _, eid := range cat.appointmentIDs() {
		nextAt := fetchAppointmentNextAt(ctx, deviceNo, eid)
		if !isPredictUnixSecond(nextAt) {
			if old, ok := oldByID[eid]; ok && isPredictUnixSecond(old.NextAt) {
				nextAt = old.NextAt
			}
		}
		if !isPredictUnixSecond(nextAt) {
			continue
		}
		row := PredictImminentPendingItem{EventId: eid, RootEventId: eid, LeafEventId: eid, NextAt: nextAt, Title: cat.title(eid)}
		displayEvents = append(displayEvents, row)
	}
	sort.Slice(displayEvents, func(i, j int) bool { return displayEvents[i].NextAt < displayEvents[j].NextAt })

	etas := make([]PredictActiveEtaItem, 0, len(infer.ActiveEtas))
	for _, eta := range infer.ActiveEtas {
		if eta.LeafEventId <= 0 || !isPredictUnixSecond(eta.StartAt) {
			continue
		}
		root := eta.RootEventId
		if root <= 0 {
			root = eta.LeafEventId
		}
		endAt := eta.ExpectEndAt
		if endAt > 0 && !isPredictUnixSecond(endAt) {
			endAt = 0
		}
		etas = append(etas, PredictActiveEtaItem{
			RootEventId: root,
			LeafEventId: eta.LeafEventId,
			HistoryId:   eta.HistoryId,
			Title:       eta.Title,
			StartAt:     eta.StartAt,
			ExpectEndAt: endAt,
		})
	}
	alerts := buildPredictProAlerts(displayEvents, now)
	pending := filterClosedForecastPending(pendingFromDisplay(displayEvents), closed, cat)

	if pendingKey, kerr := cachekit.PredictProImminentPendingKey(deviceNo); kerr == nil {
		if len(pending) == 0 {
			_ = predictImminentCache.Del(ctx, pendingKey)
		} else if werr := writePredictProJSON(ctx, pendingKey, pending); werr != nil {
			glog.Warningf(ctx, "[predict-pro] set pending failed deviceNoLen=%d err=%v", len(deviceNo), werr)
			markPredictProDisplayFail(ctx, deviceNo, PredictProDisplayFailed, "", PredictProFailRedisPendingWrite, werr.Error())
			return
		}
	}
	if alertKey, kerr := cachekit.PredictProAlertsKey(deviceNo); kerr == nil {
		_ = writePredictProJSON(ctx, alertKey, alerts)
	}
	if etaKey, kerr := cachekit.PredictProActiveEtaKey(deviceNo); kerr == nil {
		_ = writePredictProJSON(ctx, etaKey, etas)
	}
	disp := PredictProDisplay{
		Events:        displayEvents,
		Alerts:        alerts,
		ActiveEtas:    etas,
		DisplayStatus: PredictProDisplayReady,
		Message:       predictProDisplayMessage(PredictProDisplayReady, ""),
		SampleCount:   infer.SampleCount,
		SampleGate:    30,
	}
	clearPredictProDisplayFail(&disp)
	if dispKey, kerr := cachekit.PredictProDisplayKey(deviceNo); kerr == nil {
		if werr := writePredictProJSON(ctx, dispKey, disp); werr != nil {
			glog.Warningf(ctx, "[predict-pro] set display failed deviceNoLen=%d err=%v", len(deviceNo), werr)
			markPredictProDisplayFail(ctx, deviceNo, PredictProDisplayFailed, "", PredictProFailRedisDisplayWrite, werr.Error())
			return
		}
	}
	publishPredictProDelays(ctx, deviceNo, pending)
	refreshUnifiedLiveActivity(ctx, deviceNo)
	publishPredictProDisplay(ctx, deviceNo, disp)
	if req.WxID > 0 {
		ApplyPredictProAfterWrite(ctx, deviceNo, req.WxID)
	}
}
