package history

import (
	"context"
	"encoding/json"
	"sort"
	"strings"

	"hello/internal/dao"
	"hello/internal/model/entity"
	"hello/internal/platform/cachekit"

	"github.com/gogf/gf/v2/os/glog"
)

const predictMlHistoryWindowCap = 1000

var predictMlHistoryCache = cachekit.Default()

func appointmentEventIDSet(ctx context.Context) (map[int64]struct{}, error) {
	events, err := ListEventOptions(ctx)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]struct{})
	for _, ev := range events {
		if ev.IsAppointment == 1 && ev.Id > 0 {
			out[ev.Id] = struct{}{}
		}
	}
	return out, nil
}

func loadDeviceHistoryFromMySQL(ctx context.Context, deviceNo string) ([]entity.History, error) {
	rows, err := dao.History.Ctx(ctx).
		Fields(historyListSelectFields()...).
		Where(dao.History.Columns().DeviceNo, deviceNo).
		All()
	if err != nil {
		return nil, err
	}
	items := make([]entity.History, 0, len(rows))
	for _, row := range rows {
		items = append(items, historyRowToEntity(row))
	}
	return items, nil
}

func selectMlHistoryWindow(items []entity.History, appt map[int64]struct{}) []entity.History {
	out := make([]entity.History, 0, len(items))
	for _, item := range items {
		if item.Id <= 0 || item.EventId <= 0 || item.StartTime <= 0 {
			continue
		}
		if _, skip := appt[item.EventId]; skip {
			continue
		}
		out = append(out, item)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].StartTime != out[j].StartTime {
			return out[i].StartTime > out[j].StartTime
		}
		return out[i].Id > out[j].Id
	})
	if len(out) > predictMlHistoryWindowCap {
		out = out[:predictMlHistoryWindowCap]
	}
	return out
}

func getPredictMlHistoryWindow(ctx context.Context, deviceNo string) ([]entity.History, bool, error) {
	key, err := cachekit.PredictMlHistoryKey(deviceNo)
	if err != nil {
		return nil, false, err
	}
	raw, ok, err := predictMlHistoryCache.Get(ctx, key)
	if err != nil || !ok {
		return nil, false, err
	}
	out := make([]entity.History, 0)
	if uErr := json.Unmarshal([]byte(raw), &out); uErr != nil {
		return nil, false, uErr
	}
	return out, true, nil
}

func setPredictMlHistoryWindow(ctx context.Context, deviceNo string, items []entity.History) error {
	key, err := cachekit.PredictMlHistoryKey(deviceNo)
	if err != nil {
		return err
	}
	if items == nil {
		items = []entity.History{}
	}
	body, err := json.Marshal(items)
	if err != nil {
		return err
	}
	return predictMlHistoryCache.Set(ctx, key, string(body))
}

// WarmupPredictMlHistoryWindow 从 MySQL 重建该宝宝 ML 窗并写入无 TTL Redis。
func WarmupPredictMlHistoryWindow(ctx context.Context, deviceNo string) error {
	deviceNo = strings.TrimSpace(deviceNo)
	if deviceNo == "" {
		return nil
	}
	appt, err := appointmentEventIDSet(ctx)
	if err != nil {
		return err
	}
	items, err := loadDeviceHistoryFromMySQL(ctx, deviceNo)
	if err != nil {
		return err
	}
	return setPredictMlHistoryWindow(ctx, deviceNo, selectMlHistoryWindow(items, appt))
}

// EnsurePredictMlHistoryWindow 窗 miss 时回源重建；已存在则不动。
func EnsurePredictMlHistoryWindow(ctx context.Context, deviceNo string) error {
	deviceNo = strings.TrimSpace(deviceNo)
	if deviceNo == "" {
		return nil
	}
	_, ok, err := getPredictMlHistoryWindow(ctx, deviceNo)
	if err != nil {
		glog.Warningf(ctx, "[history] ml window read failed deviceNoLen=%d err=%v", len(deviceNo), err)
	}
	if ok {
		return nil
	}
	return WarmupPredictMlHistoryWindow(ctx, deviceNo)
}

// DeletePredictMlHistoryWindow 立刻删除该宝宝 ML 窗。
func DeletePredictMlHistoryWindow(ctx context.Context, deviceNo string) {
	deviceNo = strings.TrimSpace(deviceNo)
	if deviceNo == "" {
		return
	}
	key, err := cachekit.PredictMlHistoryKey(deviceNo)
	if err != nil || key == "" {
		return
	}
	if err := predictMlHistoryCache.Del(ctx, key); err != nil {
		glog.Warningf(ctx, "[history] del ml window failed deviceNoLen=%d err=%v", len(deviceNo), err)
	}
}

func patchPredictMlHistoryWindow(ctx context.Context, deviceNo string, items []entity.History) {
	appt, err := appointmentEventIDSet(ctx)
	if err != nil {
		glog.Warningf(ctx, "[history] ml window catalog failed deviceNoLen=%d err=%v", len(deviceNo), err)
		_ = WarmupPredictMlHistoryWindow(ctx, deviceNo)
		return
	}
	if err := setPredictMlHistoryWindow(ctx, deviceNo, selectMlHistoryWindow(items, appt)); err != nil {
		glog.Warningf(ctx, "[history] ml window patch failed deviceNoLen=%d err=%v", len(deviceNo), err)
		_ = WarmupPredictMlHistoryWindow(ctx, deviceNo)
	}
}

// MaintainPredictMlHistoryOnCreate 非预约新增：窗 miss 则重建，否则插入并裁到 1000。
func MaintainPredictMlHistoryOnCreate(ctx context.Context, item entity.History) {
	deviceNo := strings.TrimSpace(item.DeviceNo)
	if deviceNo == "" {
		return
	}
	if historyEventIsAppointment(ctx, item.EventId) {
		return
	}
	items, ok, err := getPredictMlHistoryWindow(ctx, deviceNo)
	if err != nil || !ok {
		_ = WarmupPredictMlHistoryWindow(ctx, deviceNo)
		return
	}
	replaced := false
	for i := range items {
		if items[i].Id == item.Id {
			items[i] = item
			replaced = true
			break
		}
	}
	if !replaced {
		items = append(items, item)
	}
	patchPredictMlHistoryWindow(ctx, deviceNo, items)
}

// MaintainPredictMlHistoryOnUpdate 修改：窗 miss 则重建，否则替换对应行。
func MaintainPredictMlHistoryOnUpdate(ctx context.Context, item entity.History) {
	deviceNo := strings.TrimSpace(item.DeviceNo)
	if deviceNo == "" || item.Id <= 0 {
		return
	}
	items, ok, err := getPredictMlHistoryWindow(ctx, deviceNo)
	if err != nil || !ok {
		_ = WarmupPredictMlHistoryWindow(ctx, deviceNo)
		return
	}
	if historyEventIsAppointment(ctx, item.EventId) {
		next := make([]entity.History, 0, len(items))
		for _, row := range items {
			if row.Id != item.Id {
				next = append(next, row)
			}
		}
		if len(next) < predictMlHistoryWindowCap {
			_ = WarmupPredictMlHistoryWindow(ctx, deviceNo)
			return
		}
		patchPredictMlHistoryWindow(ctx, deviceNo, next)
		return
	}
	found := false
	for i := range items {
		if items[i].Id == item.Id {
			items[i] = item
			found = true
			break
		}
	}
	if !found {
		items = append(items, item)
	}
	patchPredictMlHistoryWindow(ctx, deviceNo, items)
}

// MaintainPredictMlHistoryOnDelete 删除：窗 miss 则重建；不足 1000 且库中仍有更早非预约则回源补齐。
func MaintainPredictMlHistoryOnDelete(ctx context.Context, deviceNo string, id int64) {
	deviceNo = strings.TrimSpace(deviceNo)
	if deviceNo == "" || id <= 0 {
		return
	}
	items, ok, err := getPredictMlHistoryWindow(ctx, deviceNo)
	if err != nil || !ok {
		_ = WarmupPredictMlHistoryWindow(ctx, deviceNo)
		return
	}
	next := make([]entity.History, 0, len(items))
	for _, row := range items {
		if row.Id != id {
			next = append(next, row)
		}
	}
	if len(next) < predictMlHistoryWindowCap {
		_ = WarmupPredictMlHistoryWindow(ctx, deviceNo)
		return
	}
	patchPredictMlHistoryWindow(ctx, deviceNo, next)
}
