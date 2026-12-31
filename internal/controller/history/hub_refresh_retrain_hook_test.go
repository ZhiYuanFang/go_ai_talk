package historyctrl

import (
	"os"
	"strings"
	"testing"
)

func TestAdminListRebuildSchedulesRetrainV2DoesNot(t *testing.T) {
	admin, err := os.ReadFile("history_admin.go")
	if err != nil {
		t.Fatal(err)
	}
	v2, err := os.ReadFile("device_history.go")
	if err != nil {
		t.Fatal(err)
	}
	adminSrc := string(admin)
	if !strings.Contains(adminSrc, "ScheduleHubHistoryRefreshRetrain") {
		t.Fatal("admin list rebuild must schedule hub refresh retrain")
	}
	if !strings.Contains(adminSrc, "if rebuild {") {
		t.Fatal("admin list must gate retrain on rebuild")
	}
	if strings.Contains(string(v2), "ScheduleHubHistoryRefreshRetrain") {
		t.Fatal("v2 list must not schedule hub refresh retrain")
	}
}
