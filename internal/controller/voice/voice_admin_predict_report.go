package voicectrl

// voice_admin_predict_report.go：Hub 设备数据运维「预测上报」与总览只读接口。
//
// 业务：运维在 history.html 核对 Redis 待办、账号在用版本、两轨预测与训练态。
// 设计：鉴权同其它 voice Admin（X-Admin-Password，由 gateway 注入）；复用 Load*，
// 不改写 Redis、不投递 MQ、不推送。供浏览器经 Admin JWT 访问。

import (
	"context"
	"strings"

	v1 "hello/api/v1"
	"hello/internal/services/voice"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
)

// VoiceAdminPredictReportCtrl Hub 预测上报只读（imminent + active-eta + 设备总览）。
type VoiceAdminPredictReportCtrl struct{}

// NewVoiceAdminPredictReportCtrl 构造管理端预测上报控制器。
func NewVoiceAdminPredictReportCtrl() *VoiceAdminPredictReportCtrl {
	return &VoiceAdminPredictReportCtrl{}
}

// requireAdmin 校验 X-Admin-Password（与 rule-gaps / intent-vectors 一致）。
func (c *VoiceAdminPredictReportCtrl) requireAdmin(ctx context.Context) error {
	_ = c
	r := ghttp.RequestFromCtx(ctx)
	if r == nil {
		return gerror.NewCode(gcode.CodeNotAuthorized, "口令错误")
	}
	if !voice.VerifyVoiceAdminPassword(ctx, strings.TrimSpace(r.GetHeader("X-Admin-Password"))) {
		return gerror.NewCode(gcode.CodeNotAuthorized, "口令错误")
	}
	return nil
}

// ImminentPendingGet GET /voice/admin/api/predict/imminent/pending?deviceNo=
// 返回 Redis 当前临近待办；缺键空 events；只读。
func (c *VoiceAdminPredictReportCtrl) ImminentPendingGet(ctx context.Context, req *v1.VoiceAdminPredictImminentPendingGetReq) (res *v1.VoiceAdminPredictImminentPendingGetRes, err error) {
	if err = c.requireAdmin(ctx); err != nil {
		return nil, err
	}
	deviceNo := strings.TrimSpace(req.DeviceNo)
	if deviceNo == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	list, err := voice.LoadPredictImminentPending(ctx, deviceNo)
	if err != nil {
		return nil, err
	}
	// 映射完整字段（含可选 expect*），与 App PUT / internal GET 对齐。
	out := make([]v1.PredictImminentPendingEventItem, 0, len(list))
	for _, it := range list {
		out = append(out, v1.PredictImminentPendingEventItem{
			EventId:           it.EventId,
			NextAt:            it.NextAt,
			Title:             it.Title,
			ParentEventName:   it.ParentEventName,
			ExpectKind:        it.ExpectKind,
			ExpectDurationSec: it.ExpectDurationSec,
			ExpectAmount:      it.ExpectAmount,
			ExpectUnit:        it.ExpectUnit,
			LeafEventId:       it.LeafEventId,
			RootEventId:       it.RootEventId,
		})
	}
	return &v1.VoiceAdminPredictImminentPendingGetRes{Events: out}, nil
}

// ActiveEtaGet GET /voice/admin/api/predict/active-eta?deviceNo=
// 返回 Redis 当前进行中 ETA；缺键空 items；只读。
func (c *VoiceAdminPredictReportCtrl) ActiveEtaGet(ctx context.Context, req *v1.VoiceAdminPredictActiveEtaGetReq) (res *v1.VoiceAdminPredictActiveEtaGetRes, err error) {
	if err = c.requireAdmin(ctx); err != nil {
		return nil, err
	}
	deviceNo := strings.TrimSpace(req.DeviceNo)
	if deviceNo == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	list, err := voice.LoadPredictActiveEta(ctx, deviceNo)
	if err != nil {
		return nil, err
	}
	out := make([]v1.PredictActiveEtaItem, 0, len(list))
	for _, it := range list {
		out = append(out, v1.PredictActiveEtaItem{
			RootEventId: it.RootEventId,
			LeafEventId: it.LeafEventId,
			HistoryId:   it.HistoryId,
			Title:       it.Title,
			StartAt:     it.StartAt,
			ExpectEndAt: it.ExpectEndAt,
			Reason:      it.Reason,
		})
	}
	return &v1.VoiceAdminPredictActiveEtaGetRes{Items: out}, nil
}

func mapAdminPredictEvents(list []voice.PredictImminentPendingItem) []v1.PredictImminentPendingEventItem {
	out := make([]v1.PredictImminentPendingEventItem, 0, len(list))
	for _, it := range list {
		out = append(out, v1.PredictImminentPendingEventItem{
			EventId:           it.EventId,
			NextAt:            it.NextAt,
			Title:             it.Title,
			ParentEventName:   it.ParentEventName,
			ExpectKind:        it.ExpectKind,
			ExpectDurationSec: it.ExpectDurationSec,
			ExpectAmount:      it.ExpectAmount,
			ExpectUnit:        it.ExpectUnit,
			LeafEventId:       it.LeafEventId,
			RootEventId:       it.RootEventId,
			Reason:            it.Reason,
		})
	}
	return out
}

// DeviceOverviewGet GET /voice/admin/api/predict/device-overview?deviceNo=
// 只读聚合账号在用版本、两轨 pending、Pro 预警与训练态。
func (c *VoiceAdminPredictReportCtrl) DeviceOverviewGet(ctx context.Context, req *v1.VoiceAdminPredictDeviceOverviewGetReq) (res *v1.VoiceAdminPredictDeviceOverviewGetRes, err error) {
	if err = c.requireAdmin(ctx); err != nil {
		return nil, err
	}
	deviceNo := strings.TrimSpace(req.DeviceNo)
	if deviceNo == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	ov, err := voice.LoadPredictDeviceOverview(ctx, deviceNo)
	if err != nil {
		return nil, err
	}
	accounts := make([]v1.VoiceAdminPredictDeviceOverviewAccount, 0, len(ov.Accounts))
	for _, it := range ov.Accounts {
		accounts = append(accounts, v1.VoiceAdminPredictDeviceOverviewAccount{
			WxId:          it.WxId,
			Account:       it.Account,
			EffectiveRail: it.EffectiveRail,
			ProStatus:     it.ProStatus,
		})
	}
	alerts := make([]v1.VoiceAdminPredictDeviceOverviewAlert, 0, len(ov.ProAlerts))
	for _, it := range ov.ProAlerts {
		alerts = append(alerts, v1.VoiceAdminPredictDeviceOverviewAlert{
			Level:      it.Level,
			EventId:    it.EventId,
			Code:       it.Code,
			Message:    it.Message,
			JudgedAt:   it.JudgedAt,
			MetricKind: it.MetricKind,
			TodayValue: it.TodayValue,
			UsualValue: it.UsualValue,
			Unit:       it.Unit,
		})
	}
	etas := make([]v1.PredictActiveEtaItem, 0, len(ov.ProActiveEtas))
	for _, it := range ov.ProActiveEtas {
		etas = append(etas, v1.PredictActiveEtaItem{
			RootEventId: it.RootEventId,
			LeafEventId: it.LeafEventId,
			HistoryId:   it.HistoryId,
			Title:       it.Title,
			StartAt:     it.StartAt,
			ExpectEndAt: it.ExpectEndAt,
			Reason:      it.Reason,
		})
	}
	return &v1.VoiceAdminPredictDeviceOverviewGetRes{
		Accounts:           accounts,
		AccountsTruncated:  ov.AccountsTruncated,
		BasicEvents:        mapAdminPredictEvents(ov.BasicEvents),
		ProEvents:          mapAdminPredictEvents(ov.ProEvents),
		ProAlerts:          alerts,
		ProActiveEtas:      etas,
		DisplayStatus:      ov.DisplayStatus,
		DisplayMessage:     ov.DisplayMessage,
		DisplayFailReason:  ov.DisplayFailReason,
		DisplayFailMessage: ov.DisplayFailMessage,
		DisplayFailDetail:  ov.DisplayFailDetail,
		ML: v1.VoiceAdminPredictDeviceOverviewML{
			State:                ov.ML.State,
			Reason:               ov.ML.Reason,
			Message:              ov.ML.Message,
			TrainedAt:            ov.ML.TrainedAt,
			Version:              ov.ML.Version,
			SampleCount:          ov.ML.SampleCount,
			SampleGate:           ov.ML.SampleGate,
			SampleKnown:          ov.ML.SampleKnown,
			SampleReady:          ov.ML.SampleReady,
			IntervalUpdates:      ov.ML.IntervalUpdates,
			DurationUpdates:      ov.ML.DurationUpdates,
			AmountUpdates:        ov.ML.AmountUpdates,
			LastLearnedHistoryId: ov.ML.LastLearnedHistoryId,
			LastLearnedStartTime: ov.ML.LastLearnedStartTime,
		},
	}, nil
}
