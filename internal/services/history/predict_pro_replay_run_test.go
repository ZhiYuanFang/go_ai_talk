package history

import (
	"context"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	predictionclient "hello/internal/clients/prediction"
	"hello/internal/model/entity"
)

func TestReplayCascadeRewritesLaterRows(t *testing.T) {
	catalog := []entity.Event{{Id: 20, Name: "洗澡", EventType: "one"}}
	rows := []entity.History{
		{Id: 1, DeviceNo: "baby-1", EventId: 20, StartTime: 1700000000},
		{Id: 3, DeviceNo: "baby-1", EventId: 20, StartTime: 1700007200, ProExpectStartTime: ptrI64(1700007000)},
		{Id: 2, DeviceNo: "baby-1", EventId: 20, StartTime: 1700003600},
	}
	written := map[int64]proExpectStamp{}
	var mu sync.Mutex
	restore := stubProReplayDeps(t, catalog, rows, true, true, func(ctx context.Context, req predictionclient.InferPrefixReq) (*predictionclient.InferResult, error) {
		next := req.BeforeStartTime - 100
		return &predictionclient.InferResult{Events: []predictionclient.EventPredict{{EventId: 20, NextAt: next}}}, nil
	}, func(ctx context.Context, deviceNo string, stamp proExpectStamp) error {
		mu.Lock()
		written[stamp.HistoryID] = stamp
		mu.Unlock()
		return nil
	})
	defer restore()

	if err := ReplayProExpectsForDevice(context.Background(), "baby-1"); err != nil {
		t.Fatal(err)
	}
	if written[1].Start != nil {
		t.Fatalf("bucket first must stay empty: %+v", written[1])
	}
	if written[2].Start == nil || *written[2].Start != 1700003500 {
		t.Fatalf("inserted middle row must stamp from prefix: %+v", written[2])
	}
	if written[3].Start == nil || *written[3].Start != 1700007100 {
		t.Fatalf("later row must be restamped: %+v", written[3])
	}
}

func TestScheduleProExpectReplayDoesNotBlock(t *testing.T) {
	started := make(chan struct{})
	restore := stubProReplayDeps(t, nil, nil, true, true, func(ctx context.Context, req predictionclient.InferPrefixReq) (*predictionclient.InferResult, error) {
		return &predictionclient.InferResult{}, nil
	}, func(ctx context.Context, deviceNo string, stamp proExpectStamp) error {
		return nil
	})
	defer restore()
	proExpectLoadCatalog = func(ctx context.Context) ([]entity.Event, error) {
		close(started)
		time.Sleep(300 * time.Millisecond)
		return nil, nil
	}
	begin := time.Now()
	ScheduleProExpectReplay("baby-1")
	if time.Since(begin) > 150*time.Millisecond {
		t.Fatal("schedule must return before replay finishes")
	}
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("replay did not start")
	}
}

func TestReplayFailureClearsProExpectWithoutBasicFill(t *testing.T) {
	basic := int64(1700000100)
	rows := []entity.History{{
		Id: 9, DeviceNo: "baby-1", EventId: 20, StartTime: 1700003600,
		ExpectStartTime: &basic, ProExpectStartTime: ptrI64(1700000200),
	}}
	cleared := false
	restore := stubProReplayDeps(t, []entity.Event{{Id: 20, EventType: "one"}}, rows, true, true,
		func(ctx context.Context, req predictionclient.InferPrefixReq) (*predictionclient.InferResult, error) {
			return nil, context.DeadlineExceeded
		},
		func(ctx context.Context, deviceNo string, stamp proExpectStamp) error {
			if stamp.HistoryID == 9 && stamp.Start == nil {
				cleared = true
			}
			if stamp.Start != nil && *stamp.Start == basic {
				t.Fatal("must not copy basic expect into pro column")
			}
			return nil
		})
	defer restore()
	_ = ReplayProExpectsForDevice(context.Background(), "baby-1")
	if !cleared {
		t.Fatal("infer failure must clear pro stamp")
	}
}

func TestReplayUntrainedLeavesProEmpty(t *testing.T) {
	basic := int64(1700000100)
	rows := []entity.History{{
		Id: 9, DeviceNo: "baby-1", EventId: 20, StartTime: 1700003600,
		ExpectStartTime: &basic, ProExpectStartTime: ptrI64(1700000200),
	}}
	cleared := false
	restore := stubProReplayDeps(t, []entity.Event{{Id: 20, EventType: "one"}}, rows, true, false,
		func(ctx context.Context, req predictionclient.InferPrefixReq) (*predictionclient.InferResult, error) {
			t.Fatal("untrained must not infer")
			return nil, nil
		},
		func(ctx context.Context, deviceNo string, stamp proExpectStamp) error {
			if stamp.Start != nil && *stamp.Start == basic {
				t.Fatal("must not copy basic expect into pro column")
			}
			if stamp.HistoryID == 9 && stamp.Start == nil {
				cleared = true
			}
			return nil
		})
	defer restore()
	if err := ReplayProExpectsForDevice(context.Background(), "baby-1"); err != nil {
		t.Fatal(err)
	}
	if !cleared {
		t.Fatal("untrained model must leave pro stamp empty")
	}
}

func TestReplaySourceDoesNotTrainOrWriteDisplay(t *testing.T) {
	raw, err := os.ReadFile("predict_pro_replay_run.go")
	if err != nil {
		t.Fatal(err)
	}
	src := string(raw)
	for _, ban := range []string{"NotifyDeliver", "Train(", "mutation=rebuild", "StartPredictProWriteback", "predict:pro"} {
		if strings.Contains(src, ban) {
			t.Fatalf("replay must not %s", ban)
		}
	}
	live, err := os.ReadFile("live_activity_refresh.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(live), "ScheduleProExpectReplay") || !strings.Contains(string(live), "NotifyPredictProWriteback") {
		t.Fatal("CUD must still write back display and schedule replay")
	}
	snap, err := os.ReadFile("../../controller/voice/device_predict_rail_controller.go")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(snap), "ScheduleProExpectReplay") || strings.Contains(string(snap), "InferPrefix") {
		t.Fatal("snapshot GET must stay read-only")
	}
}

func ptrI64(v int64) *int64 { return &v }

func stubProReplayDeps(
	t *testing.T,
	catalog []entity.Event,
	rows []entity.History,
	bound bool,
	trained bool,
	infer func(context.Context, predictionclient.InferPrefixReq) (*predictionclient.InferResult, error),
	write func(context.Context, string, proExpectStamp) error,
) func() {
	t.Helper()
	prevInfer, prevStatus := proExpectReplayInfer, proExpectReplayStatus
	prevBind, prevCat, prevRows, prevWrite := proExpectHasBinding, proExpectLoadCatalog, proExpectLoadRows, proExpectWriteStamp
	proExpectHasBinding = func(ctx context.Context, deviceNo string) bool { return bound }
	proExpectReplayStatus = func(ctx context.Context, deviceNo string) (*predictionclient.StatusResult, error) {
		return &predictionclient.StatusResult{Trained: trained}, nil
	}
	proExpectLoadCatalog = func(ctx context.Context) ([]entity.Event, error) { return catalog, nil }
	proExpectLoadRows = func(ctx context.Context, deviceNo string) ([]entity.History, error) { return rows, nil }
	proExpectReplayInfer = infer
	proExpectWriteStamp = write
	return func() {
		proExpectReplayInfer, proExpectReplayStatus = prevInfer, prevStatus
		proExpectHasBinding, proExpectLoadCatalog, proExpectLoadRows, proExpectWriteStamp = prevBind, prevCat, prevRows, prevWrite
	}
}
