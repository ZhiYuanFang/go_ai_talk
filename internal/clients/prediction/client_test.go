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

func TestAlertJSONKeepsJudgedAt(t *testing.T) {
	raw := []byte(`{"level":2,"eventId":11,"code":"progress_high","message":"依据 01-01 12:22","judgedAt":1798777320}`)
	var got Alert
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got.JudgedAt != 1798777320 || got.EventId != 11 || got.Message == "" {
		t.Fatalf("alert=%+v", got)
	}
	missing := []byte(`{"level":1,"eventId":7,"code":"progress_low","message":"依据 12-31 21:05"}`)
	var old Alert
	if err := json.Unmarshal(missing, &old); err != nil {
		t.Fatal(err)
	}
	if old.JudgedAt != 0 || old.EventId != 7 || old.Code != "progress_low" {
		t.Fatalf("old alert=%+v", old)
	}
}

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

func TestDeliverJSONClassifiesFailures(t *testing.T) {
	t.Run("unconfigured", func(t *testing.T) {
		t.Setenv("PYTHON_PREDICTION_URL", "")
		t.Setenv("DEVICE_GATEWAY_INTERNAL_SECRET", "s")
		_, err := DeliverJSON(context.Background(), DeliverNotify{DeviceNo: "baby-a"})
		var callErr *CallError
		if err == nil || !asCallError(err, &callErr) || callErr.Kind != FailKindUnconfigured {
			t.Fatalf("want unconfigured, got %v", err)
		}
	})

	t.Run("timeout", func(t *testing.T) {
		mux := http.NewServeMux()
		mux.HandleFunc("/v1/internal/deliver", func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(300 * time.Millisecond)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ready":true}`))
		})
		srv := httptest.NewServer(mux)
		defer srv.Close()
		t.Setenv("PYTHON_PREDICTION_URL", srv.URL)
		t.Setenv("DEVICE_GATEWAY_INTERNAL_SECRET", "deliver-secret")
		_, err := deliverJSON(context.Background(), DeliverNotify{DeviceNo: "baby-a"}, 50*time.Millisecond)
		var callErr *CallError
		if err == nil || !asCallError(err, &callErr) || callErr.Kind != FailKindUnreachable {
			t.Fatalf("want unreachable, got %v", err)
		}
		if strings.TrimSpace(callErr.Detail) == "" {
			t.Fatal("timeout detail empty")
		}
	})

	t.Run("http 502 detail", func(t *testing.T) {
		mux := http.NewServeMux()
		mux.HandleFunc("/v1/internal/deliver", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadGateway)
			_, _ = w.Write([]byte(`{"detail":"送达失败: boom"}`))
		})
		srv := httptest.NewServer(mux)
		defer srv.Close()
		t.Setenv("PYTHON_PREDICTION_URL", srv.URL)
		t.Setenv("DEVICE_GATEWAY_INTERNAL_SECRET", "deliver-secret")
		_, err := DeliverJSON(context.Background(), DeliverNotify{DeviceNo: "baby-a"})
		var callErr *CallError
		if err == nil || !asCallError(err, &callErr) || callErr.Kind != FailKindHTTP {
			t.Fatalf("want http, got %v", err)
		}
		if callErr.HTTPStatus != http.StatusBadGateway {
			t.Fatalf("status=%d", callErr.HTTPStatus)
		}
		if !strings.Contains(callErr.Detail, "送达失败: boom") {
			t.Fatalf("detail=%q", callErr.Detail)
		}
	})

	t.Run("invalid json", func(t *testing.T) {
		mux := http.NewServeMux()
		mux.HandleFunc("/v1/internal/deliver", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{not-json`))
		})
		srv := httptest.NewServer(mux)
		defer srv.Close()
		t.Setenv("PYTHON_PREDICTION_URL", srv.URL)
		t.Setenv("DEVICE_GATEWAY_INTERNAL_SECRET", "deliver-secret")
		_, err := DeliverJSON(context.Background(), DeliverNotify{DeviceNo: "baby-a"})
		var callErr *CallError
		if err == nil || !asCallError(err, &callErr) || callErr.Kind != FailKindParse {
			t.Fatalf("want parse, got %v", err)
		}
	})
}

func TestInferPrefixPostsCutoffAndKeepsPastNextAt(t *testing.T) {
	var gotPath, gotSecret, gotBody string
	inferCalled := false
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/internal/infer-prefix", func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotSecret = r.Header.Get("X-Device-Gateway-Internal-Secret")
		buf := make([]byte, 1024)
		n, _ := r.Body.Read(buf)
		gotBody = string(buf[:n])
		_ = json.NewEncoder(w).Encode(InferResult{
			Ready: true,
			Events: []EventPredict{{
				EventId: 10,
				NextAt:  1700000000, // 相对现在已过点，前缀契约仍须带回
			}},
		})
	})
	mux.HandleFunc("/v1/internal/infer", func(w http.ResponseWriter, r *http.Request) {
		inferCalled = true
		_ = json.NewEncoder(w).Encode(InferResult{Ready: true, Events: []EventPredict{}})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	t.Setenv("PYTHON_PREDICTION_URL", srv.URL)
	t.Setenv("DEVICE_GATEWAY_INTERNAL_SECRET", "prefix-secret")

	out, err := InferPrefix(context.Background(), InferPrefixReq{
		DeviceNo:        "baby-a",
		BeforeStartTime: 1700003600,
		BeforeHistoryID: 42,
	})
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/v1/internal/infer-prefix" || gotSecret != "prefix-secret" {
		t.Fatalf("path=%s secret=%s", gotPath, gotSecret)
	}
	if !strings.Contains(gotBody, `"deviceNo":"baby-a"`) || !strings.Contains(gotBody, `"beforeStartTime":1700003600`) || !strings.Contains(gotBody, `"beforeHistoryId":42`) {
		t.Fatalf("body=%s", gotBody)
	}
	if inferCalled {
		t.Fatal("prefix stamp must not fall back to live infer")
	}
	if out == nil || len(out.Events) != 1 || out.Events[0].NextAt != 1700000000 {
		t.Fatalf("past nextAt must be kept, got %+v", out)
	}
}

func asCallError(err error, dest **CallError) bool {
	if err == nil {
		return false
	}
	e, ok := err.(*CallError)
	if !ok {
		return false
	}
	*dest = e
	return true
}
