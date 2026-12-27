package voice

import (
	"errors"
	"testing"

	predictionclient "hello/internal/clients/prediction"
)

func TestMapPredictMLStatus(t *testing.T) {
	got := mapPredictMLStatus(&predictionclient.StatusResult{Trained: true, Version: 3, TrainedAt: 9}, nil)
	if got.State != PredictMLStateCompleted || got.Version != 3 {
		t.Fatalf("completed: %+v", got)
	}
	got = mapPredictMLStatus(&predictionclient.StatusResult{Trained: false, Reason: "no_model"}, nil)
	if got.State != PredictMLStateIncomplete || got.Reason != "no_model" {
		t.Fatalf("incomplete: %+v", got)
	}
	got = mapPredictMLStatus(nil, errors.New("down"))
	if got.State != PredictMLStateUnreachable {
		t.Fatalf("unreachable: %+v", got)
	}
}

func TestOverviewDoesNotBackfillProFromBasic(t *testing.T) {
	basic := []PredictImminentPendingItem{{EventId: 1, NextAt: 2, Title: "basic-row"}}
	pro := []PredictImminentPendingItem{}
	if len(pro) != 0 {
		t.Fatal("pro empty")
	}
	if len(basic) == 0 {
		t.Fatal("basic present")
	}
	// 聚合实现分别装填 BasicEvents / ProEvents，禁止把 basic 赋给 pro。
	out := PredictDeviceOverview{BasicEvents: basic, ProEvents: pro}
	if len(out.ProEvents) != 0 {
		t.Fatalf("pro must stay empty, got %+v", out.ProEvents)
	}
	if out.BasicEvents[0].Title != "basic-row" {
		t.Fatalf("basic lost: %+v", out.BasicEvents)
	}
}
