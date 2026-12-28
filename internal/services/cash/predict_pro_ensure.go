package cash

import (
	"context"
	"strings"

	predictionclient "hello/internal/clients/prediction"
)

// ensurePredictProModelAfterUnlock 开通成功后只通知 Python 首训；失败由异步客户端打日志，不回滚权益。默认选用仍为基础。
func ensurePredictProModelAfterUnlock(ctx context.Context, deviceNo string) {
	_ = ctx
	deviceNo = strings.TrimSpace(deviceNo)
	if deviceNo == "" {
		return
	}
	predictionclient.NotifyDeliverAsync(predictionclient.DeliverNotify{
		DeviceNo: deviceNo,
		Mutation: "ensure",
	})
}
