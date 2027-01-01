package device

import (
	"testing"

	"hello/internal/model/entity"
)

func TestFilterInfluenceEventIDs(t *testing.T) {
	rows := []entity.Event{
		{Id: 1, Name: "喂养", ParentId: 0},
		{Id: 2, Name: "配方奶", ParentId: 1},
		{Id: 3, Name: "母乳", ParentId: 1},
		{Id: 4, Name: "洗澡", ParentId: 0},
		{Id: 5, Name: "睡眠", ParentId: 0},
	}
	got := FilterInfluenceEventIDs(5, []int64{1, 2, 3, 4, 5, 99, 2}, rows)
	if len(got) != 3 || got[0] != 2 || got[1] != 3 || got[2] != 4 {
		t.Fatalf("got %#v", got)
	}
}

func TestFilterInfluenceEventIDsEmpty(t *testing.T) {
	rows := []entity.Event{{Id: 4, Name: "洗澡", ParentId: 0}}
	got := FilterInfluenceEventIDs(4, nil, rows)
	if len(got) != 0 {
		t.Fatalf("got %#v", got)
	}
}
