package voicectrl

import (
	"context"
	"strings"

	v1 "hello/api/v1"
	"hello/internal/services/voice"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
)

// VoicePredictProInternalCtrl Pro 内部重算（须 InternalSecretMiddleware）。
type VoicePredictProInternalCtrl struct{}

// NewVoicePredictProInternalCtrl 构造。
func NewVoicePredictProInternalCtrl() *VoicePredictProInternalCtrl {
	return &VoicePredictProInternalCtrl{}
}

// Recompute POST /voice/internal/api/predict/pro/recompute — 异步写回 Pro 键。
func (c *VoicePredictProInternalCtrl) Recompute(ctx context.Context, req *v1.VoiceInternalPredictProRecomputeReq) (*v1.VoiceInternalPredictProRecomputeRes, error) {
	_ = c
	voice.NotifyPredictProRecompute(ctx, strings.TrimSpace(req.DeviceNo), req.CreatedNonAppointment)
	return &v1.VoiceInternalPredictProRecomputeRes{}, nil
}

// Ensure POST /voice/internal/api/predict/pro/ensure — 异步取数并写回。
func (c *VoicePredictProInternalCtrl) Ensure(ctx context.Context, req *v1.VoiceInternalPredictProEnsureReq) (*v1.VoiceInternalPredictProEnsureRes, error) {
	_ = c
	deviceNo := strings.TrimSpace(req.DeviceNo)
	if deviceNo == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	voice.NotifyPredictProDeliver(ctx, deviceNo, "ensure", false, 0)
	return &v1.VoiceInternalPredictProEnsureRes{}, nil
}

// ExpiryRollback POST /voice/internal/api/predict/pro/expiry-rollback
func (c *VoicePredictProInternalCtrl) ExpiryRollback(ctx context.Context, req *v1.VoiceInternalPredictProExpiryRollbackReq) (*v1.VoiceInternalPredictProExpiryRollbackRes, error) {
	_ = c
	deviceNo := strings.TrimSpace(req.DeviceNo)
	voice.ApplyPredictProExpiryRollback(ctx, deviceNo, req.WxId)
	return &v1.VoiceInternalPredictProExpiryRollbackRes{}, nil
}

// RetrainDone POST /voice/internal/api/predict/pro/retrain-done — 异步重训成功后二次写回。
func (c *VoicePredictProInternalCtrl) RetrainDone(ctx context.Context, req *v1.VoiceInternalPredictProRetrainDoneReq) (*v1.VoiceInternalPredictProRetrainDoneRes, error) {
	_ = c
	deviceNo := strings.TrimSpace(req.DeviceNo)
	if deviceNo == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	if !req.Ok {
		return &v1.VoiceInternalPredictProRetrainDoneRes{}, nil
	}
	if !voice.DeviceHasActivePredictProBinding(ctx, deviceNo) {
		return &v1.VoiceInternalPredictProRetrainDoneRes{}, nil
	}
	voice.StartPredictProWriteback(voice.PredictProWriteReq{
		DeviceNo: deviceNo,
		Mutation: "retrain",
	})
	return &v1.VoiceInternalPredictProRetrainDoneRes{}, nil
}

// DeviceBinding GET /voice/internal/api/predict/pro/device-binding
func (c *VoicePredictProInternalCtrl) DeviceBinding(ctx context.Context, req *v1.VoiceInternalPredictProDeviceBindingReq) (*v1.VoiceInternalPredictProDeviceBindingRes, error) {
	_ = c
	return &v1.VoiceInternalPredictProDeviceBindingRes{
		Bound: voice.DeviceHasActivePredictProBinding(ctx, strings.TrimSpace(req.DeviceNo)),
	}, nil
}

// AfterWrite POST /voice/internal/api/predict/pro/after-write
func (c *VoicePredictProInternalCtrl) AfterWrite(ctx context.Context, req *v1.VoiceInternalPredictProAfterWriteReq) (*v1.VoiceInternalPredictProAfterWriteRes, error) {
	_ = c
	voice.ApplyPredictProAfterWrite(ctx, strings.TrimSpace(req.DeviceNo), req.WxId)
	return &v1.VoiceInternalPredictProAfterWriteRes{}, nil
}

// Writeback POST /voice/internal/api/predict/pro/writeback — history CUD 后异步写回。
func (c *VoicePredictProInternalCtrl) Writeback(ctx context.Context, req *v1.VoiceInternalPredictProWritebackReq) (*v1.VoiceInternalPredictProWritebackRes, error) {
	_ = c
	deviceNo := strings.TrimSpace(req.DeviceNo)
	if deviceNo == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	voice.NotifyPredictProWriteback(voice.PredictProWriteReq{
		DeviceNo:              deviceNo,
		Mutation:              req.Mutation,
		CreatedNonAppointment: req.CreatedNonAppointment,
		WxID:                  req.WxId,
		HistoryID:             req.HistoryId,
		EventID:               req.EventId,
		EventNumber:           req.EventNumber,
		StartTime:             req.StartTime,
		EndTime:               req.EndTime,
	})
	return &v1.VoiceInternalPredictProWritebackRes{}, nil
}

// SSEAuth GET /voice/internal/api/predict/pro/sse-auth
func (c *VoicePredictProInternalCtrl) SSEAuth(ctx context.Context, req *v1.VoiceInternalPredictProSSEAuthReq) (*v1.VoiceInternalPredictProSSEAuthRes, error) {
	_ = c
	if req.WxId <= 0 {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "wxId 不能为空")
	}
	rail, _ := voice.PeekEffectivePredictRail(ctx, req.WxId)
	return &v1.VoiceInternalPredictProSSEAuthRes{
		Allowed: rail == voice.PredictRailPro,
		Rail:    rail,
	}, nil
}
