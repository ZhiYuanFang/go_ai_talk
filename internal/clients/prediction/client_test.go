package prediction

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestStatusDistinguishesTrainedUntrainedUnreachable(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/internal/status", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("status 须 GET，got %s", r.Method)
		}
		if r.URL.Path != "/v1/internal/status" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		if got := r.Header.Get("X-Device-Gateway-Internal-Secret"); got != "status-secret" {
			t.Errorf("missing secret, got %q", got)
		}
		dn := r.URL.Query().Get("deviceNo")
		switch dn {
		case "trained-baby":
			_ = json.NewEncoder(w).Encode(StatusResult{Trained: true, Version: 3, TrainedAt: 11})
		case "empty-baby":
			_ = json.NewEncoder(w).Encode(StatusResult{Trained: false, Reason: "no_model"})
		default:
			http.Error(w, "unknown", http.StatusBadRequest)
		}
	})
	mux.HandleFunc("/v1/internal/train", func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("Status 不得调用 train")
		http.Error(w, "no", http.StatusInternalServerError)
	})
	mux.HandleFunc("/v1/internal/infer", func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("Status 不得调用 infer")
		http.Error(w, "no", http.StatusInternalServerError)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	t.Setenv("PYTHON_PREDICTION_URL", srv.URL)
	t.Setenv("DEVICE_GATEWAY_INTERNAL_SECRET", "status-secret")

	trained, err := Status(context.Background(), "trained-baby")
	if err != nil {
		t.Fatalf("trained: %v", err)
	}
	if trained == nil || !trained.Trained {
		t.Fatalf("want trained=true, got %+v", trained)
	}

	empty, err := Status(context.Background(), "empty-baby")
	if err != nil {
		t.Fatalf("empty: %v", err)
	}
	if empty == nil || empty.Trained || empty.Reason != "no_model" {
		t.Fatalf("want untrained no_model, got %+v", empty)
	}

	t.Setenv("PYTHON_PREDICTION_URL", "http://127.0.0.1:1")
	if _, err := Status(context.Background(), "trained-baby"); err == nil {
		t.Fatal("unreachable prediction 须返回错误")
	}
}

func TestNotifyDeliverPostsInternalDeliver(t *testing.T) {
	var gotPath, gotSecret, gotBody string
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/internal/deliver", func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotSecret = r.Header.Get("X-Device-Gateway-Internal-Secret")
		buf := make([]byte, 1024)
		n, _ := r.Body.Read(buf)
		gotBody = string(buf[:n])
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	t.Setenv("PYTHON_PREDICTION_URL", srv.URL)
	t.Setenv("DEVICE_GATEWAY_INTERNAL_SECRET", "deliver-secret")
	if err := NotifyDeliver(context.Background(), DeliverNotify{
		DeviceNo:              "baby-a",
		Mutation:              "create",
		CreatedNonAppointment: true,
		WxID:                  9,
	}); err != nil {
		t.Fatal(err)
	}
	if gotPath != "/v1/internal/deliver" || gotSecret != "deliver-secret" {
		t.Fatalf("path=%s secret=%s", gotPath, gotSecret)
	}
	if !strings.Contains(gotBody, `"mutation":"create"`) || !strings.Contains(gotBody, `"wxId":9`) {
		t.Fatalf("body=%s", gotBody)
	}
}

func TestNotifyDeliverAsyncDoesNotBlockCaller(t *testing.T) {
	started := make(chan struct{})
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/internal/deliver", func(w http.ResponseWriter, r *http.Request) {
		close(started)
		time.Sleep(400 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	t.Setenv("PYTHON_PREDICTION_URL", srv.URL)
	t.Setenv("DEVICE_GATEWAY_INTERNAL_SECRET", "deliver-secret")
	begin := time.Now()
	NotifyDeliverAsync(DeliverNotify{DeviceNo: "baby-a", Mutation: "ensure"})
	if time.Since(begin) > 200*time.Millisecond {
		t.Fatal("NotifyDeliverAsync 不得阻塞调用方")
	}
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("异步通知未发出")
	}
}
