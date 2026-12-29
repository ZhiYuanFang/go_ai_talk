package historyctrl

import (
	"reflect"
	"testing"
)

func TestParseAdminHistoryEventIds(t *testing.T) {
	cases := []struct {
		raw  string
		want []int64
	}{
		{"", nil},
		{"  ", nil},
		{"1,2,5", []int64{1, 2, 5}},
		{"1, abc, 2, -3, 0, 2x, 8", []int64{1, 2, 8}},
		{" 11 , , 12 ", []int64{11, 12}},
	}
	for _, c := range cases {
		got := parseAdminHistoryEventIds(c.raw)
		if !reflect.DeepEqual(got, c.want) {
			t.Fatalf("raw=%q got=%v want=%v", c.raw, got, c.want)
		}
	}
}
