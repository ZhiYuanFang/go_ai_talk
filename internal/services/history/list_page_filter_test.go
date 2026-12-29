package history

import (
	"reflect"
	"testing"
)

func TestUniquePositiveEventIDs(t *testing.T) {
	got := uniquePositiveEventIDs([]int64{1, 0, 2, 1, -3, 2, 8})
	want := []int64{1, 2, 8}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got=%v want=%v", got, want)
	}
	if uniquePositiveEventIDs(nil) != nil {
		t.Fatal("empty input should stay empty")
	}
}
