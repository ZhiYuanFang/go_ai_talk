package history

import (
	"sort"
	"strings"

	predictionclient "hello/internal/clients/prediction"
	"hello/internal/model/entity"
)

const (
	predictUnixSecMin int64 = 1_000_000_000
	predictUnixSecMax int64 = 1_000_000_000_000
)

// proExpectStamp 一行待写回的 Pro 预计；全空表示省略或清空。
type proExpectStamp struct {
	HistoryID int64
	Start     *int64
	End       *int64
	Amount    *float64
}

func isPredictUnixSecond(ts int64) bool {
	return ts >= predictUnixSecMin && ts < predictUnixSecMax
}

func eventByID(catalog []entity.Event) map[int64]entity.Event {
	out := make(map[int64]entity.Event, len(catalog))
	for _, ev := range catalog {
		if ev.Id > 0 {
			out[ev.Id] = ev
		}
	}
	return out
}

func catalogRootID(eventID int64, byID map[int64]entity.Event) int64 {
	if eventID <= 0 {
		return eventID
	}
	seen := map[int64]struct{}{}
	cur := eventID
	for {
		if _, ok := seen[cur]; ok {
			return eventID
		}
		seen[cur] = struct{}{}
		ev, ok := byID[cur]
		if !ok || ev.ParentId <= 0 {
			if ok {
				return ev.Id
			}
			return cur
		}
		cur = ev.ParentId
	}
}

func catalogRootIsAppointment(eventID int64, byID map[int64]entity.Event) bool {
	root := catalogRootID(eventID, byID)
	if ev, ok := byID[root]; ok && ev.IsAppointment == 1 {
		return true
	}
	if ev, ok := byID[eventID]; ok && ev.IsAppointment == 1 {
		return true
	}
	return false
}

// predictionBucketKey 合并根同桶，非合并按叶子；预约返回 0。
func predictionBucketKey(eventID int64, byID map[int64]entity.Event) int64 {
	if eventID <= 0 || catalogRootIsAppointment(eventID, byID) {
		return 0
	}
	root := catalogRootID(eventID, byID)
	if ev, ok := byID[root]; ok && ev.MergePredict == 1 {
		return root
	}
	return eventID
}

func historyOccursBefore(a, b entity.History) bool {
	if a.StartTime != b.StartTime {
		return a.StartTime < b.StartTime
	}
	return a.Id < b.Id
}

func sortHistoryTimeline(rows []entity.History) {
	sort.SliceStable(rows, func(i, j int) bool {
		return historyOccursBefore(rows[i], rows[j])
	})
}

func mixedNonAppointmentPrefix(rows []entity.History, target entity.History, byID map[int64]entity.Event) []entity.History {
	out := make([]entity.History, 0, len(rows))
	for _, row := range rows {
		if row.Id <= 0 || row.StartTime <= 0 {
			continue
		}
		if catalogRootIsAppointment(row.EventId, byID) {
			continue
		}
		if !historyOccursBefore(row, target) {
			continue
		}
		out = append(out, row)
	}
	sortHistoryTimeline(out)
	return out
}

func matchPrefixEvent(bucket int64, events []predictionclient.EventPredict) *predictionclient.EventPredict {
	for i := range events {
		ev := events[i]
		if ev.EventId == bucket || ev.RootEventId == bucket || ev.LeafEventId == bucket {
			cp := ev
			return &cp
		}
	}
	return nil
}

func stampFromPrefixEvent(target entity.History, pred *predictionclient.EventPredict, byID map[int64]entity.Event) proExpectStamp {
	out := proExpectStamp{HistoryID: target.Id}
	if pred == nil || !isPredictUnixSecond(pred.NextAt) {
		return out
	}
	start := pred.NextAt
	out.Start = &start
	ev := byID[target.EventId]
	if strings.EqualFold(strings.TrimSpace(ev.EventType), "one") {
		return out
	}
	if pred.ExpectAmount > 0 {
		amt := pred.ExpectAmount
		out.Amount = &amt
	}
	if pred.ExpectDurationSec > 0 {
		end := pred.NextAt + pred.ExpectDurationSec
		out.End = &end
	}
	return out
}

// planProExpectReplay 按桶时间轴计算应写入的 Pro 戳。infer 只接收目标行截止，前缀由契约保证不含自身与后续。
func planProExpectReplay(
	rows []entity.History,
	catalog []entity.Event,
	infer func(beforeStartTime, beforeHistoryID int64) (*predictionclient.InferResult, error),
) ([]proExpectStamp, error) {
	byID := eventByID(catalog)
	byBucket := map[int64][]entity.History{}
	for _, row := range rows {
		if row.Id <= 0 || row.StartTime <= 0 {
			continue
		}
		bucket := predictionBucketKey(row.EventId, byID)
		if bucket <= 0 {
			continue
		}
		byBucket[bucket] = append(byBucket[bucket], row)
	}
	out := make([]proExpectStamp, 0)
	for bucket, group := range byBucket {
		sortHistoryTimeline(group)
		for i, target := range group {
			if i == 0 {
				out = append(out, proExpectStamp{HistoryID: target.Id})
				continue
			}
			prefix := mixedNonAppointmentPrefix(rows, target, byID)
			if len(prefix) == 0 {
				out = append(out, proExpectStamp{HistoryID: target.Id})
				continue
			}
			res, err := infer(target.StartTime, target.Id)
			if err != nil {
				return nil, err
			}
			var events []predictionclient.EventPredict
			if res != nil {
				events = res.Events
			}
			out = append(out, stampFromPrefixEvent(target, matchPrefixEvent(bucket, events), byID))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].HistoryID < out[j].HistoryID })
	return out, nil
}
