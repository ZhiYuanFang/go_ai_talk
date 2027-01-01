package device

import (
	"context"
	"strings"

	"hello/internal/dao"
	"hello/internal/model/entity"
)

// ParseInfluenceEventIDsForm 解析 multipart/JSON 表单中的影响名单。
func ParseInfluenceEventIDsForm(raw string) ([]int64, error) {
	return entity.ParseInfluenceEventIDsJSON(raw)
}

// influenceCandidateIDs 可作为「影响本事件的事件」的 id：全部子事件与无子根。
func influenceCandidateIDs(rows []entity.Event) map[int64]struct{} {
	childCount := map[int64]int{}
	for _, row := range rows {
		pid := normalizeEventParentID(row.ParentId)
		if pid > 0 {
			childCount[pid]++
		}
	}
	out := map[int64]struct{}{}
	for _, row := range rows {
		if row.Id <= 0 {
			continue
		}
		pid := normalizeEventParentID(row.ParentId)
		if pid > 0 || childCount[row.Id] == 0 {
			out[row.Id] = struct{}{}
		}
	}
	return out
}

// FilterInfluenceEventIDs 去掉自身、非法 id、有子根，并去重保序。
func FilterInfluenceEventIDs(selfID int64, requested []int64, rows []entity.Event) []int64 {
	allowed := influenceCandidateIDs(rows)
	seen := map[int64]struct{}{}
	out := make([]int64, 0, len(requested))
	for _, id := range requested {
		if id <= 0 || id == selfID {
			continue
		}
		if _, ok := allowed[id]; !ok {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

func loadEventRowsForInfluence(ctx context.Context) ([]entity.Event, error) {
	rows := make([]entity.Event, 0)
	err := dao.Event.Ctx(ctx).Fields(eventListFields()...).OrderAsc(dao.Event.Columns().Id).Scan(&rows)
	if err != nil {
		return nil, err
	}
	normalizeEventRows(rows)
	return rows, nil
}

func resolveInfluenceEventIDsForWrite(ctx context.Context, selfID int64, requested []int64) (entity.InfluenceEventIDList, error) {
	rows, err := loadEventRowsForInfluence(ctx)
	if err != nil {
		return nil, err
	}
	return entity.InfluenceEventIDList(FilterInfluenceEventIDs(selfID, requested, rows)), nil
}

func encodeInfluenceEventIDs(ids entity.InfluenceEventIDList) string {
	v, err := ids.Value()
	if err != nil || v == nil {
		return "[]"
	}
	s, _ := v.(string)
	if strings.TrimSpace(s) == "" {
		return "[]"
	}
	return s
}

// stripDeletedEventFromInfluenceLists 删除后从其余事件名单去掉该 id。
func stripDeletedEventFromInfluenceLists(ctx context.Context, deletedID int64) error {
	if deletedID <= 0 {
		return nil
	}
	rows, err := loadEventRowsForInfluence(ctx)
	if err != nil {
		return err
	}
	for _, row := range rows {
		if len(row.InfluenceEventIds) == 0 {
			continue
		}
		kept := make([]int64, 0, len(row.InfluenceEventIds))
		changed := false
		for _, id := range row.InfluenceEventIds {
			if id == deletedID {
				changed = true
				continue
			}
			kept = append(kept, id)
		}
		if !changed {
			continue
		}
		_, err := dao.Event.Ctx(ctx).Where(dao.Event.Columns().Id, row.Id).Data(map[string]interface{}{
			dao.Event.Columns().InfluenceEventIds: encodeInfluenceEventIDs(entity.InfluenceEventIDList(kept)),
		}).Update()
		if err != nil {
			return err
		}
	}
	return nil
}
