package cash

import (
	"context"
	"strings"
	"time"

	historyclient "hello/internal/clients/history"
	voiceclient "hello/internal/clients/voice"

	"github.com/gogf/gf/v2/os/glog"
)

// ensurePredictProModelAfterUnlock 开通成功后异步预热 ML 窗再通知 voice 写回；HTTP 立即返回。失败只打日志，不回滚权益。
func ensurePredictProModelAfterUnlock(ctx context.Context, deviceNo string) {
	_ = ctx
	deviceNo = strings.TrimSpace(deviceNo)
	if deviceNo == "" {
		return
	}
	go func() {
		bg, cancel := context.WithTimeout(context.Background(), 120*time.Second)
		defer cancel()
		if err := historyclient.WarmupPredictMlHistoryWindow(bg, deviceNo); err != nil {
			glog.Warningf(bg, "[cash] ml window warmup failed deviceNoLen=%d err=%v", len(deviceNo), err)
		}
		if err := voiceclient.NotifyPredictProEnsure(bg, deviceNo); err != nil {
			glog.Warningf(bg, "[cash] pro ensure writeback failed deviceNoLen=%d err=%v", len(deviceNo), err)
		}
	}()
}
