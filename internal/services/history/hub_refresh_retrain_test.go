package history

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	voiceclient "hello/internal/clients/voice"
)

func withHubRefreshHooks(t *testing.T, bound bool, warmupErr, notifyErr error, warmupDelay, notifyDelay time.Duration) (*atomic.Int32, *atomic.Int32, *atomic.Value) {
	t.Helper()
	prevBind := hubRefreshHasProBinding
	prevWarm := hubRefreshWarmupMLWindow
	prevNotify := hubRefreshNotifyWriteback
	var warmupN, notifyN atomic.Int32
	var lastMut atomic.Value
	hubRefreshHasProBinding = func(context.Context, string) bool { return bound }
	hubRefreshWarmupMLWindow = func(context.Context, string) error {
		warmupN.Add(1)
		if warmupDelay > 0 {
			time.Sleep(warmupDelay)
		}
		return warmupErr
	}
	hubRefreshNotifyWriteback = func(_ context.Context, n voiceclient.PredictProWritebackNotify) error {
		notifyN.Add(1)
		lastMut.Store(n.Mutation)
		if notifyDelay > 0 {
			time.Sleep(notifyDelay)
		}
		return notifyErr
	}
	t.Cleanup(func() {
		hubRefreshHasProBinding = prevBind
		hubRefreshWarmupMLWindow = prevWarm
		hubRefreshNotifyWriteback = prevNotify
	})
	return &warmupN, &notifyN, &lastMut
}

func waitHubRefreshRetrain(t *testing.T, notifyN *atomic.Int32, want int32) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if notifyN.Load() == want {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("notify count=%d want=%d", notifyN.Load(), want)
}

func TestHubRefreshRetrainBoundNotifiesRebuild(t *testing.T) {
	warmupN, notifyN, lastMut := withHubRefreshHooks(t, true, nil, nil, 0, 0)
	ScheduleHubHistoryRefreshRetrain("DEVHUB1")
	waitHubRefreshRetrain(t, notifyN, 1)
	if warmupN.Load() != 1 {
		t.Fatalf("warmup=%d", warmupN.Load())
	}
	if got, _ := lastMut.Load().(string); got != "rebuild" {
		t.Fatalf("mutation=%v", lastMut.Load())
	}
}

func TestHubRefreshRetrainUnboundSkips(t *testing.T) {
	warmupN, notifyN, _ := withHubRefreshHooks(t, false, nil, nil, 0, 0)
	ScheduleHubHistoryRefreshRetrain("DEVHUB2")
	time.Sleep(50 * time.Millisecond)
	if warmupN.Load() != 0 || notifyN.Load() != 0 {
		t.Fatalf("unbound warmup=%d notify=%d", warmupN.Load(), notifyN.Load())
	}
}

func TestHubRefreshRetrainScheduleDoesNotWait(t *testing.T) {
	_, notifyN, _ := withHubRefreshHooks(t, true, nil, nil, 200*time.Millisecond, 200*time.Millisecond)
	start := time.Now()
	ScheduleHubHistoryRefreshRetrain("DEVHUB3")
	if time.Since(start) > 80*time.Millisecond {
		t.Fatal("schedule waited for warmup/writeback")
	}
	waitHubRefreshRetrain(t, notifyN, 1)
}

func TestHubRefreshRetrainNotifyFailureDoesNotPanic(t *testing.T) {
	_, notifyN, _ := withHubRefreshHooks(t, true, errors.New("warmup down"), errors.New("voice down"), 0, 0)
	runHubHistoryRefreshRetrain("DEVHUB4")
	if notifyN.Load() != 1 {
		t.Fatalf("notify=%d", notifyN.Load())
	}
}

func TestHubRefreshRetrainEmptyDeviceNoSkips(t *testing.T) {
	_, notifyN, _ := withHubRefreshHooks(t, true, nil, nil, 0, 0)
	ScheduleHubHistoryRefreshRetrain("  ")
	time.Sleep(30 * time.Millisecond)
	if notifyN.Load() != 0 {
		t.Fatal("empty device notified")
	}
}

func TestHubRefreshRetrainConcurrentSchedule(t *testing.T) {
	_, notifyN, _ := withHubRefreshHooks(t, true, nil, nil, 0, 0)
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ScheduleHubHistoryRefreshRetrain("DEVHUB5")
		}()
	}
	wg.Wait()
	waitHubRefreshRetrain(t, notifyN, 3)
}
