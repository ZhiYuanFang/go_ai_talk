package historyctrl

import (
	"context"
	"strconv"
	"strings"
	"time"

	v1 "hello/api/v1"
	v2 "hello/api/v2"
	"hello/internal/model/entity"
	contracts "hello/internal/services/contracts"
	histsvc "hello/internal/services/history"

	"hello/internal/shared/eventlogo"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
)

// HistoryCtrl 设备历史 / 建议 / 生日 API。
type HistoryCtrl struct {
	Svc contracts.DeviceHistoryContract
}

// canonicalEventNameForRow 有 eventId 时与事件主档 name 对齐写入 history，避免请求体携带别名/展示名落库。
func (c *HistoryCtrl) canonicalEventNameForRow(ctx context.Context, eventID int64, fallback string) string {
	out := strings.TrimSpace(fallback)
	if eventID <= 0 {
		return out
	}
	events, err := c.Svc.ListEventOptions(ctx)
	if err != nil {
		return out
	}
	for i := range events {
		if events[i].Id == eventID {
			if n := strings.TrimSpace(events[i].Name); n != "" {
				return n
			}
			break
		}
	}
	return out
}

// NewHistoryCtrl 构造 HistoryCtrl。
func NewHistoryCtrl(s contracts.DeviceHistoryContract) *HistoryCtrl {
	return &HistoryCtrl{Svc: s}
}

// List 设备历史列表。
func (c *HistoryCtrl) List(ctx context.Context, req *v1.DeviceHistoryListReq) (res *v1.DeviceHistoryListRes, err error) {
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
	result, err := c.Svc.ListHistoryPage(ctx, deviceNo, page, pageSize)
	if err != nil {
		return nil, err
	}
	return &v1.DeviceHistoryListRes{List: result.List, Total: result.Total, Page: result.Page, PageSize: result.PageSize}, nil
}

// Filter 设备历史筛选，支持按事件ID列表、时间范围、返回条数上限筛选。
// ignoreTimeRange 为真时完全忽略 startTime/endTime，用于时间不明确但仍要查历史。
func (c *HistoryCtrl) Filter(ctx context.Context, req *v1.DeviceHistoryFilterReq) (res *v1.DeviceHistoryFilterRes, err error) {
	deviceNo := strings.TrimSpace(req.DeviceNo)
	if deviceNo == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	// 解析事件ID列表，逗号分隔；空串或解析失败的项跳过。
	var eventIds []int64
	if raw := strings.TrimSpace(req.EventIds); raw != "" {
		parts := strings.Split(raw, ",")
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if p == "" {
				continue
			}
			id, parseErr := strconv.ParseInt(p, 10, 64)
			if parseErr != nil {
				continue
			}
			eventIds = append(eventIds, id)
		}
	}
	// GoFrame bool 绑定通常已接受 true/1；再兜底读原始 query，兼容 LLM 填 "1"/"true"/"yes"。
	ignoreTimeRange := req.IgnoreTimeRange
	if !ignoreTimeRange {
		if r := ghttp.RequestFromCtx(ctx); r != nil {
			ignoreTimeRange = historyFilterIgnoreTimeRangeTruthy(r.Get("ignoreTimeRange").String())
		}
	}
	list, err := c.Svc.ListHistoryFilter(ctx, deviceNo, eventIds, req.StartTime, req.EndTime, req.Limit, strings.TrimSpace(req.Remark), ignoreTimeRange)
	if err != nil {
		return nil, err
	}
	return &v1.DeviceHistoryFilterRes{List: list}, nil
}

// historyFilterIgnoreTimeRangeTruthy 解析 ignoreTimeRange 查询：1/true/yes（大小写不敏感）为真。
func historyFilterIgnoreTimeRangeTruthy(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true", "yes":
		return true
	default:
		return false
	}
}

// ListV2 设备历史列表 v2，支持时间范围和 limit 参数。
// 不传新参数时行为与 v1 完全一致。
func (c *HistoryCtrl) ListV2(ctx context.Context, req *v2.DeviceHistoryListReq) (res *v2.DeviceHistoryListRes, err error) {
	deviceNo := strings.TrimSpace(req.DeviceNo)
	if deviceNo == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	rebuild := histsvc.HistoryRebuildTruthy(req.Rebuild)
	if !rebuild {
		if r := ghttp.RequestFromCtx(ctx); r != nil {
			rebuild = histsvc.HistoryRebuildTruthy(r.Get("rebuild").String())
		}
	}
	result, err := c.Svc.ListHistoryPageV2(ctx, deviceNo, req.Page, req.PageSize, req.StartTime, req.EndTime, req.Limit, rebuild)
	if err != nil {
		return nil, err
	}
	return &v2.DeviceHistoryListRes{List: result.List, Total: result.Total, Page: result.Page, PageSize: result.PageSize}, nil
}

// EventOptions 历史事件可选项（来自数据库）。
// Redis 事件选项缓存与 device-service 共用键，logo 可能为 OSS objectKey；对外 HTTP MUST 映射为 CDN 绝对 URL。
func (c *HistoryCtrl) EventOptions(ctx context.Context, req *v1.DeviceHistoryEventOptionsReq) (res *v1.DeviceHistoryEventOptionsRes, err error) {
	_ = req
	items, err := c.Svc.ListEventOptions(ctx)
	if err != nil {
		return nil, err
	}
	return &v1.DeviceHistoryEventOptionsRes{List: eventlogo.MapEventsLogoCdn(ctx, items)}, nil
}

// Birthday 获取设备生日。
func (c *HistoryCtrl) Birthday(ctx context.Context, req *v1.DeviceHistoryBirthdayGetReq) (res *v1.DeviceHistoryBirthdayGetRes, err error) {
	deviceNo := strings.TrimSpace(req.DeviceNo)
	if deviceNo == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	babyName, birthday, sex, err := c.Svc.GetBirthday(ctx, deviceNo)
	if err != nil {
		return nil, err
	}
	return &v1.DeviceHistoryBirthdayGetRes{BabyName: babyName, Birthday: birthday, Sex: sex}, nil
}

// BirthdaySave 保存设备生日。
func (c *HistoryCtrl) BirthdaySave(ctx context.Context, req *v1.DeviceHistoryBirthdaySaveReq) (res *v1.DeviceHistoryBirthdaySaveRes, err error) {
	deviceNo := strings.TrimSpace(req.DeviceNo)
	if deviceNo == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	sex := 0
	if req.Sex > 0 {
		sex = 1
	}
	if err := c.Svc.SaveBirthday(ctx, deviceNo, strings.TrimSpace(req.BabyName), req.Birthday, sex); err != nil {
		return nil, err
	}
	return &v1.DeviceHistoryBirthdaySaveRes{}, nil
}

// EventAdd 手动新增历史事件。
func (c *HistoryCtrl) EventAdd(ctx context.Context, req *v1.DeviceHistoryEventAddReq) (res *v1.DeviceHistoryEventAddRes, err error) {
	deviceNo := strings.TrimSpace(req.DeviceNo)
	if deviceNo == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	id, err := c.Svc.AddHistory(ctx, entity.History{
		DeviceNo:        deviceNo,
		EventId:         req.EventId,
		EventName:       c.canonicalEventNameForRow(ctx, req.EventId, req.EventName),
		EventNumber:     int64(req.EventNumber),
		EventUnit:       strings.TrimSpace(req.EventUnit),
		StartTime:       req.StartTime,
		EndTime:         req.EndTime,
		Remark:          strings.TrimSpace(req.Remark),
		ExpectStartTime: req.ExpectStartTime,
		ExpectEndTime:   req.ExpectEndTime,
		ExpectAmount:    req.ExpectAmount,
	})
	if err != nil {
		return nil, err
	}
	return &v1.DeviceHistoryEventAddRes{Id: id}, nil
}

// EventUpdate 手动修改历史事件。
func (c *HistoryCtrl) EventUpdate(ctx context.Context, req *v1.DeviceHistoryEventUpdateReq) (res *v1.DeviceHistoryEventUpdateRes, err error) {
	if req.Id <= 0 {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "id 无效")
	}
	deviceNo := strings.TrimSpace(req.DeviceNo)
	if deviceNo == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	err = c.Svc.UpdateHistory(ctx, mergeHistoryUpdateFromReq(ctx, c, req))
	if err != nil {
		return nil, err
	}
	return &v1.DeviceHistoryEventUpdateRes{}, nil
}

func mergeHistoryUpdateFromReq(ctx context.Context, c *HistoryCtrl, req *v1.DeviceHistoryEventUpdateReq) entity.History {
	deviceNo := strings.TrimSpace(req.DeviceNo)
	item, err := histsvc.GetDeviceHistoryByID(ctx, req.Id, deviceNo)
	if err != nil {
		item = entity.History{Id: req.Id, DeviceNo: deviceNo}
	}
	item.EventId = req.EventId
	item.EventName = c.canonicalEventNameForRow(ctx, req.EventId, req.EventName)
	item.EventNumber = int64(req.EventNumber)
	item.EventUnit = strings.TrimSpace(req.EventUnit)
	item.StartTime = req.StartTime
	item.EndTime = req.EndTime
	item.Remark = strings.TrimSpace(req.Remark)
	if req.PostId != nil {
		item.PostId = *req.PostId
	}
	if req.MediaType != nil {
		item.MediaType = *req.MediaType
	}
	if req.ImageKeys != nil {
		item.ImageKeys = strings.Join(req.ImageKeys, ",")
	}
	if req.VideoKey != nil {
		item.VideoKey = strings.TrimSpace(*req.VideoKey)
	}
	return item
}

// EventDelete 手动删除历史事件。
func (c *HistoryCtrl) EventDelete(ctx context.Context, req *v1.DeviceHistoryEventDeleteReq) (res *v1.DeviceHistoryEventDeleteRes, err error) {
	if req.Id <= 0 {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "id 无效")
	}
	deviceNo := strings.TrimSpace(req.DeviceNo)
	if deviceNo == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	if err := c.Svc.DeleteHistory(ctx, req.Id, deviceNo); err != nil {
		return nil, err
	}
	return &v1.DeviceHistoryEventDeleteRes{}, nil
}

// Piece 区段内事件历史（GET /device/history/api/piece）。
func (c *HistoryCtrl) Piece(ctx context.Context, req *v1.DeviceHistoryPieceReq) (res *v1.DeviceHistoryPieceRes, err error) {
	deviceNo := strings.TrimSpace(req.DeviceNo)
	if deviceNo == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	if req.EventId <= 0 {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "eventId 无效")
	}
	list, err := histsvc.ListHistoryPiece(ctx, deviceNo, req.EventId, req.StartTime, req.EndTime)
	if err != nil {
		return nil, err
	}
	return &v1.DeviceHistoryPieceRes{List: list}, nil
}

// EventLatest 查询最近一条历史事件（内部契约）。
func (c *HistoryCtrl) EventLatest(ctx context.Context, req *v1.DeviceHistoryLatestReq) (res *v1.DeviceHistoryLatestRes, err error) {
	deviceNo := strings.TrimSpace(req.DeviceNo)
	if deviceNo == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	item, err := c.Svc.GetLatestHistory(ctx, deviceNo)
	if err != nil {
		return nil, err
	}
	return &v1.DeviceHistoryLatestRes{Item: item}, nil
}

// EventLatestByEvent 按 eventId 批量最近发生（纯 history；start_time；含未闭合）。
func (c *HistoryCtrl) EventLatestByEvent(ctx context.Context, req *v1.DeviceHistoryLatestByEventReq) (res *v1.DeviceHistoryLatestByEventRes, err error) {
	deviceNo := strings.TrimSpace(req.DeviceNo)
	if deviceNo == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	list, err := c.Svc.ListLatestHistoryByEvent(ctx, deviceNo)
	if err != nil {
		return nil, err
	}
	out := make([]v1.DeviceHistoryLatestByEventItem, 0, len(list))
	for _, it := range list {
		out = append(out, v1.DeviceHistoryLatestByEventItem{
			EventId:    it.EventId,
			OccurredAt: it.OccurredAt,
			Remark:     it.Remark,
			HistoryId:  it.HistoryId,
		})
	}
	return &v1.DeviceHistoryLatestByEventRes{List: out}, nil
}

// EventEndLatest 结束指定 eventId 的最近一条未闭合历史（内部契约；语义见 EndLatestHistoryIfMatch）。
func (c *HistoryCtrl) EventEndLatest(ctx context.Context, req *v1.DeviceHistoryEndLatestReq) (res *v1.DeviceHistoryEndLatestRes, err error) {
	deviceNo := strings.TrimSpace(req.DeviceNo)
	if deviceNo == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	if req.EventId <= 0 {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "eventId 无效")
	}
	updated, err := c.Svc.EndLatestHistoryIfMatch(ctx, deviceNo, req.EventId, req.EndTime, strings.TrimSpace(req.Remark))
	if err != nil {
		return nil, err
	}
	return &v1.DeviceHistoryEndLatestRes{Updated: updated}, nil
}

// EventOpenExists 查询给定事件集合是否存在进行中（end_time=0）历史；内部契约，供 voice 预测临近闸使用。
func (c *HistoryCtrl) EventOpenExists(ctx context.Context, req *v1.DeviceHistoryOpenExistsReq) (res *v1.DeviceHistoryOpenExistsRes, err error) {
	deviceNo := strings.TrimSpace(req.DeviceNo)
	if deviceNo == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	var eventIds []int64
	if raw := strings.TrimSpace(req.EventIds); raw != "" {
		parts := strings.Split(raw, ",")
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if p == "" {
				continue
			}
			id, parseErr := strconv.ParseInt(p, 10, 64)
			if parseErr != nil || id <= 0 {
				continue
			}
			eventIds = append(eventIds, id)
		}
	}
	open, err := c.Svc.HasOpenHistory(ctx, deviceNo, eventIds)
	if err != nil {
		return nil, err
	}
	return &v1.DeviceHistoryOpenExistsRes{Open: open}, nil
}

// EventExpectBatch 批量只改 expect*；空 items / 超 200 → 400。
// 逐条尝试：失败跳过；≥1 条成功 → {ok:true}，全失败 → {ok:false}（合法 batch 仍 200，无 results）。
func (c *HistoryCtrl) EventExpectBatch(ctx context.Context, req *v1.DeviceHistoryEventExpectBatchReq) (res *v1.DeviceHistoryEventExpectBatchRes, err error) {
	deviceNo := strings.TrimSpace(req.DeviceNo)
	if deviceNo == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	if len(req.Items) == 0 {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "items 不能为空")
	}
	if len(req.Items) > 200 {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "items 超过上限 200")
	}
	items := make([]contracts.HistoryExpectPatchItem, 0, len(req.Items))
	for _, it := range req.Items {
		// id<=0 交由 service 跳过，不因此 400 整请求。
		items = append(items, contracts.HistoryExpectPatchItem{
			Id:              it.Id,
			ExpectStartTime: it.ExpectStartTime,
			ExpectEndTime:   it.ExpectEndTime,
			ExpectAmount:    it.ExpectAmount,
		})
	}
	ok, svcErr := c.Svc.ExpectBatchHistory(ctx, deviceNo, items)
	if svcErr != nil {
		return nil, svcErr
	}
	return &v1.DeviceHistoryEventExpectBatchRes{Ok: ok}, nil
}

// EventBatch 按顺序执行多条增/改/删/结束；单条失败写入 results，不整单回滚。
func (c *HistoryCtrl) EventBatch(ctx context.Context, req *v1.DeviceHistoryEventBatchReq) (res *v1.DeviceHistoryEventBatchRes, err error) {
	deviceNo := strings.TrimSpace(req.DeviceNo)
	if deviceNo == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	results := make([]v1.DeviceHistoryEventBatchItemRes, 0, len(req.Items))
	nowUnix := time.Now().Unix()
	for i, item := range req.Items {
		one := v1.DeviceHistoryEventBatchItemRes{Index: i}
		op := strings.ToLower(strings.TrimSpace(item.Op))
		action := strings.ToLower(strings.TrimSpace(item.Action))
		// create + action=end 与 op=end 都走结束进行中
		if op == "create" && action == "end" {
			op = "end"
		}
		switch op {
		case "create":
			startTime := item.StartTime
			if startTime <= 0 {
				startTime = nowUnix
			}
			id, addErr := c.Svc.AddHistory(ctx, entity.History{
				DeviceNo:    deviceNo,
				EventId:     item.EventId,
				EventName:   c.canonicalEventNameForRow(ctx, item.EventId, item.EventName),
				EventNumber: int64(item.EventNumber),
				EventUnit:   strings.TrimSpace(item.EventUnit),
				StartTime:   startTime,
				EndTime:     item.EndTime,
				Remark:      strings.TrimSpace(item.Remark),
			})
			if addErr != nil {
				one.Ok = false
				one.Reason = addErr.Error()
			} else {
				one.Ok = true
				one.Id = id
			}
		case "update":
			if item.Id <= 0 {
				one.Ok = false
				one.Reason = "id 无效"
				results = append(results, one)
				continue
			}
			updErr := c.Svc.UpdateHistory(ctx, entity.History{
				Id:          item.Id,
				DeviceNo:    deviceNo,
				EventId:     item.EventId,
				EventName:   c.canonicalEventNameForRow(ctx, item.EventId, item.EventName),
				EventNumber: int64(item.EventNumber),
				EventUnit:   strings.TrimSpace(item.EventUnit),
				StartTime:   item.StartTime,
				EndTime:     item.EndTime,
				Remark:      strings.TrimSpace(item.Remark),
			})
			if updErr != nil {
				one.Ok = false
				one.Reason = updErr.Error()
			} else {
				one.Ok = true
				one.Id = item.Id
			}
		case "delete":
			if item.Id <= 0 {
				one.Ok = false
				one.Reason = "id 无效"
				results = append(results, one)
				continue
			}
			delErr := c.Svc.DeleteHistory(ctx, item.Id, deviceNo)
			if delErr != nil {
				one.Ok = false
				one.Reason = delErr.Error()
			} else {
				one.Ok = true
				one.Id = item.Id
			}
		case "end":
			if item.EventId <= 0 {
				one.Ok = false
				one.Reason = "eventId 无效"
				results = append(results, one)
				continue
			}
			endTime := item.EndTime
			if endTime <= 0 {
				endTime = nowUnix
			}
			updated, endErr := c.Svc.EndLatestHistoryIfMatch(ctx, deviceNo, item.EventId, endTime, strings.TrimSpace(item.Remark))
			if endErr != nil {
				one.Ok = false
				one.Reason = endErr.Error()
			} else if !updated {
				one.Ok = false
				one.Reason = "没有进行中的该事件记录"
			} else {
				one.Ok = true
			}
		default:
			one.Ok = false
			one.Reason = "不支持的 op：" + item.Op
		}
		results = append(results, one)
	}
	return &v1.DeviceHistoryEventBatchRes{Results: results}, nil
}

func requireAppProRail(rail string) error {
	parsed, err := histsvc.ParsePredictAccuracyRail(rail, histsvc.PredictAccuracyRailPro)
	if err != nil {
		return err
	}
	if parsed != histsvc.PredictAccuracyRailPro {
		return gerror.NewCode(gcode.CodeInvalidParameter, "App 准确率须 rail=pro")
	}
	return nil
}

func appAccuracyOverview(out *histsvc.PredictAccuracyOverview) *v1.DeviceHistoryPredictAccuracyRes {
	days := make([]v1.DeviceHistoryPredictAccuracyDayKey, 0, len(out.Days))
	for _, d := range out.Days {
		days = append(days, v1.DeviceHistoryPredictAccuracyDayKey{Date: d.Date, DayStart: d.DayStart})
	}
	cards := make([]v1.DeviceHistoryPredictAccuracyCard, 0, len(out.Cards))
	for _, card := range out.Cards {
		cards = append(cards, v1.DeviceHistoryPredictAccuracyCard{
			RootEventId:   card.RootEventId,
			Title:         card.Title,
			DailyPercents: card.DailyPercents,
		})
	}
	return &v1.DeviceHistoryPredictAccuracyRes{Timezone: out.Timezone, Days: days, Cards: cards}
}

// PredictAccuracy GET /device/history/api/predict-accuracy — 只读已存 Pro 戳。
func (c *HistoryCtrl) PredictAccuracy(ctx context.Context, req *v1.DeviceHistoryPredictAccuracyReq) (res *v1.DeviceHistoryPredictAccuracyRes, err error) {
	if err = requireAppProRail(req.Rail); err != nil {
		return nil, err
	}
	out, err := histsvc.GetPredictAccuracyOverview(ctx, req.DeviceNo, string(histsvc.PredictAccuracyRailPro))
	if err != nil {
		return nil, err
	}
	return appAccuracyOverview(out), nil
}

// PredictAccuracyDay GET /device/history/api/predict-accuracy/day — 只读已存 Pro 戳。
func (c *HistoryCtrl) PredictAccuracyDay(ctx context.Context, req *v1.DeviceHistoryPredictAccuracyDayReq) (res *v1.DeviceHistoryPredictAccuracyDayRes, err error) {
	if err = requireAppProRail(req.Rail); err != nil {
		return nil, err
	}
	samples, err := histsvc.GetPredictAccuracyDaySamples(ctx, req.DeviceNo, req.RootEventId, req.Day, string(histsvc.PredictAccuracyRailPro))
	if err != nil {
		return nil, err
	}
	out := make([]v1.DeviceHistoryPredictAccuracySample, 0, len(samples))
	for _, s := range samples {
		out = append(out, v1.DeviceHistoryPredictAccuracySample{
			HistoryId:         s.HistoryId,
			EventId:           s.EventId,
			EventName:         s.EventName,
			ExpectStartTime:   s.ExpectStartTime,
			ActualStartTime:   s.ActualStartTime,
			Score:             s.Score,
			ExpectAmount:      s.ExpectAmount,
			ActualAmount:      s.ActualAmount,
			EventUnit:         s.EventUnit,
			ExpectDurationSec: s.ExpectDurationSec,
			ActualDurationSec: s.ActualDurationSec,
			ExpectEndTime:     s.ExpectEndTime,
			ActualEndTime:     s.ActualEndTime,
		})
	}
	return &v1.DeviceHistoryPredictAccuracyDayRes{Samples: out}, nil
}
