package device

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"hello/internal/dao"
	"hello/internal/model/entity"
	"hello/internal/platform/dbcfg"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/frame/g"
)

func TestEventInfluencePersistAndDeleteCleanup(t *testing.T) {
	if os.Getenv("DEVICE_DB_LINK") == "" {
		t.Skip("DEVICE_DB_LINK 未设置")
	}
	dbcfg.ApplyGroupFromEnv("device-service", "default", "DEVICE_DB_LINK", "GF_DATABASE_DEFAULT_LINK")
	// 无 Redis 配置时 cachekit 会 panic；指向本机以便失败走警告而不是中断写路径。
	gredis.SetConfig(&gredis.Config{Address: "127.0.0.1:6379"})
	ctx := context.Background()
	if err := EnsureEventInfluenceEventIdsColumn(ctx); err != nil {
		t.Fatal(err)
	}
	n, err := g.DB().GetValue(ctx, `
SELECT COUNT(*) FROM information_schema.COLUMNS
WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'event' AND COLUMN_NAME = 'influence_event_ids'`)
	if err != nil {
		t.Fatal(err)
	}
	if n.Int() == 0 {
		t.Fatal("influence_event_ids 列不存在")
	}

	svc := DeviceAdmin()
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	nameA := "infA-" + suffix
	nameB := "infB-" + suffix
	nameC := "infC-" + suffix
	idB, err := svc.AddEvent(ctx, nameB, "one", "", "#112233", "", "", 0, 0, 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = svc.DeleteEvent(ctx, idB) }()
	idC, err := svc.AddEvent(ctx, nameC, "one", "", "#112233", "", "", 0, 0, 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = svc.DeleteEvent(ctx, idC) }()

	idA, err := svc.AddEvent(ctx, nameA, "one", "", "#112233", "", "", 0, 0, 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = svc.DeleteEvent(ctx, idA) }()

	rowA := mustLoadEvent(t, ctx, idA)
	if len(rowA.InfluenceEventIds) != 0 {
		t.Fatalf("新建应为空名单, got %#v", rowA.InfluenceEventIds)
	}
	raw, err := json.Marshal(rowA)
	if err != nil {
		t.Fatal(err)
	}
	if !jsonContainsEmptyInfluence(raw) {
		t.Fatalf("JSON 应含 influenceEventIds:[], got %s", raw)
	}

	ids := []int64{idB, idC}
	if err := svc.UpdateEvent(ctx, idA, nameA, "one", "", "#112233", "", "", nil, 0, 0, &ids); err != nil {
		t.Fatal(err)
	}
	rowA = mustLoadEvent(t, ctx, idA)
	if len(rowA.InfluenceEventIds) != 2 || rowA.InfluenceEventIds[0] != idB || rowA.InfluenceEventIds[1] != idC {
		t.Fatalf("更新后名单应为 [%d %d], got %#v", idB, idC, rowA.InfluenceEventIds)
	}

	if err := svc.UpdateEvent(ctx, idA, nameA, "one", "alias", "#112233", "", "", nil, 0, 0, nil); err != nil {
		t.Fatal(err)
	}
	rowA = mustLoadEvent(t, ctx, idA)
	if len(rowA.InfluenceEventIds) != 2 || rowA.InfluenceEventIds[0] != idB || rowA.InfluenceEventIds[1] != idC {
		t.Fatalf("省略字段应保留名单, got %#v", rowA.InfluenceEventIds)
	}

	deletedB := idB
	if err := svc.DeleteEvent(ctx, idB); err != nil {
		t.Fatal(err)
	}
	idB = 0
	rowA = mustLoadEvent(t, ctx, idA)
	for _, id := range rowA.InfluenceEventIds {
		if id == deletedB {
			t.Fatal("删除后名单仍含 B")
		}
	}
	if len(rowA.InfluenceEventIds) != 1 || rowA.InfluenceEventIds[0] != idC {
		t.Fatalf("删除 B 后 A 名单应只剩 C, got %#v", rowA.InfluenceEventIds)
	}
}

func mustLoadEvent(t *testing.T, ctx context.Context, id int64) entity.Event {
	t.Helper()
	var row entity.Event
	if err := dao.Event.Ctx(ctx).Where(dao.Event.Columns().Id, id).Scan(&row); err != nil {
		t.Fatal(err)
	}
	if row.Id != id {
		t.Fatalf("未读到事件 %d", id)
	}
	if row.InfluenceEventIds == nil {
		row.InfluenceEventIds = entity.InfluenceEventIDList{}
	}
	return row
}

func jsonContainsEmptyInfluence(raw []byte) bool {
	var m map[string]interface{}
	if err := json.Unmarshal(raw, &m); err != nil {
		return false
	}
	v, ok := m["influenceEventIds"]
	if !ok {
		return false
	}
	arr, ok := v.([]interface{})
	return ok && len(arr) == 0
}
