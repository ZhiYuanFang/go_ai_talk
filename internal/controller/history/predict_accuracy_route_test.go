package historyctrl

import (
	"os"
	"strings"
	"testing"
)

func TestAppAndAdminAccuracyRoutesDeclared(t *testing.T) {
	appAPI, err := os.ReadFile("../../../api/v1/device_history_http.go")
	if err != nil {
		t.Fatal(err)
	}
	adminAPI, err := os.ReadFile("../../../api/v1/device_admin_history_http.go")
	if err != nil {
		t.Fatal(err)
	}
	appSrc := string(appAPI)
	if !strings.Contains(appSrc, `path:"/device/history/api/predict-accuracy"`) {
		t.Fatal("missing App predict-accuracy overview route")
	}
	if !strings.Contains(appSrc, `path:"/device/history/api/predict-accuracy/day"`) {
		t.Fatal("missing App predict-accuracy day route")
	}
	adminSrc := string(adminAPI)
	if !strings.Contains(adminSrc, `Rail`) || !strings.Contains(adminSrc, "basic|pro") {
		t.Fatal("admin accuracy requests must accept rail=basic|pro")
	}
	html, err := os.ReadFile("../../../resource/public/history.html")
	if err != nil {
		t.Fatal(err)
	}
	page := string(html)
	if !strings.Contains(page, "rail=' + encodeURIComponent(cfg.rail)") && !strings.Contains(page, "&rail=") {
		t.Fatal("hub page must request rail")
	}
	if !strings.Contains(page, "rail: 'basic'") || !strings.Contains(page, "rail: 'pro'") {
		t.Fatal("hub page must load both basic and pro rails")
	}
	if strings.Contains(page, "30 分钟命中率") {
		t.Fatal("hub accuracy copy must not describe 30-minute hit rate")
	}
}
