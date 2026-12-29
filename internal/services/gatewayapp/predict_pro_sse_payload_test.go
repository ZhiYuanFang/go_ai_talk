package gatewayapp

import (
	"encoding/json"
	"testing"
)

func TestPredictProSSEPayloadSplitsAppAndHub(t *testing.T) {
	payload := `{
		"deviceNo":"baby-a",
		"displayStatus":"failed",
		"message":"这次预测更新失败，暂时仍显示上一份结果",
		"displayFailReason":"prediction_http",
		"displayFailMessage":"预测服务返回错误",
		"displayFailDetail":"送达失败: boom"
	}`
	hub := predictProSSEPayloadForConn(0, payload)
	var hubObj map[string]interface{}
	if err := json.Unmarshal([]byte(hub), &hubObj); err != nil {
		t.Fatal(err)
	}
	if hubObj["displayFailDetail"] != "送达失败: boom" || hubObj["displayFailMessage"] != "预测服务返回错误" {
		t.Fatalf("hub payload=%v", hubObj)
	}

	app := predictProSSEPayloadForConn(9, payload)
	var appObj map[string]interface{}
	if err := json.Unmarshal([]byte(app), &appObj); err != nil {
		t.Fatal(err)
	}
	if appObj["displayStatus"] != "failed" || appObj["message"] != "这次预测更新失败，暂时仍显示上一份结果" {
		t.Fatalf("app payload lost display fields: %v", appObj)
	}
	for _, key := range []string{"displayFailReason", "displayFailMessage", "displayFailDetail"} {
		if _, ok := appObj[key]; ok {
			t.Fatalf("app payload must omit %s", key)
		}
	}
}
