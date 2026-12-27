package voice

import (
	"errors"
	"testing"
)

func TestDecidePeekPredictRail(t *testing.T) {
	rail, st := decidePeekPredictRail(PredictRailPro, true, nil)
	if rail != PredictRailPro || st != PredictProStatusActive {
		t.Fatalf("pro+active: rail=%s status=%s", rail, st)
	}
	rail, st = decidePeekPredictRail(PredictRailPro, false, nil)
	if rail != PredictRailBasic || st != PredictProStatusInactive {
		t.Fatalf("expired pro: rail=%s status=%s", rail, st)
	}
	rail, st = decidePeekPredictRail(PredictRailBasic, true, nil)
	if rail != PredictRailBasic || st != PredictProStatusActive {
		t.Fatalf("opened but unused: rail=%s status=%s", rail, st)
	}
	rail, st = decidePeekPredictRail("", true, nil)
	if rail != PredictRailBasic || st != PredictProStatusActive {
		t.Fatalf("no stored choice: rail=%s status=%s", rail, st)
	}
	rail, st = decidePeekPredictRail(PredictRailPro, false, errors.New("cash down"))
	if rail != PredictRailBasic || st != PredictProStatusUnknown {
		t.Fatalf("cash fail: rail=%s status=%s", rail, st)
	}
}
