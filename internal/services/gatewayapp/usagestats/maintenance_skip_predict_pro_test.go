package usagestats

import "testing"

func TestPredictProAppSSESkippedFromUsage(t *testing.T) {
	if !isMaintenanceAPI("GET", "/device/app/sse/predict-pro") {
		t.Fatal("App Pro SSE must not count as short usage")
	}
	if isMaintenanceAPI("GET", "/device/api/predict/pro/snapshot") {
		t.Fatal("snapshot GET should remain a normal App API unless already skipped")
	}
}
