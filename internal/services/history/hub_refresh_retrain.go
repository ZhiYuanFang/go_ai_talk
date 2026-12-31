package history

import (
	"context"
	"strings"
	"time"

	voiceclient "hello/internal/clients/voice"

	"github.com/gogf/gf/v2/os/glog"
)

// 可替换钩子供单测注入，生产走默认契约。
var (
	hubRefreshHasProBinding   = voiceclient.DeviceHasActivePredictProBinding
	hubRefreshWarmupMLWindow  = WarmupPredictMlHistoryWindow
	hubRefreshNotifyWriteback = voiceclient.NotifyPredictProWriteback
)

// ScheduleHubHistoryRefreshRetrain Hub 历史刷新成功后异步重训。
//
// 业务：仅 admin list rebuild 调用。先查有效 Pro 绑定，再按 MySQL 预热 ML 窗，再通知 voice `mutation=rebuild` 写回。
// 无绑定、warmup 或通知失败都不影响已经返回的历史列表。列表 HTTP MUST NOT 等待本函数完成。
func ScheduleHubHistoryRefreshRetrain(deviceNo string) {
	dn := strings.TrimSpace(deviceNo)
	if dn == "" {
		return
	}
	go runHubHistoryRefreshRetrain(dn)
}

func runHubHistoryRefreshRetrain(deviceNo string) {
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	if !hubRefreshHasProBinding(ctx, deviceNo) {
		return
	}
	if err := hubRefreshWarmupMLWindow(ctx, deviceNo); err != nil {
		glog.Warningf(ctx, "[history] hub refresh ml window warmup failed deviceNoLen=%d err=%v", len(deviceNo), err)
	}
	if err := hubRefreshNotifyWriteback(ctx, voiceclient.PredictProWritebackNotify{
		DeviceNo: deviceNo,
		Mutation: "rebuild",
	}); err != nil {
		glog.Warningf(ctx, "[history] hub refresh pro writeback notify failed deviceNoLen=%d err=%v", len(deviceNo), err)
	}
}
