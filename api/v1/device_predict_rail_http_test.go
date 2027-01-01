package v1

import (
	"encoding/json"
	"testing"
)

func TestDevicePredictProSnapshotJSONOmitsHubFailFields(t *testing.T) {
	res := DevicePredictProSnapshotGetRes{
		Events:        []PredictImminentPendingEventItem{},
		Alerts:        []PredictProAlertItem{},
		ActiveEtas:    []PredictActiveEtaItem{},
		DisplayStatus: "failed",
		Message:       "这次预测更新失败，暂时仍显示上一份结果",
	}
	raw, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]interface{}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got["displayStatus"] != "failed" {
		t.Fatalf("status=%v", got["displayStatus"])
	}
	if got["message"] != "这次预测更新失败，暂时仍显示上一份结果" {
		t.Fatalf("message=%v", got["message"])
	}
	for _, key := range []string{"events", "alerts", "activeEtas"} {
		if _, ok := got[key]; !ok {
			t.Fatalf("app snapshot must include %s", key)
		}
	}
	for _, key := range []string{"displayFailReason", "displayFailMessage", "displayFailDetail"} {
		if _, ok := got[key]; ok {
			t.Fatalf("app snapshot must omit %s", key)
		}
	}
}

func TestPredictProAlertItemJSONIncludesJudgedAt(t *testing.T) {
	res := DevicePredictProSnapshotGetRes{
		Events: []PredictImminentPendingEventItem{},
		Alerts: []PredictProAlertItem{{
			Level:    2,
			EventId:  11,
			Code:     "progress_high",
			Message:  "依据 12:22，喂奶到该时刻的进度偏高，请关注喂奶",
			JudgedAt: 1798777320,
		}},
		ActiveEtas:    []PredictActiveEtaItem{},
		DisplayStatus: "ready",
		Message:       "预测已更新",
	}
	raw, err := json.Marshal(res)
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
		t.Fatalf("judgedAt=%v", row["judgedAt"])
	}
}

func TestVoiceAdminOverviewAlertJSONIncludesJudgedAt(t *testing.T) {
	res := VoiceAdminPredictDeviceOverviewGetRes{
		Accounts:    []VoiceAdminPredictDeviceOverviewAccount{},
		BasicEvents: []PredictImminentPendingEventItem{},
		ProEvents:   []PredictImminentPendingEventItem{},
		ProAlerts: []VoiceAdminPredictDeviceOverviewAlert{{
			Level:    1,
			EventId:  7,
			Code:     "progress_low",
			Message:  "依据 昨天 21:05，睡眠到该时刻的进度偏低，请关注睡眠",
			JudgedAt: 1798722300,
		}},
		ProActiveEtas: []PredictActiveEtaItem{},
		DisplayStatus: "ready",
	}
	raw, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]interface{}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	alerts, _ := got["proAlerts"].([]interface{})
	if len(alerts) != 1 {
		t.Fatalf("proAlerts=%v", got["proAlerts"])
	}
	row, _ := alerts[0].(map[string]interface{})
	if int64(row["judgedAt"].(float64)) != 1798722300 {
		t.Fatalf("judgedAt=%v", row["judgedAt"])
	}
}
