package history

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"hello/internal/model/entity"
)

func TestPredictAccuracyOverviewCompositeFromRows(t *testing.T) {
	loc := shanghaiLoc()
	now := time.Date(2026, 12, 20, 15, 0, 0, 0, loc)
	days := predictAccuracyWindowDays(now)
	todayStart := days[len(days)-1].DayStart
	expect := todayStart + 8*3600
	actual := expect + 600
	basic := expect
	rows := []entity.History{{
		Id: 1, DeviceNo: "baby-1", EventId: 11, EventName: "配方奶",
		StartTime: actual, ExpectStartTime: &basic,
	}}
	catalog := map[int64]entity.Event{
		11: {Id: 11, Name: "配方奶", ParentId: 1, EventType: "number"},
		1:  {Id: 1, Name: "吃奶", EventType: "number"},
	}
	out := buildPredictAccuracyOverview(rows, catalog, days, PredictAccuracyRailBasic)
	if out.Timezone != "Asia/Shanghai" || len(out.Days) != 7 || len(out.Cards) != 1 {
		t.Fatalf("overview shape timezone=%s days=%d cards=%d", out.Timezone, len(out.Days), len(out.Cards))
	}
	last := out.Cards[0].DailyPercents[len(days)-1]
	if last == nil || *last != 100 {
		t.Fatalf("time-only full window day percent want 100, got %v", last)
	}
	for i := 0; i < len(days)-1; i++ {
		if out.Cards[0].DailyPercents[i] != nil {
			t.Fatalf("empty day must stay null, got %v at %d", *out.Cards[0].DailyPercents[i], i)
		}
	}
}

func TestProAccuracyIgnoresBasicOnlyRows(t *testing.T) {
	loc := shanghaiLoc()
	now := time.Date(2026, 12, 20, 15, 0, 0, 0, loc)
	days := predictAccuracyWindowDays(now)
	start := days[len(days)-1].DayStart + 9*3600
	basic := start
	pro := start
	amt := 100.0
	rows := []entity.History{
		{Id: 1, EventId: 11, EventName: "配方奶", StartTime: start, EventNumber: 100, ExpectStartTime: &basic, ExpectAmount: &amt},
		{Id: 2, EventId: 11, EventName: "配方奶", StartTime: start + 60, EventNumber: 150, ProExpectStartTime: &pro, ProExpectAmount: &amt, ExpectStartTime: &basic},
	}
	catalog := map[int64]entity.Event{
		11: {Id: 11, Name: "配方奶", ParentId: 1, EventType: "number"},
		1:  {Id: 1, Name: "吃奶"},
	}
	basicOut := buildPredictAccuracyOverview(rows, catalog, days, PredictAccuracyRailBasic)
	if len(basicOut.Cards) != 1 {
		t.Fatalf("basic rail should score stored basic expects, cards=%d", len(basicOut.Cards))
	}
	proOut := buildPredictAccuracyOverview(rows, catalog, days, PredictAccuracyRailPro)
	if len(proOut.Cards) != 1 {
		t.Fatalf("pro rail should keep the pro-stamped row, cards=%d", len(proOut.Cards))
	}
	p := proOut.Cards[0].DailyPercents[len(days)-1]
	if p == nil || *p != 70 {
		t.Fatalf("pro qty row 0.7/0.3 want day 70, got %v", p)
	}

	restore := stubPredictAccuracyLoaders(t, rows, catalog, now)
	defer restore()
	samples, err := GetPredictAccuracyDaySamples(context.Background(), "baby-1", 1, days[len(days)-1].Date, "pro")
	if err != nil {
		t.Fatal(err)
	}
	if len(samples) != 1 || samples[0].HistoryId != 2 {
		t.Fatalf("pro day must ignore basic-only rows, got %+v", samples)
	}
	if samples[0].ExpectStartTime != pro || samples[0].Score != 70 {
		t.Fatalf("pro sample stamp/score mismatch: %+v", samples[0])
	}

	omitted, err := GetPredictAccuracyOverview(context.Background(), "baby-1", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(omitted.Cards) != 1 {
		t.Fatalf("omitted rail must stay basic, cards=%d", len(omitted.Cards))
	}
	proOverview, err := GetPredictAccuracyOverview(context.Background(), "baby-1", "pro")
	if err != nil {
		t.Fatal(err)
	}
	if len(proOverview.Cards) != 1 || proOverview.Timezone == "" || len(proOverview.Days) != 7 {
		t.Fatalf("pro overview fields missing: %+v", proOverview)
	}
}

func stubPredictAccuracyLoaders(t *testing.T, rows []entity.History, catalog map[int64]entity.Event, now time.Time) func() {
	t.Helper()
	prevNow := predictAccuracyNow
	prevRows := predictAccuracyRowsLoader
	prevCat := predictAccuracyCatalogLoader
	predictAccuracyNow = func() time.Time { return now }
	predictAccuracyRowsLoader = func(ctx context.Context, deviceNo string, startUnix, endUnix int64, rail PredictAccuracyRail) ([]entity.History, error) {
		out := make([]entity.History, 0, len(rows))
		for _, h := range rows {
			if h.StartTime < startUnix || h.StartTime > endUnix {
				continue
			}
			if rail == PredictAccuracyRailPro {
				if h.ProExpectStartTime == nil || *h.ProExpectStartTime <= 0 {
					continue
				}
			} else if h.ExpectStartTime == nil || *h.ExpectStartTime <= 0 {
				continue
			}
			out = append(out, h)
		}
		return out, nil
	}
	predictAccuracyCatalogLoader = func(ctx context.Context) map[int64]entity.Event { return catalog }
	return func() {
		predictAccuracyNow = prevNow
		predictAccuracyRowsLoader = prevRows
		predictAccuracyCatalogLoader = prevCat
	}
}

func TestAccuracyGetSourceIsReadOnly(t *testing.T) {
	files := []string{
		"predict_accuracy.go",
		"../../controller/history/device_history.go",
		"../../controller/history/history_admin.go",
	}
	forbidden := []string{"InferPrefix", "ScheduleProExpectReplay", "ReplayProExpectsForDevice", "/v1/internal/train", "writeback"}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		src := string(raw)
		if f != "predict_accuracy.go" && !strings.Contains(src, "GetPredictAccuracyOverview") {
			t.Fatalf("%s must call stored-stamp accuracy overview", f)
		}
		for _, bad := range forbidden {
			if strings.Contains(src, bad) {
				t.Fatalf("%s accuracy GET path must not contain %s", f, bad)
			}
		}
	}
}
