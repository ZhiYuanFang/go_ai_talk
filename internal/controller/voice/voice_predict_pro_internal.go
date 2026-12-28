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

// Recompute POST /voice/internal/api/predict/pro/recompute
func (c *VoicePredictProInternalCtrl) Recompute(ctx context.Context, req *v1.VoiceInternalPredictProRecomputeReq) (*v1.VoiceInternalPredictProRecomputeRes, error) {
	_ = c
	if err := voice.RecomputePredictPro(ctx, strings.TrimSpace(req.DeviceNo), req.CreatedNonAppointment); err != nil {
		return nil, err
	}
	return &v1.VoiceInternalPredictProRecomputeRes{}, nil
}

// Ensure POST /voice/internal/api/predict/pro/ensure
func (c *VoicePredictProInternalCtrl) Ensure(ctx context.Context, req *v1.VoiceInternalPredictProEnsureReq) (*v1.VoiceInternalPredictProEnsureRes, error) {
	_ = c
	deviceNo := strings.TrimSpace(req.DeviceNo)
	if deviceNo == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	if err := voice.EnsurePredictProModel(ctx, deviceNo); err != nil {
		return nil, err
	}
	return &v1.VoiceInternalPredictProEnsureRes{}, nil
}

// ExpiryRollback POST /voice/internal/api/predict/pro/expiry-rollback
func (c *VoicePredictProInternalCtrl) ExpiryRollback(ctx context.Context, req *v1.VoiceInternalPredictProExpiryRollbackReq) (*v1.VoiceInternalPredictProExpiryRollbackRes, error) {
	_ = c
	deviceNo := strings.TrimSpace(req.DeviceNo)
	voice.ApplyPredictProExpiryRollback(ctx, deviceNo, req.WxId)
	return &v1.VoiceInternalPredictProExpiryRollbackRes{}, nil
}

// RetrainDone POST /voice/internal/api/predict/pro/retrain-done
func (c *VoicePredictProInternalCtrl) RetrainDone(ctx context.Context, req *v1.VoiceInternalPredictProRetrainDoneReq) (*v1.VoiceInternalPredictProRetrainDoneRes, error) {
	_ = c
	if err := voice.HandlePredictProRetrainDone(ctx, strings.TrimSpace(req.DeviceNo), req.Ok, req.Reason); err != nil {
		return nil, err
	}
	return &v1.VoiceInternalPredictProRetrainDoneRes{}, nil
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
