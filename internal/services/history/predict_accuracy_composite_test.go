package history

import "testing"

func TestPredictAccuracyCompositeDayPercent(t *testing.T) {
	if got := predictAccuracyDayPercent(nil); got != nil {
		t.Fatalf("empty day must be null, got %v", *got)
	}
	full := historyCompositeScore(1700000000, 1700000000+600, nil, 0, nil, 0, true)
	p := predictAccuracyDayPercent([]float64{full})
	if p == nil || *p != 100 {
		t.Fatalf("time-only full window day percent want 100, got %v score=%v", p, full)
	}
	amt := 100.0
	weighted := historyCompositeScore(1700000000, 1700000000, &amt, 100, nil, 0, false)
	if weighted != 100 {
		t.Fatalf("perfect amount row want 100, got %v", weighted)
	}
	half := historyCompositeScore(1700000000, 1700000000, &amt, 150, nil, 0, false)
	// S_time=100, rel err=0.5 → S_qty=0 → 0.7*100+0.3*0=70
	if half != 70 {
		t.Fatalf("weighted qty zero want 70, got %v", half)
	}
}
