package history

import (
	"context"
	"strings"
	"sync"
	"time"

	predictionclient "hello/internal/clients/prediction"
	voiceclient "hello/internal/clients/voice"
	"hello/internal/dao"
	"hello/internal/model/entity"

	"github.com/gogf/gf/v2/os/glog"
)

var (
	proExpectReplayMu     sync.Map
	proExpectReplayInfer  = predictionclient.InferPrefix
	proExpectReplayStatus = predictionclient.Status
	proExpectHasBinding   = voiceclient.DeviceHasActivePredictProBinding
	proExpectLoadCatalog  = ListEventOptions
	proExpectLoadRows     = loadDeviceHistoryFromMySQL
	proExpectWriteStamp   = persistProExpectStamp
)

func deviceReplayLock(deviceNo string) *sync.Mutex {
	v, _ := proExpectReplayMu.LoadOrStore(deviceNo, &sync.Mutex{})
	return v.(*sync.Mutex)
}

// ScheduleProExpectReplay CUD 成功后异步按时间轴重放 Pro 戳；调用方不得等待。
func ScheduleProExpectReplay(deviceNo string) {
	dn := strings.TrimSpace(deviceNo)
	if dn == "" {
		return
	}
	go func() {
		bg, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		if err := ReplayProExpectsForDevice(bg, dn); err != nil {
			glog.Warningf(bg, "[history] pro expect replay failed deviceNoLen=%d err=%v", len(dn), err)
		}
	}()
}

// ReplayProExpectsForDevice 用当前模型与前缀窗重写该宝宝非预约桶的 Pro 戳。
func ReplayProExpectsForDevice(ctx context.Context, deviceNo string) error {
	dn := strings.TrimSpace(deviceNo)
	if dn == "" {
		return nil
	}
	mu := deviceReplayLock(dn)
	mu.Lock()
	defer mu.Unlock()

	if !proExpectHasBinding(ctx, dn) {
		return nil
	}
	st, err := proExpectReplayStatus(ctx, dn)
	if err != nil || st == nil || !st.Trained {
		return clearDeviceProExpects(ctx, dn)
	}
	catalog, err := proExpectLoadCatalog(ctx)
	if err != nil {
		return err
	}
	rows, err := proExpectLoadRows(ctx, dn)
	if err != nil {
		return err
	}
	stamps, err := planProExpectReplay(rows, catalog, func(beforeStartTime, beforeHistoryID int64) (*predictionclient.InferResult, error) {
		return proExpectReplayInfer(ctx, predictionclient.InferPrefixReq{
			DeviceNo:        dn,
			BeforeStartTime: beforeStartTime,
			BeforeHistoryID: beforeHistoryID,
		})
	})
	if err != nil {
		_ = clearDeviceProExpects(ctx, dn)
		return err
	}
	for _, stamp := range stamps {
		if err := proExpectWriteStamp(ctx, dn, stamp); err != nil {
			glog.Warningf(ctx, "[history] pro expect persist failed id=%d err=%v", stamp.HistoryID, err)
		}
	}
	return nil
}

func persistProExpectStamp(ctx context.Context, deviceNo string, stamp proExpectStamp) error {
	if stamp.HistoryID <= 0 {
		return nil
	}
	_, err := dao.History.Ctx(ctx).
		Where(dao.History.Columns().Id, stamp.HistoryID).
		Where(dao.History.Columns().DeviceNo, deviceNo).
		Data(historyProExpectPatchData(stamp.Start, stamp.End, stamp.Amount)).
		Update()
	if err != nil {
		return err
	}
	full, gErr := GetDeviceHistoryByID(ctx, stamp.HistoryID, deviceNo)
	if gErr != nil {
		return nil
	}
	historyCache.patchHistoryOnUpdate(ctx, full)
	publishHistoryChange(ctx, deviceNo, "update", historyToNotifyPayload(ctx, full))
	return nil
}

func clearDeviceProExpects(ctx context.Context, deviceNo string) error {
	rows, err := proExpectLoadRows(ctx, deviceNo)
	if err != nil {
		return err
	}
	empty := proExpectStamp{}
	for _, row := range rows {
		if row.ProExpectStartTime == nil && row.ProExpectEndTime == nil && row.ProExpectAmount == nil {
			continue
		}
		empty.HistoryID = row.Id
		if err := proExpectWriteStamp(ctx, deviceNo, empty); err != nil {
			glog.Warningf(ctx, "[history] pro expect clear failed id=%d err=%v", row.Id, err)
		}
	}
	return nil
}

func stampEqualsRow(row entity.History, stamp proExpectStamp) bool {
	return ptrInt64Equal(row.ProExpectStartTime, stamp.Start) &&
		ptrInt64Equal(row.ProExpectEndTime, stamp.End) &&
		ptrFloat64Equal(row.ProExpectAmount, stamp.Amount)
}

func ptrInt64Equal(a, b *int64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func ptrFloat64Equal(a, b *float64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}
