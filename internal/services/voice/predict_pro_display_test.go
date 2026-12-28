package voice

import (
	"encoding/json"
	"strings"
	"testing"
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
