// Hub 设备预测总览：只读聚合账号在用版本、两轨 Redis、Pro 预警与机器学习态。
// 不改写选用、不 Refresh、不 Train/Infer。
package voice

import (
	"context"
	"strings"

	deviceclient "hello/internal/clients/device"
	predictionclient "hello/internal/clients/prediction"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/glog"
)

const (
	// PredictMLStateCompleted 已有可用在线模型。
	PredictMLStateCompleted = "completed"
	// PredictMLStateIncomplete 尚无可用在线模型。
	PredictMLStateIncomplete = "incomplete"
	// PredictMLStateUnreachable prediction 只读查询失败。
	PredictMLStateUnreachable = "unreachable"
)

// PredictDeviceOverviewAccount 总览账号行。
type PredictDeviceOverviewAccount struct {
	WxId          int64  `json:"wxId"`
	Account       string `json:"account"`
	EffectiveRail string `json:"effectiveRail"`
	ProStatus     string `json:"proStatus"`
}

// PredictDeviceOverviewML 宝宝机器学习态。
type PredictDeviceOverviewML struct {
	State     string `json:"state"`
	Reason    string `json:"reason,omitempty"`
	TrainedAt int64  `json:"trainedAt,omitempty"`
	Version   int    `json:"version,omitempty"`
}

// PredictDeviceOverview 设备预测总览。
type PredictDeviceOverview struct {
	Accounts          []PredictDeviceOverviewAccount `json:"accounts"`
	AccountsTruncated bool                           `json:"accountsTruncated"`
	BasicEvents       []PredictImminentPendingItem   `json:"basicEvents"`
	ProEvents         []PredictImminentPendingItem   `json:"proEvents"`
	ProAlerts         []PredictProAlert              `json:"proAlerts"`
	ML                PredictDeviceOverviewML        `json:"ml"`
}

func mapPredictMLStatus(st *predictionclient.StatusResult, err error) PredictDeviceOverviewML {
	if err != nil || st == nil {
		return PredictDeviceOverviewML{State: PredictMLStateUnreachable, Reason: "unreachable"}
	}
	if st.Trained {
		return PredictDeviceOverviewML{
			State:     PredictMLStateCompleted,
			TrainedAt: st.TrainedAt,
			Version:   st.Version,
		}
	}
	reason := strings.TrimSpace(st.Reason)
	if reason == "" {
		reason = "no_model"
	}
	return PredictDeviceOverviewML{
		State:     PredictMLStateIncomplete,
		Reason:    reason,
		TrainedAt: st.TrainedAt,
		Version:   st.Version,
	}
}

// LoadPredictDeviceOverview 只读聚合 Hub 总览。Pro 空列表不回填基础轨。
func LoadPredictDeviceOverview(ctx context.Context, deviceNo string) (*PredictDeviceOverview, error) {
	deviceNo = strings.TrimSpace(deviceNo)
	if deviceNo == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	basic, err := LoadPredictImminentPending(ctx, deviceNo)
	if err != nil {
		return nil, err
	}
	pro, err := LoadPredictProImminentPending(ctx, deviceNo)
	if err != nil {
		return nil, err
	}
	alerts := LoadPredictProAlerts(ctx, deviceNo)
	if basic == nil {
		basic = []PredictImminentPendingItem{}
	}
	if pro == nil {
		pro = []PredictImminentPendingItem{}
	}
	if alerts == nil {
		alerts = []PredictProAlert{}
	}

	rows, truncated, listErr := deviceclient.RemoteListBabyWxAccountsByDeviceNo(ctx, deviceNo)
	if listErr != nil {
		return nil, listErr
	}
	accounts := make([]PredictDeviceOverviewAccount, 0, len(rows))
	for _, row := range rows {
		rail, proStatus := PeekEffectivePredictRail(ctx, row.WxId)
		accounts = append(accounts, PredictDeviceOverviewAccount{
			WxId:          row.WxId,
			Account:       row.Account,
			EffectiveRail: rail,
			ProStatus:     proStatus,
		})
	}

	st, stErr := predictionclient.Status(ctx, deviceNo)
	if stErr != nil {
		glog.Warningf(ctx, "[predict-overview] status_err deviceNoLen=%d err=%v", len(deviceNo), stErr)
	}

	return &PredictDeviceOverview{
		Accounts:          accounts,
		AccountsTruncated: truncated,
		BasicEvents:       basic,
		ProEvents:         pro,
		ProAlerts:         alerts,
		ML:                mapPredictMLStatus(st, stErr),
	}, nil
}
