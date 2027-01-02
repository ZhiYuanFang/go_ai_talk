package v1

import "github.com/gogf/gf/v2/frame/g"

// VoiceAdminPredictDeviceOverviewGetReq Hub 管理端按 deviceNo 只读预测总览。
// 须经 voice Admin 口令（gateway 注入 X-Admin-Password）；不改写 Redis / 选用。
type VoiceAdminPredictDeviceOverviewGetReq struct {
	g.Meta   `path:"/voice/admin/api/predict/device-overview" method:"get" tags:"voice-admin" summary:"管理端-设备预测总览"`
	DeviceNo string `json:"deviceNo" in:"query" v:"required" dc:"宝宝设备号"`
}

// VoiceAdminPredictDeviceOverviewAccount 总览账号行。
type VoiceAdminPredictDeviceOverviewAccount struct {
	WxId          int64  `json:"wxId"`
	Account       string `json:"account"`
	EffectiveRail string `json:"effectiveRail" dc:"basic|pro"`
	ProStatus     string `json:"proStatus" dc:"active|inactive|unknown"`
}

// VoiceAdminPredictDeviceOverviewAlert Pro 预警项。
type VoiceAdminPredictDeviceOverviewAlert struct {
	Level      int     `json:"level"`
	EventId    int64   `json:"eventId"`
	Code       string  `json:"code"`
	Message    string  `json:"message"`
	JudgedAt   int64   `json:"judgedAt,omitempty"`
	MetricKind string  `json:"metricKind,omitempty"`
	TodayValue float64 `json:"todayValue"`
	UsualValue float64 `json:"usualValue"`
	Unit       string  `json:"unit,omitempty"`
}

// VoiceAdminPredictDeviceOverviewML 宝宝机器学习态。
type VoiceAdminPredictDeviceOverviewML struct {
	State                string `json:"state" dc:"completed|incomplete|unreachable"`
	Reason               string `json:"reason,omitempty"`
	Message              string `json:"message,omitempty" dc:"给运维看的中文说明"`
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

// VoiceAdminPredictDeviceOverviewGetRes 管理端总览响应。
type VoiceAdminPredictDeviceOverviewGetRes struct {
	Accounts           []VoiceAdminPredictDeviceOverviewAccount `json:"accounts"`
	AccountsTruncated  bool                                     `json:"accountsTruncated"`
	BasicEvents        []PredictImminentPendingEventItem        `json:"basicEvents"`
	ProEvents          []PredictImminentPendingEventItem        `json:"proEvents"`
	ProAlerts          []VoiceAdminPredictDeviceOverviewAlert   `json:"proAlerts"`
	ProActiveEtas      []PredictActiveEtaItem                   `json:"proActiveEtas"`
	DisplayStatus      string                                   `json:"displayStatus"`
	DisplayMessage     string                                   `json:"displayMessage"`
	DisplayFailReason  string                                   `json:"displayFailReason,omitempty"`
	DisplayFailMessage string                                   `json:"displayFailMessage,omitempty"`
	DisplayFailDetail  string                                   `json:"displayFailDetail,omitempty"`
	ML                 VoiceAdminPredictDeviceOverviewML        `json:"ml"`
}
