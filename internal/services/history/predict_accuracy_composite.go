package history

import "math"

const (
	predictAccuracyTimeZeroSec      = 7200
	predictAccuracyQtyZeroRelErr    = 0.5
	predictAccuracyTimeWeight       = 0.7
	predictAccuracyQtyWeight        = 0.3
	predictAccuracyCompositeEpsilon = 1e-9
)

// predictAccuracyTimeScore |实际−预计|≤1800 满分，≥7200 零分，中间线性。
func predictAccuracyTimeScore(absDiffSec int64) float64 {
	d := absDiffSec
	if d < 0 {
		d = -d
	}
	if d <= predictAccuracyHitWindowSec {
		return 100
	}
	if d >= predictAccuracyTimeZeroSec {
		return 0
	}
	span := float64(predictAccuracyTimeZeroSec - predictAccuracyHitWindowSec)
	return 100.0 * (1.0 - float64(d-predictAccuracyHitWindowSec)/span)
}

// predictAccuracyQtyScore 相对误差 0 满分，≥0.5 零分，中间线性。
func predictAccuracyQtyScore(expect, actual float64) float64 {
	denom := math.Abs(expect)
	if denom < predictAccuracyCompositeEpsilon {
		denom = predictAccuracyCompositeEpsilon
	}
	err := math.Abs(actual-expect) / denom
	if err <= 0 {
		return 100
	}
	if err >= predictAccuracyQtyZeroRelErr {
		return 0
	}
	return 100.0 * (1.0 - err/predictAccuracyQtyZeroRelErr)
}

func predictAccuracyCompositeScore(timeScore float64, qtyScore *float64) float64 {
	if qtyScore == nil {
		return clampScore(timeScore)
	}
	return clampScore(predictAccuracyTimeWeight*timeScore + predictAccuracyQtyWeight*(*qtyScore))
}

func clampScore(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

func predictAccuracyDayPercent(scores []float64) *int {
	if len(scores) == 0 {
		return nil
	}
	sum := 0.0
	for _, s := range scores {
		sum += s
	}
	p := int(math.Round(sum / float64(len(scores))))
	return &p
}

// historyCompositeScore 用已存预计与实际行计算合成分；无量维时退回纯时间分。
func historyCompositeScore(expectStart, actualStart int64, expectAmount *float64, actualAmount float64, expectEnd *int64, actualEnd int64, oneShot bool) float64 {
	diff := actualStart - expectStart
	if diff < 0 {
		diff = -diff
	}
	timeScore := predictAccuracyTimeScore(diff)
	if oneShot {
		return predictAccuracyCompositeScore(timeScore, nil)
	}
	if expectAmount != nil && *expectAmount > 0 && actualAmount > 0 {
		q := predictAccuracyQtyScore(*expectAmount, actualAmount)
		return predictAccuracyCompositeScore(timeScore, &q)
	}
	if expectEnd != nil && *expectEnd > expectStart && actualEnd > actualStart {
		expectDur := float64(*expectEnd - expectStart)
		actualDur := float64(actualEnd - actualStart)
		q := predictAccuracyQtyScore(expectDur, actualDur)
		return predictAccuracyCompositeScore(timeScore, &q)
	}
	return predictAccuracyCompositeScore(timeScore, nil)
}
