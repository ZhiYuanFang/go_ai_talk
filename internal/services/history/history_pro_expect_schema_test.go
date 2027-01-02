package history

import (
	"os"
	"strings"
	"testing"

	"hello/internal/dao"
	"hello/internal/model/entity"
)

func entityHistoryFixture() entity.History {
	start := int64(1700000000)
	amt := 12.5
	return entity.History{
		DeviceNo:           "baby-1",
		EventId:            10,
		EventName:          "配方奶",
		StartTime:          start,
		ProExpectStartTime: &start,
		ProExpectAmount:    &amt,
	}
}

func TestHistoryListSelectFieldsIncludeProExpect(t *testing.T) {
	c := dao.History.Columns()
	want := map[string]bool{
		c.ProExpectStartTime: false,
		c.ProExpectEndTime:   false,
		c.ProExpectAmount:    false,
	}
	for _, f := range historyListSelectFields() {
		name, _ := f.(string)
		if _, ok := want[name]; ok {
			want[name] = true
		}
	}
	for name, ok := range want {
		if !ok {
			t.Fatalf("list select missing %s", name)
		}
	}
	if c.ProExpectStartTime != "pro_expect_start_time" || c.ExpectStartTime != "expect_start_time" {
		t.Fatalf("pro/basic columns must stay independent: pro=%s basic=%s", c.ProExpectStartTime, c.ExpectStartTime)
	}
}

func TestHistoryInsertDataOmitsProExpectByDefault(t *testing.T) {
	data := historyInsertData(entityHistoryFixture())
	c := dao.History.Columns()
	if _, ok := data[c.ProExpectStartTime]; ok {
		t.Fatal("insert must not write pro expect columns from client row")
	}
}

func TestEnsureHistoryProExpectColumnsSource(t *testing.T) {
	raw, err := os.ReadFile("schema_pro_expect.go")
	if err != nil {
		t.Fatal(err)
	}
	src := string(raw)
	for _, needle := range []string{"pro_expect_start_time", "pro_expect_end_time", "pro_expect_amount", "information_schema.COLUMNS"} {
		if !strings.Contains(src, needle) {
			t.Fatalf("schema ensure missing %s", needle)
		}
	}
	mainRaw, err := os.ReadFile("../../../cmd/history-service/main.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(mainRaw), "EnsureHistoryProExpectColumns") {
		t.Fatal("history-service must ensure pro expect columns on startup")
	}
}
