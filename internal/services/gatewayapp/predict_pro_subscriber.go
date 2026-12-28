package gatewayapp

import (
	"context"
	"strings"

	"hello/internal/platform/redismsgkit"

	"github.com/gogf/gf/v2/encoding/gjson"
)

// StartPredictProNotifySubscriber 订阅 Pro 展示频道并扇出到本进程 SSE Hub。
func StartPredictProNotifySubscriber(ctx context.Context) {
	redismsgkit.StartSubscriber(ctx, redismsgkit.ChannelAppPredictProNotify, func(ctx context.Context, payload string) error {
		deviceNo := strings.TrimSpace(gjson.New(payload).Get("deviceNo").String())
		if deviceNo == "" {
			return nil
		}
		PredictProSSE().Broadcast(ctx, deviceNo, payload)
		return nil
	})
}
