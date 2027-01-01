package voicectrl

import (
	"os"
	"strings"
	"testing"
)

func TestSnapshotGetIsReadOnly(t *testing.T) {
	raw, err := os.ReadFile("device_predict_rail_controller.go")
	if err != nil {
		t.Fatal(err)
	}
	src := string(raw)
	start := strings.Index(src, "func (c *DevicePredictRailController) SnapshotGet")
	if start < 0 {
		t.Fatal("SnapshotGet not found")
	}
	body := src[start:]
	if strings.Contains(body, "StartPredictProWriteback") {
		t.Fatal("snapshot GET must not start pro writeback")
	}
	if strings.Contains(body, `Mutation: "rebuild"`) {
		t.Fatal("snapshot GET must not request rebuild retrain")
	}
	if !strings.Contains(body, "LoadPredictProDisplay") {
		t.Fatal("snapshot GET must still load current display")
	}
	if !strings.Contains(body, "ApplyPredictProExpiryRollback") {
		t.Fatal("snapshot GET must keep expiry rollback")
	}
	if !strings.Contains(body, "当前未选用 Pro 或权益无效") {
		t.Fatal("snapshot GET must still reject non-pro selection")
	}
	for _, field := range []string{"Events:", "Alerts:", "ActiveEtas:", "DisplayStatus:", "Message:"} {
		if !strings.Contains(body, field) {
			t.Fatalf("snapshot GET must still return %s", field)
		}
	}
}

func TestPredictProWritebackEntriesRemain(t *testing.T) {
	internal, err := os.ReadFile("voice_predict_pro_internal.go")
	if err != nil {
		t.Fatal(err)
	}
	src := string(internal)
	for _, needle := range []string{
		"NotifyPredictProWriteback",
		`NotifyPredictProDeliver(ctx, deviceNo, "ensure"`,
		`Mutation: "retrain"`,
	} {
		if !strings.Contains(src, needle) {
			t.Fatalf("internal pro path missing %s", needle)
		}
	}

	rail, err := os.ReadFile("../../services/voice/predict_rail.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rail), `NotifyPredictProDeliver(context.Background(), deviceNo, "switch"`) {
		t.Fatal("switch to pro with empty display must still write back")
	}

	forecast, err := os.ReadFile("../../services/voice/predict_forecast_off.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(forecast), `NotifyPredictProDeliver(ctx, deviceNo, "none"`) {
		t.Fatal("forecast-off must still write back")
	}
}
