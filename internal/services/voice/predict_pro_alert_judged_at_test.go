package voice

import (
	"encoding/json"
	"testing"

	predictionclient "hello/internal/clients/prediction"
)

func TestAlertsFromPythonKeepsJudgedAt(t *testing.T) {
	got := alertsFromPython([]predictionclient.Alert{{
		Level:    2,
		EventId:  11,
		Code:     "progress_high",
		Message:  "依据 01-01 12:22，喂奶到该时刻的进度偏高，请关注喂奶",
		JudgedAt: 1798777320,
	}})
	if len(got) != 1 {
		t.Fatalf("len=%d", len(got))
	}
	if got[0].JudgedAt != 1798777320 {
		t.Fatalf("judgedAt=%d", got[0].JudgedAt)
	}
	if got[0].Level != 2 || got[0].EventId != 11 || got[0].Code != "progress_high" || got[0].Message == "" {
		t.Fatalf("alert=%+v", got[0])
	}
}

func TestAlertsFromPythonMissingJudgedAtKeepsOtherFields(t *testing.T) {
	raw := []byte(`[{"level":1,"eventId":7,"code":"progress_low","message":"依据 12-31 21:05，睡眠到该时刻的进度偏低，请关注睡眠"}]`)
	var items []predictionclient.Alert
	if err := json.Unmarshal(raw, &items); err != nil {
		t.Fatal(err)
	}
	got := alertsFromPython(items)
	if len(got) != 1 {
		t.Fatalf("len=%d", len(got))
	}
	if got[0].JudgedAt != 0 {
		t.Fatalf("missing judgedAt should stay 0, got %d", got[0].JudgedAt)
	}
	if got[0].Level != 1 || got[0].EventId != 7 || got[0].Code != "progress_low" || got[0].Message == "" {
		t.Fatalf("alert=%+v", got[0])
	}
}

func TestPredictProNotifyPayloadIncludesJudgedAt(t *testing.T) {
	d := PredictProDisplay{
		Events: []PredictImminentPendingItem{},
		Alerts: []PredictProAlert{{
			Level:    2,
			EventId:  11,
			Code:     "progress_high",
			Message:  "依据 12:22，喂奶到该时刻的进度偏高，请关注喂奶",
			JudgedAt: 1798777320,
		}},
		ActiveEtas:    []PredictActiveEtaItem{},
		DisplayStatus: PredictProDisplayReady,
		Message:       predictProDisplayMessage(PredictProDisplayReady, ""),
	}
	raw, err := json.Marshal(predictProNotifyPayload("baby-a", d))
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]interface{}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	alerts, _ := got["alerts"].([]interface{})
	if len(alerts) != 1 {
		t.Fatalf("alerts=%v", got["alerts"])
	}
	row, _ := alerts[0].(map[string]interface{})
	if int64(row["judgedAt"].(float64)) != 1798777320 {
		t.Fatalf("sse judgedAt=%v", row["judgedAt"])
	}
}
