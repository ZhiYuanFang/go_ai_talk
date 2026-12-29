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
	State                string `json:"state"`
	Reason               string `json:"reason,omitempty"`
	Message              string `json:"message,omitempty"`
	TrainedAt            int64  `json:"trainedAt,omitempty"`
	Version              int    `json:"version,omitempty"`
	SampleCount          int    `json:"sampleCount"`
	SampleGate           int    `json:"sampleGate,omitempty"`
	SampleKnown          bool   `json:"sampleKnown"`
	SampleReady          bool   `json:"sampleReady"`
	IntervalUpdates      int    `json:"intervalUpdates"`
	DurationUpdates      int    `json:"durationUpdates"`
	AmountUpdates        int    `json:"amountUpdates"`
	LastLearnedHistoryId int    `json:"lastLearnedHistoryId,omitempty"`
	LastLearnedStartTime int64  `json:"lastLearnedStartTime,omitempty"`
}

// PredictDeviceOverview 设备预测总览。
type PredictDeviceOverview struct {
	Accounts           []PredictDeviceOverviewAccount `json:"accounts"`
	AccountsTruncated  bool                           `json:"accountsTruncated"`
	BasicEvents        []PredictImminentPendingItem   `json:"basicEvents"`
	ProEvents          []PredictImminentPendingItem   `json:"proEvents"`
	ProAlerts          []PredictProAlert              `json:"proAlerts"`
	ProActiveEtas      []PredictActiveEtaItem         `json:"proActiveEtas"`
	DisplayStatus      string                         `json:"displayStatus"`
	DisplayMessage     string                         `json:"displayMessage"`
	DisplayFailReason  string                         `json:"displayFailReason,omitempty"`
	DisplayFailMessage string                         `json:"displayFailMessage,omitempty"`
	DisplayFailDetail  string                         `json:"displayFailDetail,omitempty"`
	ML                 PredictDeviceOverviewML        `json:"ml"`
}

func mapPredictMLStatus(st *predictionclient.StatusResult, err error) PredictDeviceOverviewML {
	if err != nil || st == nil {
		return PredictDeviceOverviewML{
			State:   PredictMLStateUnreachable,
			Reason:  "unreachable",
			Message: "预测服务暂时不可达",
		}
	}
	out := PredictDeviceOverviewML{
		Reason:               strings.TrimSpace(st.Reason),
		Message:              strings.TrimSpace(st.Message),
		TrainedAt:            st.TrainedAt,
		Version:              st.Version,
		SampleCount:          st.SampleCount,
		SampleGate:           st.SampleGate,
		SampleKnown:          st.SampleKnown,
		SampleReady:          st.SampleReady,
		IntervalUpdates:      st.IntervalUpdates,
		DurationUpdates:      st.DurationUpdates,
		AmountUpdates:        st.AmountUpdates,
		LastLearnedHistoryId: st.LastLearnedHistoryId,
		LastLearnedStartTime: int64(st.LastLearnedStartTime),
	}
	if st.Trained {
		out.State = PredictMLStateCompleted
		if out.Message == "" {
			out.Message = "机器学习已完成"
		}
		return out
	}
	out.State = PredictMLStateIncomplete
	if out.Reason == "" {
		out.Reason = "no_model"
	}
	if out.Message == "" {
		out.Message = "机器学习未完成"
	}
	return out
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
	disp, err := LoadPredictProDisplay(ctx, deviceNo)
	if err != nil {
		return nil, err
	}
	pro := disp.Events
	alerts := disp.Alerts
	etas := disp.ActiveEtas
	if basic == nil {
		basic = []PredictImminentPendingItem{}
	}
	if pro == nil {
		pro = []PredictImminentPendingItem{}
	}
	if alerts == nil {
		alerts = []PredictProAlert{}
	}
	if etas == nil {
		etas = []PredictActiveEtaItem{}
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

	out := &PredictDeviceOverview{
		Accounts:          accounts,
		AccountsTruncated: truncated,
		BasicEvents:       basic,
		ProEvents:         pro,
		ProAlerts:         alerts,
		ProActiveEtas:     etas,
		DisplayStatus:     disp.DisplayStatus,
		DisplayMessage:    disp.Message,
		ML:                mapPredictMLStatus(st, stErr),
	}
	fillOverviewDisplayFail(out, disp)
	return out, nil
}

func fillOverviewDisplayFail(out *PredictDeviceOverview, disp PredictProDisplay) {
	if out == nil {
		return
	}
	if strings.TrimSpace(disp.DisplayStatus) != PredictProDisplayFailed {
		out.DisplayFailReason = ""
		out.DisplayFailMessage = ""
		out.DisplayFailDetail = ""
		return
	}
	out.DisplayFailReason = disp.DisplayFailReason
	out.DisplayFailMessage = disp.DisplayFailMessage
	out.DisplayFailDetail = disp.DisplayFailDetail
}
