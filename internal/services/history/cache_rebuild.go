package history

import (
	"context"
	"strings"

	"hello/internal/model/entity"

	"github.com/gogf/gf/v2/os/glog"
)

// HistoryRebuildTruthy 解析 rebuild 查询：1/true/yes（大小写不敏感）为真。
func HistoryRebuildTruthy(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true", "yes":
		return true
	default:
		return false
	}
}

// loadHistoryItemsForList 列表切页前取全量：rebuild 时直查 MySQL 并重建缓存，否则 cache-first。
func loadHistoryItemsForList(ctx context.Context, deviceNo string, rebuild bool) ([]entity.History, error) {
	if rebuild {
		return rebuildHistoryReadModelFromDB(ctx, deviceNo)
	}
	return ListDeviceHistory(ctx, deviceNo)
}

// RebuildHistoryCacheByDevice 按设备用 MySQL 全量重建历史读模型缓存。
func RebuildHistoryCacheByDevice(ctx context.Context, deviceNo string) error {
	_, err := rebuildHistoryReadModelFromDB(ctx, deviceNo)
	return err
}

// rebuildHistoryReadModelFromDB 直查 MySQL 全量历史并写入 list/latest。
// MySQL 失败返回错误；Redis 写入失败记 warning、尽量删 stale 键，仍返回本次库结果。
func rebuildHistoryReadModelFromDB(ctx context.Context, deviceNo string) ([]entity.History, error) {
	deviceNo = strings.TrimSpace(deviceNo)
	if deviceNo == "" {
		return []entity.History{}, nil
	}
	items, err := queryDeviceHistoryFromDB(ctx, deviceNo)
	if err != nil {
		return nil, err
	}
	writeHistoryReadModelAfterRebuild(ctx, deviceNo, items)
	return items, nil
}

func writeHistoryReadModelAfterRebuild(ctx context.Context, deviceNo string, items []entity.History) {
	if err := historyCache.setHistoryList(ctx, deviceNo, items); err != nil {
		glog.Warningf(ctx, "history cache rebuild list failed: deviceNo=%s err=%v", deviceNo, err)
		historyCache.delHistoryListKeyBestEffort(ctx, deviceNo)
		historyCache.delHistoryLatestKeyBestEffort(ctx, deviceNo)
		return
	}
	if len(items) > 0 {
		if err := historyCache.setLatestHistory(ctx, deviceNo, items[0]); err != nil {
			glog.Warningf(ctx, "history cache rebuild latest failed: deviceNo=%s err=%v", deviceNo, err)
			historyCache.delHistoryLatestKeyBestEffort(ctx, deviceNo)
		}
		return
	}
	historyCache.delHistoryLatestKeyBestEffort(ctx, deviceNo)
}

// RebuildHistoryMetaCache 重建历史相关元数据缓存（事件选项与生日）。
func RebuildHistoryMetaCache(ctx context.Context) error {
	items, err := ListEventOptions(ctx)
	if err != nil {
		return err
	}
	return historyCache.setEventOptions(ctx, items)
}

// RebuildBirthdayCacheByDevice 按设备重建生日画像缓存。
func RebuildBirthdayCacheByDevice(ctx context.Context, deviceNo string) error {
	babyName, birthday, sex, err := GetDeviceBirthday(ctx, deviceNo)
	if err != nil {
		return err
	}
	return historyCache.setBirthday(ctx, strings.TrimSpace(deviceNo), babyName, birthday, sex)
}
