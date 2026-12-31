package voice

import (
	"os"
	"strings"
	"testing"
)

func TestRebuildMutationForceReplaceAndRetraining(t *testing.T) {
	if !isPredictProForceReplace("rebuild") {
		t.Fatal("rebuild must force replace")
	}
	if isPredictProCUD("rebuild") {
		t.Fatal("rebuild must not be treated as CUD")
	}
	src, err := os.ReadFile("predict_pro_writeback.go")
	if err != nil {
		t.Fatal(err)
	}
	body := string(src)
	if !strings.Contains(body, `WarmupPredictMlHistoryWindow`) {
		t.Fatal("writeback must warmup ML window")
	}
	if !strings.Contains(body, "Mutation:") || !strings.Contains(body, "req.Mutation") {
		t.Fatal("writeback must pass mutation to deliver")
	}
	if !strings.Contains(body, `req.Mutation), "rebuild"`) {
		t.Fatal("trained rebuild must mark retraining")
	}
}

func TestOverviewLoadStaysReadOnly(t *testing.T) {
	src, err := os.ReadFile("predict_device_overview.go")
	if err != nil {
		t.Fatal(err)
	}
	body := string(src)
	for _, bad := range []string{
		"StartPredictProWriteback",
		"NotifyPredictProWriteback",
		"NotifyPredictProDeliver",
		"predictionclient.Train",
		"predictionclient.Infer",
		"predictionclient.DeliverJSON",
		"predictionclient.NotifyDeliver",
	} {
		if strings.Contains(body, bad) {
			t.Fatalf("overview must stay read-only, found %s", bad)
		}
	}
	if !strings.Contains(body, "predictionclient.Status") {
		t.Fatal("overview must query prediction status")
	}
}

func TestRetrainingDisplayKeepsPreviousEvents(t *testing.T) {
	cur := PredictProDisplay{
		Events:        []PredictImminentPendingItem{{EventId: 7, NextAt: 1_700_000_000, Title: "奶"}},
		DisplayStatus: PredictProDisplayReady,
		Message:       "预测已更新",
	}
	cur.DisplayStatus = PredictProDisplayRetraining
	cur.Message = predictProDisplayMessage(PredictProDisplayRetraining, "")
	if len(cur.Events) != 1 || cur.Events[0].EventId != 7 {
		t.Fatalf("retraining dropped previous events: %+v", cur.Events)
	}
	cur.DisplayStatus = PredictProDisplayFailed
	cur.Message = predictProDisplayMessage(PredictProDisplayFailed, "")
	if len(cur.Events) != 1 || cur.Events[0].NextAt != 1_700_000_000 {
		t.Fatalf("failed dropped previous events: %+v", cur.Events)
	}
}
