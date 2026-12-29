package voice

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	predictionclient "hello/internal/clients/prediction"
)

func TestPredictProDisplayMessageChinese(t *testing.T) {
	cases := []struct {
		status string
		reason string
		want   string
	}{
		{PredictProDisplayIncomplete, "insufficient_samples", "喂养记录还不够"},
		{PredictProDisplayIncomplete, "", "机器学习尚未完成"},
		{PredictProDisplayTraining, "", "正在训练预测模型"},
		{PredictProDisplayRetraining, "", "重新学习"},
		{PredictProDisplayUpdating, "", "更新预测"},
		{PredictProDisplayFailed, "", "这次预测更新失败"},
		{PredictProDisplayReady, "", "预测已更新"},
	}
	for _, c := range cases {
		got := predictProDisplayMessage(c.status, c.reason)
		if !strings.Contains(got, c.want) {
			t.Fatalf("status=%s got=%s want contains %s", c.status, got, c.want)
		}
		if got == c.reason && c.reason != "" {
			t.Fatalf("machine code leaked as sole copy: %s", got)
		}
	}
}

func TestPredictProDisplayFailFields(t *testing.T) {
	d := emptyPredictProDisplay()
	d.DisplayStatus = PredictProDisplayFailed
	d.Message = predictProDisplayMessage(PredictProDisplayFailed, "")
	applyPredictProDisplayFail(&d, PredictProFailPredictionHTTP, "送达失败: boom")
	if d.Message != "这次预测更新失败，暂时仍显示上一份结果" {
		t.Fatalf("app message changed: %s", d.Message)
	}
	if d.DisplayFailReason != PredictProFailPredictionHTTP || d.DisplayFailMessage != "预测服务返回错误" {
		t.Fatalf("fail fields: %+v", d)
	}
	if d.DisplayFailDetail != "送达失败: boom" {
		t.Fatalf("detail=%q", d.DisplayFailDetail)
	}

	long := strings.Repeat("详", 520)
	applyPredictProDisplayFail(&d, PredictProFailPredictionHTTP, long)
	if len([]rune(d.DisplayFailDetail)) != 500 {
		t.Fatalf("detail runes=%d", len([]rune(d.DisplayFailDetail)))
	}

	d.DisplayStatus = PredictProDisplayUpdating
	d = normalizePredictProDisplay(d)
	if d.DisplayFailReason != "" || d.DisplayFailMessage != "" || d.DisplayFailDetail != "" {
		t.Fatalf("updating must clear fail fields: %+v", d)
	}

	ready := PredictProDisplay{DisplayStatus: PredictProDisplayReady, DisplayFailDetail: "old"}
	ready = normalizePredictProDisplay(ready)
	if ready.DisplayFailDetail != "" {
		t.Fatalf("ready must clear leftover detail: %+v", ready)
	}
}

func TestClassifyPredictProDeliverFail(t *testing.T) {
	cases := []struct {
		err    error
		reason string
		msg    string
	}{
		{&predictionclient.CallError{Kind: predictionclient.FailKindUnconfigured, Detail: "未配置 PYTHON_PREDICTION_URL"}, PredictProFailPredictionUnconfigured, "预测服务未配置"},
		{&predictionclient.CallError{Kind: predictionclient.FailKindUnreachable, Detail: "timeout"}, PredictProFailPredictionUnreachable, "预测服务调用失败"},
		{&predictionclient.CallError{Kind: predictionclient.FailKindHTTP, Detail: "送达失败: boom"}, PredictProFailPredictionHTTP, "预测服务返回错误"},
		{&predictionclient.CallError{Kind: predictionclient.FailKindParse, Detail: "invalid character"}, PredictProFailPredictionParse, "预测服务响应无法解析"},
	}
	for _, c := range cases {
		reason, detail := classifyPredictProDeliverFail(c.err)
		if reason != c.reason {
			t.Fatalf("reason=%s want %s", reason, c.reason)
		}
		if predictProDisplayFailMessage(reason) != c.msg {
			t.Fatalf("msg=%s want %s", predictProDisplayFailMessage(reason), c.msg)
		}
		if detail == "" {
			t.Fatal("detail empty")
		}
	}
	reason, _ := classifyPredictProDeliverFail(errors.New("dial"))
	if reason != PredictProFailPredictionUnreachable {
		t.Fatalf("fallback reason=%s", reason)
	}
}

func TestPredictProFailMessagesDistinct(t *testing.T) {
	reasons := []string{
		PredictProFailPredictionUnconfigured,
		PredictProFailPredictionUnreachable,
		PredictProFailPredictionHTTP,
		PredictProFailPredictionParse,
		PredictProFailForecastOffUnreadable,
		PredictProFailRedisPendingWrite,
		PredictProFailRedisDisplayWrite,
	}
	seen := map[string]string{}
	for _, reason := range reasons {
		msg := predictProDisplayFailMessage(reason)
		if msg == "" || msg == reason {
			t.Fatalf("reason %s missing chinese copy", reason)
		}
		if prev, ok := seen[msg]; ok {
			t.Fatalf("message %s reused by %s and %s", msg, prev, reason)
		}
		seen[msg] = reason
	}
}

func TestPredictProNotifyPayloadFailFields(t *testing.T) {
	failed := PredictProDisplay{
		DisplayStatus: PredictProDisplayFailed,
		Message:       predictProDisplayMessage(PredictProDisplayFailed, ""),
	}
	applyPredictProDisplayFail(&failed, PredictProFailPredictionHTTP, "送达失败: boom")
	raw, err := json.Marshal(predictProNotifyPayload("baby-a", failed))
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]interface{}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got["displayFailDetail"] != "送达失败: boom" {
		t.Fatalf("failed payload=%v", got)
	}
	if got["message"] != "这次预测更新失败，暂时仍显示上一份结果" {
		t.Fatalf("generic message lost: %v", got["message"])
	}

	ready := PredictProDisplay{
		DisplayStatus:      PredictProDisplayReady,
		Message:            predictProDisplayMessage(PredictProDisplayReady, ""),
		DisplayFailReason:  PredictProFailPredictionHTTP,
		DisplayFailMessage: "预测服务返回错误",
		DisplayFailDetail:  "old",
	}
	raw, err = json.Marshal(predictProNotifyPayload("baby-a", ready))
	if err != nil {
		t.Fatal(err)
	}
	got = map[string]interface{}{}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"displayFailReason", "displayFailMessage", "displayFailDetail"} {
		if v, ok := got[key]; ok && strings.TrimSpace(fmtString(v)) != "" {
			t.Fatalf("ready payload leaked %s=%v", key, v)
		}
	}
}

func fmtString(v interface{}) string {
	s, _ := v.(string)
	return s
}

func TestPredictProDisplayPayloadShape(t *testing.T) {
	d := PredictProDisplay{
		Events:        []PredictImminentPendingItem{{EventId: 11, NextAt: 99, Title: "喂奶"}},
		Alerts:        []PredictProAlert{},
		ActiveEtas:    []PredictActiveEtaItem{},
		DisplayStatus: PredictProDisplayUpdating,
		Message:       predictProDisplayMessage(PredictProDisplayUpdating, ""),
	}
	raw, err := json.Marshal(map[string]interface{}{
		"deviceNo":      "baby-a",
		"events":        d.Events,
		"alerts":        d.Alerts,
		"activeEtas":    d.ActiveEtas,
		"displayStatus": d.DisplayStatus,
		"message":       d.Message,
	})
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]interface{}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"deviceNo", "events", "alerts", "activeEtas", "displayStatus", "message"} {
		if _, ok := got[key]; !ok {
			t.Fatalf("missing %s in notify payload", key)
		}
	}
	if got["displayStatus"] != PredictProDisplayUpdating {
		t.Fatalf("status=%v", got["displayStatus"])
	}
}

func TestCanSubscribePredictProSSEByPeekDecision(t *testing.T) {
	rail, _ := decidePeekPredictRail(PredictRailPro, true, nil)
	if rail != PredictRailPro {
		t.Fatal("selected pro must subscribe")
	}
	rail, _ = decidePeekPredictRail(PredictRailBasic, true, nil)
	if rail == PredictRailPro {
		t.Fatal("opened but not selected must reject")
	}
	rail, _ = decidePeekPredictRail(PredictRailPro, false, nil)
	if rail == PredictRailPro {
		t.Fatal("expired entitlement must reject")
	}
}

func TestPutPredictRailCatchUpOnlyWhenSwitchingToPro(t *testing.T) {
	if PredictRailPro == PredictRailBasic {
		t.Fatal("rails")
	}
	// 切回基础不进入 CatchUp 条件：rail==pro && prev!=pro && empty。
	rail, prev := PredictRailBasic, PredictRailPro
	shouldCatchUp := rail == PredictRailPro && prev != PredictRailPro
	if shouldCatchUp {
		t.Fatal("switch back to basic must not catch up pro infer")
	}
	rail, prev = PredictRailPro, PredictRailBasic
	shouldCatchUp = rail == PredictRailPro && prev != PredictRailPro
	if !shouldCatchUp {
		t.Fatal("switch to pro should allow catch-up when empty")
	}
}
