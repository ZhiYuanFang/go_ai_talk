package historyctrl

import (
	"context"
	"strconv"
	"strings"

	v1 "hello/api/v1"
	deviceclient "hello/internal/clients/device"
	histsvc "hello/internal/services/history"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
)

// HistoryAdminCtrl 运维 Hub 设备历史 API（Header: X-Admin-Password，由网关注入）。
type HistoryAdminCtrl struct {
	inner *HistoryCtrl
}

// NewHistoryAdminCtrl 构造 HistoryAdminCtrl。
func NewHistoryAdminCtrl(inner *HistoryCtrl) *HistoryAdminCtrl {
	return &HistoryAdminCtrl{inner: inner}
}

func (c *HistoryAdminCtrl) requireAdmin(ctx context.Context) error {
	r := ghttp.RequestFromCtx(ctx)
	if r == nil {
		return gerror.NewCode(gcode.CodeNotAuthorized, "口令错误")
	}
	if !deviceclient.HTTPDeviceAdmin().VerifyPassword(strings.TrimSpace(r.GetHeader("X-Admin-Password"))) {
		return gerror.NewCode(gcode.CodeNotAuthorized, "口令错误")
	}
	return nil
}

// parseAdminHistoryEventIds 解析逗号分隔事件 ID；空串/非法片段/非正数跳过。
func parseAdminHistoryEventIds(raw string) []int64 {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]int64, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		id, parseErr := strconv.ParseInt(p, 10, 64)
		if parseErr != nil || id <= 0 {
			continue
		}
		out = append(out, id)
	}
	return out
}

// List GET /device/admin/api/history/list
func (c *HistoryAdminCtrl) List(ctx context.Context, req *v1.DeviceAdminHistoryListReq) (res *v1.DeviceAdminHistoryListRes, err error) {
	if err = c.requireAdmin(ctx); err != nil {
		return nil, err
	}
	deviceNo := strings.TrimSpace(req.DeviceNo)
	if deviceNo == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	rebuild := histsvc.HistoryRebuildTruthy(req.Rebuild)
	if !rebuild {
		if r := ghttp.RequestFromCtx(ctx); r != nil {
			rebuild = histsvc.HistoryRebuildTruthy(r.Get("rebuild").String())
		}
	}
	out, err := histsvc.ListDeviceHistoryPageFiltered(ctx, deviceNo, page, pageSize, parseAdminHistoryEventIds(req.EventIds), rebuild)
	if err != nil {
		return nil, err
	}
	if rebuild {
		histsvc.ScheduleHubHistoryRefreshRetrain(deviceNo)
	}
	return &v1.DeviceAdminHistoryListRes{
		List:     out.List,
		Total:    out.Total,
		Page:     out.Page,
		PageSize: out.PageSize,
	}, nil
}

// Birthday GET /device/admin/api/history/birthday
func (c *HistoryAdminCtrl) Birthday(ctx context.Context, req *v1.DeviceAdminHistoryBirthdayGetReq) (res *v1.DeviceAdminHistoryBirthdayGetRes, err error) {
	if err = c.requireAdmin(ctx); err != nil {
		return nil, err
	}
	out, err := c.inner.Birthday(ctx, &v1.DeviceHistoryBirthdayGetReq{DeviceNo: req.DeviceNo})
	if err != nil {
		return nil, err
	}
	return &v1.DeviceAdminHistoryBirthdayGetRes{
		BabyName: out.BabyName,
		Birthday: out.Birthday,
		Sex:      out.Sex,
	}, nil
}

// BirthdaySave POST /device/admin/api/history/birthday/save
func (c *HistoryAdminCtrl) BirthdaySave(ctx context.Context, req *v1.DeviceAdminHistoryBirthdaySaveReq) (res *v1.DeviceAdminHistoryBirthdaySaveRes, err error) {
	if err = c.requireAdmin(ctx); err != nil {
		return nil, err
	}
	_, err = c.inner.BirthdaySave(ctx, &v1.DeviceHistoryBirthdaySaveReq{
		DeviceNo: req.DeviceNo,
		BabyName: req.BabyName,
		Birthday: req.Birthday,
		Sex:      req.Sex,
	})
	if err != nil {
		return nil, err
	}
	return &v1.DeviceAdminHistoryBirthdaySaveRes{}, nil
}

// EventAdd POST /device/admin/api/history/event/add
func (c *HistoryAdminCtrl) EventAdd(ctx context.Context, req *v1.DeviceAdminHistoryEventAddReq) (res *v1.DeviceAdminHistoryEventAddRes, err error) {
	if err = c.requireAdmin(ctx); err != nil {
		return nil, err
	}
	out, err := c.inner.EventAdd(ctx, &v1.DeviceHistoryEventAddReq{
		DeviceNo:        req.DeviceNo,
		EventId:         req.EventId,
		EventName:       req.EventName,
		EventUnit:       req.EventUnit,
		EventNumber:     req.EventNumber,
		StartTime:       req.StartTime,
		EndTime:         req.EndTime,
		Remark:          req.Remark,
		ExpectStartTime: req.ExpectStartTime,
		ExpectEndTime:   req.ExpectEndTime,
		ExpectAmount:    req.ExpectAmount,
	})
	if err != nil {
		return nil, err
	}
	return &v1.DeviceAdminHistoryEventAddRes{Id: out.Id}, nil
}

// EventUpdate POST /device/admin/api/history/event/update
func (c *HistoryAdminCtrl) EventUpdate(ctx context.Context, req *v1.DeviceAdminHistoryEventUpdateReq) (res *v1.DeviceAdminHistoryEventUpdateRes, err error) {
	if err = c.requireAdmin(ctx); err != nil {
		return nil, err
	}
	_, err = c.inner.EventUpdate(ctx, &v1.DeviceHistoryEventUpdateReq{
		Id:          req.Id,
		DeviceNo:    req.DeviceNo,
		EventId:     req.EventId,
		EventName:   req.EventName,
		EventUnit:   req.EventUnit,
		EventNumber: req.EventNumber,
		StartTime:   req.StartTime,
		EndTime:     req.EndTime,
		Remark:      req.Remark,
		PostId:      req.PostId,
		MediaType:   req.MediaType,
		ImageKeys:   req.ImageKeys,
		VideoKey:    req.VideoKey,
	})
	if err != nil {
		return nil, err
	}
	return &v1.DeviceAdminHistoryEventUpdateRes{}, nil
}

// EventDelete POST /device/admin/api/history/event/delete
func (c *HistoryAdminCtrl) EventDelete(ctx context.Context, req *v1.DeviceAdminHistoryEventDeleteReq) (res *v1.DeviceAdminHistoryEventDeleteRes, err error) {
	if err = c.requireAdmin(ctx); err != nil {
		return nil, err
	}
	_, err = c.inner.EventDelete(ctx, &v1.DeviceHistoryEventDeleteReq{
		Id:       req.Id,
		DeviceNo: req.DeviceNo,
	})
	if err != nil {
		return nil, err
	}
	return &v1.DeviceAdminHistoryEventDeleteRes{}, nil
}

// PredictAccuracy GET /device/admin/api/history/predict-accuracy
// 近 7 日按事件根准确率柱数据；两轨都合成分。省略 rail 为基础轨。
func (c *HistoryAdminCtrl) PredictAccuracy(ctx context.Context, req *v1.DeviceAdminHistoryPredictAccuracyReq) (res *v1.DeviceAdminHistoryPredictAccuracyRes, err error) {
	if err = c.requireAdmin(ctx); err != nil {
		return nil, err
	}
	out, err := histsvc.GetPredictAccuracyOverview(ctx, req.DeviceNo, req.Rail)
	if err != nil {
		return nil, err
	}
	days := make([]v1.DeviceAdminHistoryPredictAccuracyDayKey, 0, len(out.Days))
	for _, d := range out.Days {
		days = append(days, v1.DeviceAdminHistoryPredictAccuracyDayKey{
			Date:     d.Date,
			DayStart: d.DayStart,
		})
	}
	cards := make([]v1.DeviceAdminHistoryPredictAccuracyCard, 0, len(out.Cards))
	for _, card := range out.Cards {
		cards = append(cards, v1.DeviceAdminHistoryPredictAccuracyCard{
			RootEventId:   card.RootEventId,
			Title:         card.Title,
			DailyPercents: card.DailyPercents,
		})
	}
	return &v1.DeviceAdminHistoryPredictAccuracyRes{
		Timezone: out.Timezone,
		Days:     days,
		Cards:    cards,
	}, nil
}

// PredictAccuracyDay GET /device/admin/api/history/predict-accuracy/day
func (c *HistoryAdminCtrl) PredictAccuracyDay(ctx context.Context, req *v1.DeviceAdminHistoryPredictAccuracyDayReq) (res *v1.DeviceAdminHistoryPredictAccuracyDayRes, err error) {
	if err = c.requireAdmin(ctx); err != nil {
		return nil, err
	}
	samples, err := histsvc.GetPredictAccuracyDaySamples(ctx, req.DeviceNo, req.RootEventId, req.Day, req.Rail)
	if err != nil {
		return nil, err
	}
	out := make([]v1.DeviceAdminHistoryPredictAccuracySample, 0, len(samples))
	for _, s := range samples {
		out = append(out, v1.DeviceAdminHistoryPredictAccuracySample{
			HistoryId:         s.HistoryId,
			EventId:           s.EventId,
			EventName:         s.EventName,
			ExpectStartTime:   s.ExpectStartTime,
			ActualStartTime:   s.ActualStartTime,
			Score:             s.Score,
			Hit:               s.Hit,
			ExpectAmount:      s.ExpectAmount,
			ActualAmount:      s.ActualAmount,
			EventUnit:         s.EventUnit,
			ExpectDurationSec: s.ExpectDurationSec,
			ActualDurationSec: s.ActualDurationSec,
			ExpectEndTime:     s.ExpectEndTime,
			ActualEndTime:     s.ActualEndTime,
		})
	}
	return &v1.DeviceAdminHistoryPredictAccuracyDayRes{Samples: out}, nil
}
