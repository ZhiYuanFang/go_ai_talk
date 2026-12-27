package device

import "testing"

func TestMergeBabyWxIDsKeepsMemberWhoseFocusIsElsewhere(t *testing.T) {
	// 成员边含 wx=11，即使该账号焦点不在本宝宝（不在 focus 列表）也须出现。
	got := mergeBabyWxIDs([]int64{11, 22}, []int64{22, 33})
	if len(got) != 3 || got[0] != 11 || got[1] != 22 || got[2] != 33 {
		t.Fatalf("want [11 22 33], got %v", got)
	}
}

func TestTruncateBabyWxIDs(t *testing.T) {
	ids := make([]int64, 0, 65)
	for i := int64(1); i <= 65; i++ {
		ids = append(ids, i)
	}
	out, truncated := truncateBabyWxIDs(ids, 64)
	if !truncated || len(out) != 64 || out[0] != 1 || out[63] != 64 {
		t.Fatalf("truncate failed truncated=%v len=%d", truncated, len(out))
	}
	out, truncated = truncateBabyWxIDs([]int64{1, 2}, 64)
	if truncated || len(out) != 2 {
		t.Fatalf("no truncate expected, got truncated=%v len=%d", truncated, len(out))
	}
}
