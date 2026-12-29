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
	for _, key := range []string{"displayFailReason", "displayFailMessage", "displayFailDetail"} {
		if _, ok := got[key]; ok {
			t.Fatalf("app snapshot must omit %s", key)
		}
	}
}
