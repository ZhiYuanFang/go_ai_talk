package history

import (
	"fmt"
	"testing"

	predictionclient "hello/internal/clients/prediction"
	"hello/internal/model/entity"
)

func TestPlanProExpectReplayBucketRules(t *testing.T) {
	catalog := []entity.Event{
		{Id: 1, Name: "喂养", MergePredict: 1},
		{Id: 11, Name: "配方奶", ParentId: 1, EventType: "number"},
		{Id: 12, Name: "母乳", ParentId: 1, EventType: "time"},
		{Id: 20, Name: "洗澡", EventType: "one"},
		{Id: 30, Name: "疫苗", IsAppointment: 1},
	}
	rows := []entity.History{
		{Id: 1, EventId: 11, StartTime: 1700000000, EventNumber: 90},
		{Id: 2, EventId: 12, StartTime: 1700003600, EndTime: 1700004200},
		{Id: 3, EventId: 20, StartTime: 1700001000},
		{Id: 4, EventId: 30, StartTime: 1700002000},
	}
	var cutoffs []string
	stamps, err := planProExpectReplay(rows, catalog, func(beforeStartTime, beforeHistoryID int64) (*predictionclient.InferResult, error) {
		cutoffs = append(cutoffs, fmt.Sprintf("%d:%d", beforeStartTime, beforeHistoryID))
		return &predictionclient.InferResult{
			Ready: true,
			Events: []predictionclient.EventPredict{
				{EventId: 1, RootEventId: 1, LeafEventId: 12, NextAt: 1700003500, ExpectDurationSec: 600},
				{EventId: 20, NextAt: 1700080000},
			},
		}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	got := map[int64]proExpectStamp{}
	for _, s := range stamps {
		got[s.HistoryID] = s
	}
	if _, ok := got[4]; ok {
		t.Fatal("appointment row must not get interval pro stamp")
	}
	if s := got[1]; s.Start != nil {
		t.Fatalf("merge bucket first must omit, got %+v", s)
	}
	if s := got[3]; s.Start != nil {
		t.Fatalf("non-merge bucket first must omit, got %+v", s)
	}
	s2 := got[2]
	if s2.Start == nil || *s2.Start != 1700003500 {
		t.Fatalf("second merge row must take prefix nextAt, got %+v", s2)
	}
	if s2.End == nil || *s2.End != 1700004100 {
		t.Fatalf("duration expect must stamp end, got %+v", s2)
	}
	if len(cutoffs) != 1 || cutoffs[0] != "1700003600:2" {
		t.Fatalf("second row infer cutoff must be itself, got %v", cutoffs)
	}
	prefix := mixedNonAppointmentPrefix(rows, rows[1], eventByID(catalog))
	if len(prefix) != 2 {
		t.Fatalf("prefix must be mixed non-appointment before target, got %#v", prefix)
	}
	for _, row := range prefix {
		if row.Id == 2 || row.Id == 4 {
			t.Fatalf("prefix leaked target or appointment: %#v", prefix)
		}
	}
}

func TestPlanProExpectReplayKeepsPastNextAt(t *testing.T) {
	catalog := []entity.Event{{Id: 20, Name: "洗澡", EventType: "one"}}
	rows := []entity.History{
		{Id: 1, EventId: 20, StartTime: 1700000000},
		{Id: 2, EventId: 20, StartTime: 1700003600},
	}
	stamps, err := planProExpectReplay(rows, catalog, func(beforeStartTime, beforeHistoryID int64) (*predictionclient.InferResult, error) {
		return &predictionclient.InferResult{
			Events: []predictionclient.EventPredict{{EventId: 20, NextAt: 1700003500}},
		}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	var second proExpectStamp
	for _, s := range stamps {
		if s.HistoryID == 2 {
			second = s
		}
	}
	if second.Start == nil || *second.Start != 1700003500 {
		t.Fatalf("past nextAt must stamp historical row, got %+v", second)
	}
}
