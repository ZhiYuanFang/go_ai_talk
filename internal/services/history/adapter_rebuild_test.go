package history

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"hello/internal/services/contracts"
)

func TestHistoryRemoteListHistoryPageV2PassesRebuild(t *testing.T) {
	var gotRebuild string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotRebuild = r.URL.Query().Get("rebuild")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"code": 0,
			"data": map[string]any{
				"list":     []any{},
				"total":    0,
				"page":     1,
				"pageSize": 20,
			},
		})
	}))
	t.Cleanup(srv.Close)

	client := &historyRemoteClient{
		historyBase: srv.URL,
		targets:     contracts.ResolveHTTPTargets(),
		client:      &http.Client{Timeout: 5 * time.Second},
	}
	if _, err := client.ListHistoryPageV2(context.Background(), "DEV1", 1, 20, 0, 0, 0, true); err != nil {
		t.Fatal(err)
	}
	if gotRebuild != "1" {
		t.Fatalf("rebuild query=%q", gotRebuild)
	}

	gotRebuild = "unset"
	if _, err := client.ListHistoryPageV2(context.Background(), "DEV1", 1, 20, 0, 0, 0, false); err != nil {
		t.Fatal(err)
	}
	if gotRebuild != "" {
		t.Fatalf("unrebuilt request should omit rebuild, got=%q", gotRebuild)
	}
}
