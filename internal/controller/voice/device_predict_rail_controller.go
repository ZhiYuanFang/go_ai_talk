package voicectrl

import (
	"context"
	"strings"

	v1 "hello/api/v1"
	"hello/internal/platform/httpmeta"
	"hello/internal/services/voice"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
)

// DevicePredictRailController 预测轨选用、关闭推演上报与 Pro 快照（宿主 voice）。
type DevicePredictRailController struct{}

func predictWxIDFromReq(ctx context.Context) (int64, error) {
	r := ghttp.RequestFromCtx(ctx)
	if r == nil {
		return 0, gerror.NewCode(gcode.CodeInvalidParameter, "缺少请求上下文")
	}
	wxID := httpmeta.ParseHeaderWxID(r.GetHeader(httpmeta.HeaderInternalWxId))
	if wxID <= 0 {
		return 0, gerror.NewCode(gcode.CodeInvalidParameter, "缺少 X-Internal-Wx-Id")
	}
	return wxID, nil
}

// RailPut PUT /device/api/predict/rail
func (c *DevicePredictRailController) RailPut(ctx context.Context, req *v1.DevicePredictRailPutReq) (*v1.DevicePredictRailPutRes, error) {
	wxID, err := predictWxIDFromReq(ctx)
	if err != nil {
		return nil, err
	}
	rail, err := voice.PutPredictRail(ctx, wxID, req.DeviceNo, req.Rail)
	if err != nil {
		return nil, err
	}
	return &v1.DevicePredictRailPutRes{Rail: rail}, nil
}

// ForecastOffPut PUT /device/api/predict/forecast-off
func (c *DevicePredictRailController) ForecastOffPut(ctx context.Context, req *v1.DevicePredictForecastOffPutReq) (*v1.DevicePredictForecastOffPutRes, error) {
	wxID, err := predictWxIDFromReq(ctx)
	if err != nil {
		return nil, err
	}
	ids, err := voice.PutPredictForecastOff(ctx, wxID, req.DeviceNo, req.EventIds)
	if err != nil {
		return nil, err
	}
	if ids == nil {
		ids = []int64{}
	}
	return &v1.DevicePredictForecastOffPutRes{EventIds: ids}, nil
}

// SnapshotGet GET /device/api/predict/pro/snapshot
func (c *DevicePredictRailController) SnapshotGet(ctx context.Context, req *v1.DevicePredictProSnapshotGetReq) (*v1.DevicePredictProSnapshotGetRes, error) {
	wxID, err := predictWxIDFromReq(ctx)
	if err != nil {
		return nil, err
	}
	deviceNo := strings.TrimSpace(req.DeviceNo)
	rail, expired := voice.ResolveEffectivePredictRail(ctx, wxID)
	if expired {
		voice.ApplyPredictProExpiryRollback(ctx, deviceNo, wxID)
		rail = voice.PredictRailBasic
	}
	if rail != voice.PredictRailPro {
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "当前未选用 Pro 或权益无效")
	}
	disp, err := voice.LoadPredictProDisplay(ctx, deviceNo)
	if err != nil {
		return nil, err
	}
	// 先返回旧展示，再异步向 Python 取数并按 1 小时规则写回。
	voice.StartPredictProWriteback(voice.PredictProWriteReq{
		DeviceNo: deviceNo,
		Mutation: "none",
	})
	mergeRoots := predictProMergeRootIDs(ctx)
	events := make([]v1.PredictImminentPendingEventItem, 0, len(disp.Events))
	for _, it := range disp.Events {
		item := v1.PredictImminentPendingEventItem{
			EventId: it.EventId, NextAt: it.NextAt, Title: it.Title,
			ParentEventName: it.ParentEventName, ExpectKind: it.ExpectKind,
			ExpectDurationSec: it.ExpectDurationSec, ExpectAmount: it.ExpectAmount, ExpectUnit: it.ExpectUnit,
			MissedTips: it.MissedTips,
		}
		if _, merge := mergeRoots[it.EventId]; merge {
			// 合并根只出 nextAt，快照不得带 expect。
			item.ExpectKind = ""
			item.ExpectDurationSec = 0
			item.ExpectAmount = 0
			item.ExpectUnit = ""
		}
		events = append(events, item)
	}
	alerts := make([]v1.PredictProAlertItem, 0, len(disp.Alerts))
	for _, a := range disp.Alerts {
		alerts = append(alerts, v1.PredictProAlertItem{Level: a.Level, EventId: a.EventId, Code: a.Code, Message: a.Message})
	}
	activeEtas := make([]v1.PredictActiveEtaItem, 0, len(disp.ActiveEtas))
	for _, it := range disp.ActiveEtas {
		activeEtas = append(activeEtas, v1.PredictActiveEtaItem{
			RootEventId: it.RootEventId,
			LeafEventId: it.LeafEventId,
			HistoryId:   it.HistoryId,
			Title:       it.Title,
			StartAt:     it.StartAt,
			ExpectEndAt: it.ExpectEndAt,
		})
	}
	return &v1.DevicePredictProSnapshotGetRes{
		Events:        events,
		Alerts:        alerts,
		ActiveEtas:    activeEtas,
		DisplayStatus: disp.DisplayStatus,
		Message:       disp.Message,
		SampleCount:   disp.SampleCount,
		SampleGate:    disp.SampleGate,
	}, nil
}

// predictProMergeRootIDs 根且 mergePredict=1 且确有直接子。
func predictProMergeRootIDs(ctx context.Context) map[int64]struct{} {
	out := map[int64]struct{}{}
	events, err := voice.DeviceAdmin().ListEvents(ctx)
	if err != nil {
		return out
	}
	childCount := map[int64]int{}
	for _, ev := range events {
		if ev.ParentId > 0 {
			childCount[ev.ParentId]++
		}
	}
	for _, ev := range events {
		if ev.Id <= 0 || ev.ParentId > 0 || ev.MergePredict != 1 {
			continue
		}
		if childCount[ev.Id] > 0 {
			out[ev.Id] = struct{}{}
		}
	}
	return out
}
