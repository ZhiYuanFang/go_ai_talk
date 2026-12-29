package historyctrl

import (
	"context"
	"hello/internal/platform/httpmeta"
	"strings"

	"hello/internal/services/history"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

// HistoryInternalFeedingDayStatsReq GET 内部按日 history 条数（供 cash 喂养资格；已闭合日、不含今日）。
type HistoryInternalFeedingDayStatsReq struct {
	g.Meta   `path:"/history/internal/api/feeding-day-stats" method:"get" tags:"history-internal" summary:"内部：设备近 N 个上海已闭合日每日 history 条数（昨天起、不含今日）"`
	DeviceNo string `json:"deviceNo" in:"query" v:"required"`
	Days     int    `json:"days" in:"query" d:"14" dc:"已闭合日天数（昨天起往前），默认 14，最大 31；days[0]=昨天"`
}

// HistoryInternalFeedingDayStatsRes 内部按日统计 data。
type HistoryInternalFeedingDayStatsRes struct {
	DeviceNo string                    `json:"deviceNo"`
	Days     []history.FeedingDayCount `json:"days"`
}

// HistoryInternalCtrl history 内部契约（须共享密钥）。
type HistoryInternalCtrl struct{}

// HistoryInternalNonAppointmentCountReq GET 内部非预约历史条数（供 cash Pro 开通 30 条门槛）。
type HistoryInternalNonAppointmentCountReq struct {
	g.Meta   `path:"/history/internal/api/non-appointment-count" method:"get" tags:"history-internal" summary:"内部：设备非预约历史条数"`
	DeviceNo string `json:"deviceNo" in:"query" v:"required"`
}

// HistoryInternalNonAppointmentCountRes 非预约条数。
type HistoryInternalNonAppointmentCountRes struct {
	DeviceNo string `json:"deviceNo"`
	Count    int    `json:"count"`
}

// NonAppointmentCount GET /history/internal/api/non-appointment-count
func (c *HistoryInternalCtrl) NonAppointmentCount(ctx context.Context, req *HistoryInternalNonAppointmentCountReq) (*HistoryInternalNonAppointmentCountRes, error) {
	r := ghttp.RequestFromCtx(ctx)
	if r == nil || !httpmeta.ValidateInternalSecret(httpmeta.InternalSecretFromRequest(r)) {
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "内部接口未授权")
	}
	deviceNo := strings.TrimSpace(req.DeviceNo)
	n, err := history.CountNonAppointmentHistory(ctx, deviceNo)
	if err != nil {
		return nil, err
	}
	return &HistoryInternalNonAppointmentCountRes{DeviceNo: deviceNo, Count: n}, nil
}

// HistoryInternalPredictMlWindowWarmupReq POST 内部预热 ML 窗。
type HistoryInternalPredictMlWindowWarmupReq struct {
	g.Meta   `path:"/history/internal/api/predict-ml-window/warmup" method:"post" tags:"history-internal" summary:"内部：预热宝宝 Pro ML 历史窗"`
	DeviceNo string `json:"deviceNo" v:"required"`
}

// HistoryInternalPredictMlWindowWarmupRes 空 data。
type HistoryInternalPredictMlWindowWarmupRes struct{}

// PredictMlWindowWarmup POST /history/internal/api/predict-ml-window/warmup
func (c *HistoryInternalCtrl) PredictMlWindowWarmup(ctx context.Context, req *HistoryInternalPredictMlWindowWarmupReq) (*HistoryInternalPredictMlWindowWarmupRes, error) {
	r := ghttp.RequestFromCtx(ctx)
	if r == nil || !httpmeta.ValidateInternalSecret(httpmeta.InternalSecretFromRequest(r)) {
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "内部接口未授权")
	}
	deviceNo := strings.TrimSpace(req.DeviceNo)
	if deviceNo == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	if err := history.WarmupPredictMlHistoryWindow(ctx, deviceNo); err != nil {
		return nil, err
	}
	return &HistoryInternalPredictMlWindowWarmupRes{}, nil
}

// FeedingDayStats GET /history/internal/api/feeding-day-stats
func (c *HistoryInternalCtrl) FeedingDayStats(ctx context.Context, req *HistoryInternalFeedingDayStatsReq) (*HistoryInternalFeedingDayStatsRes, error) {
	r := ghttp.RequestFromCtx(ctx)
	if r == nil || !httpmeta.ValidateInternalSecret(httpmeta.InternalSecretFromRequest(r)) {
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "内部接口未授权")
	}
	deviceNo := strings.TrimSpace(req.DeviceNo)
	stats, err := history.GetFeedingDayStats(ctx, deviceNo, req.Days)
	if err != nil {
		return nil, err
	}
	return &HistoryInternalFeedingDayStatsRes{DeviceNo: stats.DeviceNo, Days: stats.Days}, nil
}
