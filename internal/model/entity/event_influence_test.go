package entity

import (
	"encoding/json"
	"testing"
)

func TestInfluenceEventIDListMarshalEmpty(t *testing.T) {
	var ids InfluenceEventIDList
	b, err := json.Marshal(ids)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "[]" {
		t.Fatalf("got %s", b)
	}
}

func TestParseInfluenceEventIDsJSON(t *testing.T) {
	ids, err := ParseInfluenceEventIDsJSON(`[12,15]`)
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 2 || ids[0] != 12 || ids[1] != 15 {
		t.Fatalf("got %#v", ids)
	}
	empty, err := ParseInfluenceEventIDsJSON("")
	if err != nil {
		t.Fatal(err)
	}
	if len(empty) != 0 {
		t.Fatalf("empty got %#v", empty)
	}
}
