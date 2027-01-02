// 预测准确率：对齐 Flutter trend_predict_accuracy。
// 只读已存戳；两轨都合成分；归日 Asia/Shanghai；禁止重放伪造 expect。
package history

import (
	"context"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"hello/internal/dao"
	"hello/internal/model/entity"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/glog"
)

const (
	// predictAccuracyHitWindowSec 与 Flutter kPredictAccuracyHitWindowSec 一致：|实际−预计|≤30 分钟。
	predictAccuracyHitWindowSec = 1800
	// predictAccuracyPastDaysBeforeToday 近窗含今天共 7 日（6+1）。
	predictAccuracyPastDaysBeforeToday = 6
	// predictAccuracyRowLimit 单次拉窗上限，防异常大表拖垮 Admin。
	predictAccuracyRowLimit = 2000
)

// PredictAccuracyRail 准确率轨道：basic 读基础 expect；pro 只读 Pro 列。
type PredictAccuracyRail string

const (
	PredictAccuracyRailBasic PredictAccuracyRail = "basic"
	PredictAccuracyRailPro   PredictAccuracyRail = "pro"
)

// PredictAccuracyDayKey 某上海自然日（00:00）及展示用 yyyy-MM-dd。
type PredictAccuracyDayKey struct {
	Date     string `json:"date"`     // yyyy-MM-dd
	DayStart int64  `json:"dayStart"` // 该日 00:00 unix 秒（上海）
}

// PredictAccuracyCard 单事件根（或回退 eventId）近 7 日准确率。
type PredictAccuracyCard struct {
	RootEventId   int64  `json:"rootEventId"`
	Title         string `json:"title"`
	DailyPercents []*int `json:"dailyPercents"` // 与 Days 等长；无样本为 null
}

// PredictAccuracyOverview 总览响应体。
type PredictAccuracyOverview struct {
	Timezone string                  `json:"timezone"`
	Days     []PredictAccuracyDayKey `json:"days"`
	Cards    []PredictAccuracyCard   `json:"cards"`
}

// PredictAccuracySample 日明细单条。
type PredictAccuracySample struct {
	HistoryId         int64    `json:"historyId"`
	EventId           int64    `json:"eventId"`
	EventName         string   `json:"eventName"`
	ExpectStartTime   int64    `json:"expectStartTime"`
	ActualStartTime   int64    `json:"actualStartTime"`
	Score             float64  `json:"score"`
	Hit               bool     `json:"hit"`
	ExpectAmount      *float64 `json:"expectAmount,omitempty"`
	ActualAmount      *float64 `json:"actualAmount,omitempty"`
	EventUnit         string   `json:"eventUnit,omitempty"`
	ExpectDurationSec *int64   `json:"expectDurationSec,omitempty"`
	ActualDurationSec *int64   `json:"actualDurationSec,omitempty"`
	ExpectEndTime     *int64   `json:"expectEndTime,omitempty"`
	ActualEndTime     *int64   `json:"actualEndTime,omitempty"`
}

var (
	predictAccuracyNow           = time.Now
	predictAccuracyRowsLoader    = loadPredictAccuracyWindowRows
	predictAccuracyCatalogLoader = loadEventCatalogMap
)

// ParsePredictAccuracyRail 解析 rail；空串用缺省轨。非法值返回参数错误。
func ParsePredictAccuracyRail(raw string, fallback PredictAccuracyRail) (PredictAccuracyRail, error) {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		if fallback == "" {
			return PredictAccuracyRailBasic, nil
		}
		return fallback, nil
	}
	switch PredictAccuracyRail(s) {
	case PredictAccuracyRailBasic, PredictAccuracyRailPro:
		return PredictAccuracyRail(s), nil
	default:
		return "", gerror.NewCode(gcode.CodeInvalidParameter, "rail 须为 basic 或 pro")
	}
}

// shanghaiLoc 加载 Asia/Shanghai；失败则固定 +8。
func shanghaiLoc() *time.Location {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		return time.FixedZone("CST", 8*3600)
	}
	return loc
}

// predictAccuracyWindowDays 近 7 个上海自然日（旧→新，含今天）。
func predictAccuracyWindowDays(now time.Time) []PredictAccuracyDayKey {
	loc := shanghaiLoc()
	n := now.In(loc)
	today := time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, loc)
	out := make([]PredictAccuracyDayKey, 0, predictAccuracyPastDaysBeforeToday+1)
	for i := predictAccuracyPastDaysBeforeToday; i >= 0; i-- {
		d := today.AddDate(0, 0, -i)
		out = append(out, PredictAccuracyDayKey{
			Date:     d.Format("2006-01-02"),
			DayStart: d.Unix(),
		})
	}
	return out
}

// dayIndexInWindow 实际开始落入窗口哪一天；不在窗内返回 -1。
func dayIndexInWindow(actualSec int64, days []PredictAccuracyDayKey) int {
	if actualSec <= 0 || len(days) == 0 {
		return -1
	}
	loc := shanghaiLoc()
	t := time.Unix(actualSec, 0).In(loc)
	key := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc).Unix()
	for i, d := range days {
		if d.DayStart == key {
			return i
		}
	}
	return -1
}

// resolveEventRootID 沿 parentId 上溯到根；目录缺失或环则返回自身。
func resolveEventRootID(eventID int64, byID map[int64]entity.Event) int64 {
	if eventID <= 0 {
		return eventID
	}
	seen := map[int64]struct{}{}
	cur := eventID
	for {
		if _, ok := seen[cur]; ok {
			return eventID
		}
		seen[cur] = struct{}{}
		ev, ok := byID[cur]
		if !ok {
			return cur
		}
		if ev.ParentId <= 0 {
			return cur
		}
		cur = ev.ParentId
	}
}

// loadEventCatalogMap 经既有 ListEventOptions（device HTTP 契约）拉字典；失败返回空 map（按 eventId 回退）。
func loadEventCatalogMap(ctx context.Context) map[int64]entity.Event {
	list, err := ListEventOptions(ctx)
	if err != nil {
		glog.Warningf(ctx, "[predict-accuracy] event_catalog_err err=%v", err)
		return map[int64]entity.Event{}
	}
	out := make(map[int64]entity.Event, len(list))
	for _, ev := range list {
		out[ev.Id] = ev
	}
	return out
}

func stampStartForRail(h entity.History, rail PredictAccuracyRail) *int64 {
	if rail == PredictAccuracyRailPro {
		return h.ProExpectStartTime
	}
	return h.ExpectStartTime
}

func stampEndForRail(h entity.History, rail PredictAccuracyRail) *int64 {
	if rail == PredictAccuracyRailPro {
		return h.ProExpectEndTime
	}
	return h.ExpectEndTime
}

func stampAmountForRail(h entity.History, rail PredictAccuracyRail) *float64 {
	if rail == PredictAccuracyRailPro {
		return h.ProExpectAmount
	}
	return h.ExpectAmount
}

func leafIsOneShot(eventID int64, catalog map[int64]entity.Event) bool {
	ev, ok := catalog[eventID]
	return ok && strings.EqualFold(strings.TrimSpace(ev.EventType), "one")
}

func roundExpectAmountHalfUp(v float64) int {
	return int(math.Floor(v + 0.5))
}

func int64Ptr(v int64) *int64 { return &v }

func float64Ptr(v float64) *float64 { return &v }

// sampleFromHistoryRow 用已存戳构造合格样本；无正开始预计或无效实际开始则不合格。
func sampleFromHistoryRow(h entity.History, catalog map[int64]entity.Event, rail PredictAccuracyRail) (PredictAccuracySample, bool) {
	start := stampStartForRail(h, rail)
	if start == nil || *start <= 0 || h.StartTime <= 0 {
		return PredictAccuracySample{}, false
	}
	expectSec := *start
	actualSec := h.StartTime
	oneShot := leafIsOneShot(h.EventId, catalog)
	expectAmt := stampAmountForRail(h, rail)
	expectEnd := stampEndForRail(h, rail)

	var qtyExpect *float64
	var qtyActual float64
	var outAmt *float64
	var actualAmt *float64
	var expectDur, actualDur *int64
	var outExpectEnd, outActualEnd *int64

	if !oneShot {
		if expectAmt != nil && *expectAmt > 0 && h.EventNumber > 0 {
			rounded := float64(roundExpectAmountHalfUp(*expectAmt))
			if rounded > 0 {
				qtyExpect = &rounded
				qtyActual = float64(h.EventNumber)
				outAmt = float64Ptr(rounded)
				actualAmt = float64Ptr(qtyActual)
			}
		}
		if qtyExpect == nil && expectEnd != nil && *expectEnd > expectSec && h.EndTime > actualSec {
			ed := *expectEnd - expectSec
			ad := h.EndTime - actualSec
			if ed > 0 && ad > 0 {
				qtyExpect = float64Ptr(float64(ed))
				qtyActual = float64(ad)
				expectDur = int64Ptr(ed)
				actualDur = int64Ptr(ad)
				outExpectEnd = int64Ptr(*expectEnd)
				outActualEnd = int64Ptr(h.EndTime)
			}
		}
	}

	score := historyCompositeScore(expectSec, actualSec, qtyExpect, qtyActual, nil, 0, qtyExpect == nil)
	diff := actualSec - expectSec
	if diff < 0 {
		diff = -diff
	}
	name := strings.TrimSpace(h.EventName)
	return PredictAccuracySample{
		HistoryId:         h.Id,
		EventId:           h.EventId,
		EventName:         name,
		ExpectStartTime:   expectSec,
		ActualStartTime:   actualSec,
		Score:             score,
		Hit:               diff <= predictAccuracyHitWindowSec,
		ExpectAmount:      outAmt,
		ActualAmount:      actualAmt,
		EventUnit:         strings.TrimSpace(h.EventUnit),
		ExpectDurationSec: expectDur,
		ActualDurationSec: actualDur,
		ExpectEndTime:     outExpectEnd,
		ActualEndTime:     outActualEnd,
	}, true
}

// loadPredictAccuracyWindowRows 一次拉近窗内带正开始预计的 history 行。
func loadPredictAccuracyWindowRows(ctx context.Context, deviceNo string, startUnix, endUnix int64, rail PredictAccuracyRail) ([]entity.History, error) {
	c := dao.History.Columns()
	q := dao.History.Ctx(ctx).
		Fields(historyListSelectFields()...).
		Where(c.DeviceNo, deviceNo).
		WhereGTE(c.StartTime, startUnix).
		WhereLTE(c.StartTime, endUnix)
	if rail == PredictAccuracyRailPro {
		q = q.WhereGT(c.ProExpectStartTime, 0)
	} else {
		q = q.WhereGT(c.ExpectStartTime, 0)
	}
	rows, err := q.OrderAsc(c.StartTime).Limit(predictAccuracyRowLimit).All()
	if err != nil {
		return nil, err
	}
	items := make([]entity.History, 0, len(rows))
	for _, row := range rows {
		items = append(items, historyRowToEntity(row))
	}
	return items, nil
}

type accuracyAgg struct {
	title  string
	scores [][]float64
}

func accuracyRootTitle(rootID int64, h entity.History, catalog map[int64]entity.Event) string {
	title := strings.TrimSpace(h.EventName)
	if ev, ok := catalog[rootID]; ok && strings.TrimSpace(ev.Name) != "" {
		title = strings.TrimSpace(ev.Name)
	}
	if title == "" {
		title = "事件#" + strconv.FormatInt(rootID, 10)
	}
	return title
}

// buildPredictAccuracyOverview 用已加载行聚合近窗日 %（测试可直接调用）。
func buildPredictAccuracyOverview(rows []entity.History, catalog map[int64]entity.Event, days []PredictAccuracyDayKey, rail PredictAccuracyRail) *PredictAccuracyOverview {
	aggs := map[int64]*accuracyAgg{}
	for _, h := range rows {
		sample, ok := sampleFromHistoryRow(h, catalog, rail)
		if !ok {
			continue
		}
		di := dayIndexInWindow(sample.ActualStartTime, days)
		if di < 0 {
			continue
		}
		rootID := resolveEventRootID(h.EventId, catalog)
		agg, exists := aggs[rootID]
		if !exists {
			agg = &accuracyAgg{
				title:  accuracyRootTitle(rootID, h, catalog),
				scores: make([][]float64, len(days)),
			}
			aggs[rootID] = agg
		}
		agg.scores[di] = append(agg.scores[di], sample.Score)
		if name := strings.TrimSpace(h.EventName); name != "" && rootID == h.EventId {
			agg.title = name
		}
	}

	rootIDs := make([]int64, 0, len(aggs))
	for id := range aggs {
		rootIDs = append(rootIDs, id)
	}
	sort.Slice(rootIDs, func(i, j int) bool { return rootIDs[i] < rootIDs[j] })

	cards := make([]PredictAccuracyCard, 0, len(rootIDs))
	for _, id := range rootIDs {
		agg := aggs[id]
		percents := make([]*int, len(days))
		for i := range days {
			percents[i] = predictAccuracyDayPercent(agg.scores[i])
		}
		cards = append(cards, PredictAccuracyCard{
			RootEventId:   id,
			Title:         agg.title,
			DailyPercents: percents,
		})
	}
	return &PredictAccuracyOverview{
		Timezone: "Asia/Shanghai",
		Days:     days,
		Cards:    cards,
	}
}

// GetPredictAccuracyOverview 近 7 日按根聚合准确率总览。rail 空串按基础轨。
func GetPredictAccuracyOverview(ctx context.Context, deviceNo string, railRaw string) (*PredictAccuracyOverview, error) {
	deviceNo = strings.TrimSpace(deviceNo)
	if deviceNo == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	rail, err := ParsePredictAccuracyRail(railRaw, PredictAccuracyRailBasic)
	if err != nil {
		return nil, err
	}
	days := predictAccuracyWindowDays(predictAccuracyNow())
	if len(days) == 0 {
		return &PredictAccuracyOverview{Timezone: "Asia/Shanghai", Days: days, Cards: []PredictAccuracyCard{}}, nil
	}
	windowStart := days[0].DayStart
	loc := shanghaiLoc()
	todayEnd := time.Unix(days[len(days)-1].DayStart, 0).In(loc).AddDate(0, 0, 1).Unix() - 1

	rows, err := predictAccuracyRowsLoader(ctx, deviceNo, windowStart, todayEnd, rail)
	if err != nil {
		return nil, err
	}
	catalog := predictAccuracyCatalogLoader(ctx)
	return buildPredictAccuracyOverview(rows, catalog, days, rail), nil
}

// GetPredictAccuracyDaySamples 某根某上海自然日的合格样本明细。rail 空串按基础轨。
func GetPredictAccuracyDaySamples(ctx context.Context, deviceNo string, rootEventID int64, dayYYYYMMDD string, railRaw string) ([]PredictAccuracySample, error) {
	deviceNo = strings.TrimSpace(deviceNo)
	dayYYYYMMDD = strings.TrimSpace(dayYYYYMMDD)
	if deviceNo == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	if rootEventID <= 0 {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "rootEventId 无效")
	}
	rail, err := ParsePredictAccuracyRail(railRaw, PredictAccuracyRailBasic)
	if err != nil {
		return nil, err
	}
	loc := shanghaiLoc()
	dayStart, err := time.ParseInLocation("2006-01-02", dayYYYYMMDD, loc)
	if err != nil {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "day 须为 yyyy-MM-dd")
	}
	dayEnd := dayStart.AddDate(0, 0, 1).Unix() - 1
	startUnix := dayStart.Unix()

	rows, err := predictAccuracyRowsLoader(ctx, deviceNo, startUnix, dayEnd, rail)
	if err != nil {
		return nil, err
	}
	catalog := predictAccuracyCatalogLoader(ctx)
	out := make([]PredictAccuracySample, 0)
	for _, h := range rows {
		if resolveEventRootID(h.EventId, catalog) != rootEventID {
			continue
		}
		sample, ok := sampleFromHistoryRow(h, catalog, rail)
		if !ok {
			continue
		}
		out = append(out, sample)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].ActualStartTime < out[j].ActualStartTime
	})
	return out, nil
}
