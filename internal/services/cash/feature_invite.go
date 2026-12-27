package cash

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	deviceclient "hello/internal/clients/device"
	ucgclient "hello/internal/clients/ucg"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
)

// EnsureInviteCode 为 owner 确保一用户一码（幂等）；码存 cash，不写 wx。
// Returns: code；Side Effects: 可能 INSERT feature_invite_code。
func EnsureInviteCode(ctx context.Context, ownerWxID int64) (string, error) {
	if ownerWxID <= 0 {
		return "", gerror.NewCode(gcode.CodeInvalidParameter, "ownerWxId 无效")
	}
	var row struct {
		Code string `json:"code"`
	}
	// 邀请码可能尚未创建，空集正常；One+IsEmpty 禁止 Scan ErrNoRows。
	one, err := g.DB().Model("feature_invite_code").Ctx(ctx).Where("owner_wx_id", ownerWxID).One()
	if err != nil {
		return "", err
	}
	if !one.IsEmpty() {
		if err = one.Struct(&row); err != nil {
			return "", err
		}
	}
	if strings.TrimSpace(row.Code) != "" {
		return row.Code, nil
	}
	now := time.Now().Unix()
	for i := 0; i < 8; i++ {
		code, err := genInviteCode()
		if err != nil {
			return "", err
		}
		_, err = g.DB().Model("feature_invite_code").Ctx(ctx).Data(g.Map{
			"code": code, "owner_wx_id": ownerWxID,
			"expires_at": 0, "max_redemptions": 0, "redeemed_count": 0,
			"grant_duration_days": 0, "status": 1,
			"created_at": now, "updated_at": now,
		}).Insert()
		if err == nil {
			return code, nil
		}
		// 唯一冲突重试（码碰撞或并发双插 owner）。
		one, err = g.DB().Model("feature_invite_code").Ctx(ctx).Where("owner_wx_id", ownerWxID).One()
		if err != nil {
			return "", err
		}
		if !one.IsEmpty() {
			if err = one.Struct(&row); err != nil {
				return "", err
			}
		}
		if strings.TrimSpace(row.Code) != "" {
			return row.Code, nil
		}
	}
	return "", gerror.NewCode(gcode.CodeInternalError, "生成邀请码失败")
}

func genInviteCode() (string, error) {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return strings.ToUpper(hex.EncodeToString(b)), nil
}

// InviteMine 我的邀请码与获客数（懒 Ensure）。
type InviteMine struct {
	Code          string `json:"code"`
	RedeemedCount int    `json:"redeemedCount"`
}

// GetInviteMine 读取或创建当前用户邀请码。
func GetInviteMine(ctx context.Context, ownerWxID int64) (*InviteMine, error) {
	code, err := EnsureInviteCode(ctx, ownerWxID)
	if err != nil {
		return nil, err
	}
	var row struct {
		RedeemedCount int `json:"redeemed_count"`
	}
	one, err := g.DB().Model("feature_invite_code").Ctx(ctx).Where("code", code).One()
	if err != nil {
		return nil, err
	}
	if !one.IsEmpty() {
		if err = one.Struct(&row); err != nil {
			return nil, err
		}
	}
	return &InviteMine{Code: code, RedeemedCount: row.RedeemedCount}, nil
}

// InviteeRow 成功使用我码的用户。
type InviteeRow struct {
	WxId       int64  `json:"wxId"`
	Nickname   string `json:"nickname"`
	RedeemedAt int64  `json:"redeemedAt"`
}

// ListInviteInvitees 按码主人列出成功兑换者（昵称经 ucg 批量 profile）。
func ListInviteInvitees(ctx context.Context, ownerWxID int64) ([]InviteeRow, error) {
	if ownerWxID <= 0 {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "wxId 无效")
	}
	type redT struct {
		RedeemerWxId int64 `json:"redeemer_wx_id"`
		RedeemedAt   int64 `json:"redeemed_at"`
	}
	var reds []redT
	err := g.DB().Model("feature_invite_redemption").Ctx(ctx).
		Where("owner_wx_id", ownerWxID).
		OrderDesc("redeemed_at").
		Scan(&reds)
	if err != nil {
		return nil, err
	}
	// 同一 redeemer 多次兑不同功能时合并：按人去重保留首次。
	seen := map[int64]struct{}{}
	ids := make([]int64, 0)
	ordered := make([]redT, 0)
	for _, r := range reds {
		if _, ok := seen[r.RedeemerWxId]; ok {
			continue
		}
		seen[r.RedeemerWxId] = struct{}{}
		ids = append(ids, r.RedeemerWxId)
		ordered = append(ordered, r)
	}
	nicks, _ := ucgclient.FetchUcgNicknames(ctx, ids)
	out := make([]InviteeRow, 0, len(ordered))
	for _, r := range ordered {
		nick := nicks[r.RedeemerWxId]
		if nick == "" {
			nick = "用户"
		}
		out = append(out, InviteeRow{WxId: r.RedeemerWxId, Nickname: nick, RedeemedAt: r.RedeemedAt})
	}
	return out, nil
}

// RedeemInviteCode 邀请码兑换单功能。
//
// 规则：同宝宝禁兑（主人当前 device_no 与兑换者相同且均非空）；人×码×功能仅一次；
// InviteOncePerUser（care+growth）：人×功能任意码仅一次；经 ActivateFeature 邀请 7d；
// 开通主体按 feature_def.activation_subject。已取消自用禁兑（同 wx 异机可兑自己的码）。
// 不恢复：一家锁定、InviteOncePerDevice。
func RedeemInviteCode(ctx context.Context, redeemerWxID int64, deviceNo, code, featureID string) error {
	code = strings.TrimSpace(code)
	featureID = strings.TrimSpace(featureID)
	deviceNo = strings.TrimSpace(deviceNo)
	if redeemerWxID <= 0 {
		return gerror.NewCode(gcode.CodeInvalidParameter, "缺少账号 wxId")
	}
	if deviceNo == "" || code == "" || featureID == "" {
		return gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo/code/featureId 不能为空")
	}

	var peek struct {
		Code      string `json:"code"`
		OwnerWxId int64  `json:"owner_wx_id"`
		Status    int    `json:"status"`
	}
	peekOne, err := g.DB().Model("feature_invite_code").Ctx(ctx).Where("code", code).One()
	if err != nil {
		return err
	}
	if !peekOne.IsEmpty() {
		if err = peekOne.Struct(&peek); err != nil {
			return err
		}
	}
	if peek.Code == "" || peek.Status != 1 {
		return gerror.NewCode(gcode.CodeInvalidParameter, "邀请码无效或已停用")
	}
	// peek 阶段同宝宝闸（与 TX 内双检对齐旧自用结构）。
	if err := rejectSameBabyInvite(ctx, peek.OwnerWxId, deviceNo); err != nil {
		return err
	}

	now := time.Now().Unix()
	var ownerWxID int64
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var codeRow struct {
			Code          string `json:"code"`
			OwnerWxId     int64  `json:"owner_wx_id"`
			RedeemedCount int    `json:"redeemed_count"`
			Status        int    `json:"status"`
		}
		codeOne, err := tx.Model("feature_invite_code").Ctx(ctx).Where("code", code).LockUpdate().One()
		if err != nil {
			return err
		}
		if codeOne.IsEmpty() {
			return gerror.NewCode(gcode.CodeInvalidParameter, "邀请码无效或已停用")
		}
		if err = codeOne.Struct(&codeRow); err != nil {
			return err
		}
		if codeRow.Code == "" || codeRow.Status != 1 {
			return gerror.NewCode(gcode.CodeInvalidParameter, "邀请码无效或已停用")
		}
		// TX 内再查主人当前绑机，防 peek 后换绑竞态。
		if err := rejectSameBabyInvite(ctx, codeRow.OwnerWxId, deviceNo); err != nil {
			return err
		}
		ownerWxID = codeRow.OwnerWxId

		// 人×码×功能去重。
		n, err := tx.Model("feature_invite_feature_grant").Ctx(ctx).
			Where("redeemer_wx_id", redeemerWxID).
			Where("code", code).
			Where("feature_id", featureID).Count()
		if err != nil {
			return err
		}
		if n > 0 {
			return gerror.NewCode(gcode.CodeInvalidParameter, "该邀请码已用于开通此功能")
		}

		var def struct {
			FeatureId     string `json:"feature_id"`
			UnlockMethods string `json:"unlock_methods"`
			Status        int    `json:"status"`
		}
		defOne, err := tx.Model("feature_def").Ctx(ctx).Where("feature_id", featureID).One()
		if err != nil {
			return err
		}
		if !defOne.IsEmpty() {
			if err = defOne.Struct(&def); err != nil {
				return err
			}
		}
		if def.FeatureId == "" || def.Status != 1 || !strings.Contains(def.UnlockMethods, UnlockMethodInviteCode) {
			return gerror.NewCode(gcode.CodeInvalidParameter, "功能不支持邀请码开通")
		}
		// 预测 Pro：邀请开通前须喂养资格合格（事务外已校验亦可；此处再拦）。
		if featureID == FeatureIDPredictCapabilityPro {
			if err := RequirePredictProFeedingQualified(ctx, deviceNo); err != nil {
				return err
			}
		}

		// care/growth/预测：同一人对本功能邀请仅一次（跨任意邀请码）。
		if InviteOncePerUser(featureID) {
			un, err := tx.Model("feature_invite_feature_grant").Ctx(ctx).
				Where("redeemer_wx_id", redeemerWxID).
				Where("feature_id", featureID).Count()
			if err != nil {
				return err
			}
			if un > 0 {
				return gerror.NewCode(gcode.CodeInvalidParameter, "该账号已使用过邀请码开通此功能")
			}
		}

		subjType, subjKey, sErr := ResolveActivateSubject(ctx, featureID, deviceNo, redeemerWxID)
		if sErr != nil {
			return sErr
		}
		if err := ActivateFeature(ctx, ActivateFeatureRequest{
			FeatureID:   featureID,
			SubjectType: subjType,
			SubjectKey:  subjKey,
			Channel:     UnlockMethodInviteCode,
			ChannelRef:  code,
			ActorWxID:   redeemerWxID,
		}); err != nil {
			return err
		}

		_, err = tx.Model("feature_invite_feature_grant").Ctx(ctx).Data(g.Map{
			"redeemer_wx_id": redeemerWxID,
			"feature_id":     featureID,
			"code":           code,
			"device_no":      deviceNo,
			"redeemed_at":    now,
		}).Insert()
		if err != nil {
			return err
		}
		_, err = tx.Model("feature_invite_redemption").Ctx(ctx).Data(g.Map{
			"code": code, "owner_wx_id": codeRow.OwnerWxId, "redeemer_wx_id": redeemerWxID,
			"device_no": deviceNo, "feature_id": featureID, "redeemed_at": now,
		}).Insert()
		if err != nil {
			return err
		}
		_, err = tx.Model("feature_invite_code").Ctx(ctx).Where("code", code).Data(g.Map{
			"redeemed_count": codeRow.RedeemedCount + 1,
			"updated_at":     now,
		}).Update()
		return err
	})
	if err != nil {
		return err
	}
	if featureID == FeatureIDPredictCapabilityPro {
		ensurePredictProModelAfterUnlock(ctx, deviceNo)
	}
	// 获客原力：兑码成功后尽力加分，失败不回滚开通。
	if ownerWxID > 0 {
		if ferr := ucgclient.NotifyUcgInviteAcquisition(ctx, ownerWxID, code); ferr != nil {
			glog.Warningf(ctx, "[cash-invite] ucg force acquire failed owner=%d code=%s err=%v", ownerWxID, code, ferr)
		}
	}
	return nil
}

// rejectSameBabyInvite 同宝宝禁兑：经 device 契约查主人当前绑机；失败 fail-closed；
// 主人与兑换者 device_no 均非空且相等则拒绝。主人未绑机（空串）不因本规则拒绝。
//
// Args:
//   - ownerWxID: 邀请码主人 wx 主键
//   - redeemerDeviceNo: 兑换者请求头设备号（已 trim，调用方保证非空）
//
// Returns: 应拒绝时返回带业务文案的 error；通过返回 nil。
func rejectSameBabyInvite(ctx context.Context, ownerWxID int64, redeemerDeviceNo string) error {
	if ownerWxID <= 0 {
		return gerror.NewCode(gcode.CodeInvalidParameter, "邀请码无效或已停用")
	}
	ownerDeviceNo, err := deviceclient.FetchDeviceNoByWxID(ctx, ownerWxID)
	if err != nil {
		// device 不可达时不放行，避免同机误兑。
		return gerror.NewCode(gcode.CodeInternalError, "暂时无法校验邀请码，请稍后重试")
	}
	ownerDeviceNo = strings.TrimSpace(ownerDeviceNo)
	redeemerDeviceNo = strings.TrimSpace(redeemerDeviceNo)
	if ownerDeviceNo != "" && redeemerDeviceNo != "" && ownerDeviceNo == redeemerDeviceNo {
		return gerror.NewCode(gcode.CodeInvalidParameter, "不可使用同一宝宝下其他账号的邀请码")
	}
	return nil
}
