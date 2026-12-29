package history

import (
	"hello/internal/model/entity"
	contracts "hello/internal/services/contracts"
)

// pageCachedHistory 从已按 id 倒序的全量列表切页；total 为过滤后长度。
func pageCachedHistory(items []entity.History, page, pageSize int) contracts.HistoryPageResult {
	total := len(items)
	if total == 0 {
		return contracts.HistoryPageResult{List: []entity.History{}, Total: 0, Page: page, PageSize: pageSize}
	}
	start := (page - 1) * pageSize
	if start >= total {
		return contracts.HistoryPageResult{List: []entity.History{}, Total: total, Page: page, PageSize: pageSize}
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	out := make([]entity.History, end-start)
	copy(out, items[start:end])
	return contracts.HistoryPageResult{List: out, Total: total, Page: page, PageSize: pageSize}
}

func filterHistoryByEventIDs(items []entity.History, eventIds []int64) []entity.History {
	ids := uniquePositiveEventIDs(eventIds)
	if len(ids) == 0 {
		return items
	}
	allow := make(map[int64]struct{}, len(ids))
	for _, id := range ids {
		allow[id] = struct{}{}
	}
	out := make([]entity.History, 0, len(items))
	for _, item := range items {
		if _, ok := allow[item.EventId]; ok {
			out = append(out, item)
		}
	}
	return out
}

func filterHistoryByStartTime(items []entity.History, startTime, endTime int64) []entity.History {
	if startTime <= 0 && endTime <= 0 {
		return items
	}
	out := make([]entity.History, 0, len(items))
	for _, item := range items {
		if startTime > 0 && item.StartTime < startTime {
			continue
		}
		if endTime > 0 && item.StartTime > endTime {
			continue
		}
		out = append(out, item)
	}
	return out
}
