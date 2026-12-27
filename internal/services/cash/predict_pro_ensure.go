package cash

import (
	"context"
	"strings"

	voiceclient "hello/internal/clients/voice"

	"github.com/gogf/gf/v2/os/glog"
)

// ensurePredictProModelAfterUnlock 开通成功后触发首训；失败只 WARN，不回滚权益。默认选用仍为基础。
func ensurePredictProModelAfterUnlock(ctx context.Context, deviceNo string) {
	deviceNo = strings.TrimSpace(deviceNo)
	if deviceNo == "" {
		return
	}
	if err := voiceclient.EnsurePredictProModel(ctx, deviceNo); err != nil {
		glog.Warningf(ctx, "[cash] predict pro ensure failed deviceNoLen=%d err=%v", len(deviceNo), err)
	}
}
