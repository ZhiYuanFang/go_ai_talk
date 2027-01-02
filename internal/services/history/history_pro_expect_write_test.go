package history

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	v1 "hello/api/v1"
	"hello/internal/dao"
	"hello/internal/model/entity"
)

func TestOrdinaryWritesIgnoreClientProExpect(t *testing.T) {
	start := int64(1700000100)
	amt := 30.0
	item := entity.History{
		DeviceNo:           "baby-1",
		EventId:            10,
		StartTime:          start,
		ExpectStartTime:    &start,
		ExpectAmount:       &amt,
		ProExpectStartTime: &start,
		ProExpectAmount:    &amt,
	}
	insert := historyInsertData(item)
	update := historyUpdateData(item)
	patch := historyExpectPatchData(item.ExpectStartTime, item.ExpectEndTime, item.ExpectAmount)
	c := dao.History.Columns()
	for _, data := range []map[string]interface{}{insert, update, patch} {
		if _, ok := data[c.ProExpectStartTime]; ok {
			t.Fatalf("ordinary write must ignore pro columns: %#v", data)
		}
		if _, ok := data[c.ProExpectEndTime]; ok {
			t.Fatalf("ordinary write must ignore pro columns: %#v", data)
		}
		if _, ok := data[c.ProExpectAmount]; ok {
			t.Fatalf("ordinary write must ignore pro columns: %#v", data)
		}
	}
	if insert[c.ExpectStartTime] != start {
		t.Fatalf("basic expectStartTime must still persist, got %#v", insert[c.ExpectStartTime])
	}
	stripClientProExpectFields(&item)
	if item.ProExpectStartTime != nil || item.ExpectStartTime == nil {
		t.Fatalf("strip must clear only pro fields: %+v", item)
	}
}

func TestAddUpdateExpectBatchJSONCannotBindProExpect(t *testing.T) {
	raw := []byte(`{"deviceNo":"baby-1","eventId":10,"eventName":"配方奶","startTime":1700000100,"expectStartTime":1700000000,"proExpectStartTime":1699990000}`)
	var add v1.DeviceHistoryEventAddReq
	if err := json.Unmarshal(raw, &add); err != nil {
		t.Fatal(err)
	}
	if add.ExpectStartTime == nil || *add.ExpectStartTime != 1700000000 {
		t.Fatalf("basic expect must bind: %+v", add)
	}
	var upd v1.DeviceHistoryEventUpdateReq
	if err := json.Unmarshal([]byte(`{"id":1,"deviceNo":"baby-1","endTime":1700000200,"proExpectStartTime":1699990000}`), &upd); err != nil {
		t.Fatal(err)
	}
	var batch v1.DeviceHistoryEventExpectBatchItem
	if err := json.Unmarshal([]byte(`{"id":1,"expectStartTime":1700000000,"proExpectStartTime":1699990000}`), &batch); err != nil {
		t.Fatal(err)
	}
	if batch.ExpectStartTime == nil || *batch.ExpectStartTime != 1700000000 {
		t.Fatalf("expect-batch basic field must bind: %+v", batch)
	}
}

func TestNotifyPayloadIncludesProExpectWhenStored(t *testing.T) {
	start := int64(1700000100)
	end := int64(1700000400)
	amt := 90.0
	payload := historyToNotifyPayload(context.Background(), entity.History{
		Id:                 7,
		DeviceNo:           "baby-1",
		EventId:            0,
		EventName:          "配方奶",
		StartTime:          start,
		ProExpectStartTime: &start,
		ProExpectEndTime:   &end,
		ProExpectAmount:    &amt,
	})
	if payload["proExpectStartTime"] != start || payload["proExpectEndTime"] != end || payload["proExpectAmount"] != amt {
		t.Fatalf("notify missing pro expect: %#v", payload)
	}
	empty := historyToNotifyPayload(context.Background(), entity.History{Id: 8, DeviceNo: "baby-1", EventId: 0, StartTime: start})
	if _, ok := empty["proExpectStartTime"]; ok {
		t.Fatal("empty pro expect must omit from notify")
	}
}

func TestListJSONOmitsEmptyProExpect(t *testing.T) {
	raw, err := json.Marshal(entity.History{Id: 1, DeviceNo: "baby-1", EventId: 10, StartTime: 1})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "proExpect") {
		t.Fatalf("empty pro expect must omit: %s", raw)
	}
	start := int64(1700000100)
	raw, err = json.Marshal(entity.History{Id: 1, DeviceNo: "baby-1", EventId: 10, StartTime: 1, ProExpectStartTime: &start})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"proExpectStartTime":1700000100`) {
		t.Fatalf("stored pro expect must list: %s", raw)
	}
}

func TestAddHistorySourceStripsClientProExpect(t *testing.T) {
	raw, err := os.ReadFile("local.go")
	if err != nil {
		t.Fatal(err)
	}
	src := string(raw)
	if strings.Count(src, "stripClientProExpectFields") < 2 {
		t.Fatal("add and update must strip client pro expect")
	}
}
