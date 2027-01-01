package v1

import "github.com/gogf/gf/v2/frame/g"

// DevicePredictRailPutReq 已登录声明当前预测轨选用。
type DevicePredictRailPutReq struct {
	g.Meta   `path:"/device/api/predict/rail" method:"put" tags:"device" summary:"声明预测轨选用（basic|pro）"`
	DeviceNo string `json:"deviceNo" v:"required" dc:"宝宝设备号"`
	Rail     string `json:"rail" v:"required" dc:"basic 或 pro"`
}

// DevicePredictRailPutRes 选用结果。
type DevicePredictRailPutRes struct {
	Rail string `json:"rail" dc:"已持久化的选用"`
}

// DevicePredictForecastOffPutReq 已登录全量上报关闭推演根集合。
type DevicePredictForecastOffPutReq struct {
	g.Meta   `path:"/device/api/predict/forecast-off" method:"put" tags:"device" summary:"上报关闭推演根集合"`
	DeviceNo string  `json:"deviceNo" v:"required" dc:"宝宝设备号"`
	EventIds []int64 `json:"eventIds" dc:"当前关闭推演的根 eventId；空列表表示全部开启"`
}

// DevicePredictForecastOffPutRes 覆盖写入后的关闭根集合。
type DevicePredictForecastOffPutRes struct {
	EventIds []int64 `json:"eventIds" dc:"已持久化的关闭根 eventId"`
}

// DevicePredictProSnapshotGetReq 已登录读取 Pro 快照。
type DevicePredictProSnapshotGetReq struct {
	g.Meta   `path:"/device/api/predict/pro/snapshot" method:"get" tags:"device" summary:"读取 Pro 预测快照与告警"`
	DeviceNo string `json:"deviceNo" in:"query" v:"required"`
}

// DevicePredictProSnapshotGetRes Pro 快照。
type DevicePredictProSnapshotGetRes struct {
	Events        []PredictImminentPendingEventItem `json:"events"`
	Alerts        []PredictProAlertItem             `json:"alerts"`
	ActiveEtas    []PredictActiveEtaItem            `json:"activeEtas"`
	DisplayStatus string                            `json:"displayStatus"`
	Message       string                            `json:"message"`
	SampleCount   int                               `json:"sampleCount,omitempty"`
	SampleGate    int                               `json:"sampleGate,omitempty"`
}

// PredictProAlertItem 结构化告警。
type PredictProAlertItem struct {
	Level    int    `json:"level"`
	EventId  int64  `json:"eventId"`
	Code     string `json:"code"`
	Message  string `json:"message"`
	JudgedAt int64  `json:"judgedAt,omitempty"`
}

// VoiceInternalPredictProRecomputeReq CUD 后 Pro 重算。
type VoiceInternalPredictProRecomputeReq struct {
	g.Meta                `path:"/voice/internal/api/predict/pro/recompute" method:"post" tags:"voice" summary:"内部-Pro 预测重算"`
	DeviceNo              string `json:"deviceNo" v:"required"`
	CreatedNonAppointment bool   `json:"createdNonAppointment"`
}

// VoiceInternalPredictProRecomputeRes 空。
type VoiceInternalPredictProRecomputeRes struct{}

// VoiceInternalPredictProEnsureReq 开通后首训。
type VoiceInternalPredictProEnsureReq struct {
	g.Meta   `path:"/voice/internal/api/predict/pro/ensure" method:"post" tags:"voice" summary:"内部-Pro 模型确保"`
	DeviceNo string `json:"deviceNo" v:"required"`
}

// VoiceInternalPredictProEnsureRes 空。
type VoiceInternalPredictProEnsureRes struct{}

// VoiceInternalPredictProExpiryRollbackReq 到期回基础后投影与补发。
type VoiceInternalPredictProExpiryRollbackReq struct {
	g.Meta   `path:"/voice/internal/api/predict/pro/expiry-rollback" method:"post" tags:"voice" summary:"内部-Pro 到期回基础"`
	WxId     int64  `json:"wxId" v:"required"`
	DeviceNo string `json:"deviceNo"`
}

// VoiceInternalPredictProExpiryRollbackRes 空。
type VoiceInternalPredictProExpiryRollbackRes struct{}

// VoiceInternalPredictProRetrainDoneReq prediction 后台重训结束回调。
type VoiceInternalPredictProRetrainDoneReq struct {
	g.Meta   `path:"/voice/internal/api/predict/pro/retrain-done" method:"post" tags:"voice" summary:"内部-Pro 重训完成"`
	DeviceNo string `json:"deviceNo" v:"required"`
	Ok       bool   `json:"ok"`
	Reason   string `json:"reason"`
}

// VoiceInternalPredictProRetrainDoneRes 空。
type VoiceInternalPredictProRetrainDoneRes struct{}

// VoiceInternalPredictProSSEAuthReq gateway 只读判断某 wx 可否订阅 Pro SSE。
type VoiceInternalPredictProSSEAuthReq struct {
	g.Meta   `path:"/voice/internal/api/predict/pro/sse-auth" method:"get" tags:"voice" summary:"内部-Pro SSE 订阅资格"`
	WxId     int64  `json:"wxId" in:"query" v:"required"`
	DeviceNo string `json:"deviceNo" in:"query"`
}

// VoiceInternalPredictProSSEAuthRes 只读资格；不改写选用。
type VoiceInternalPredictProSSEAuthRes struct {
	Allowed bool   `json:"allowed"`
	Rail    string `json:"rail"`
}

// VoiceInternalPredictProDeviceBindingReq 只读：宝宝是否仍有有效 Pro 绑定。
type VoiceInternalPredictProDeviceBindingReq struct {
	g.Meta   `path:"/voice/internal/api/predict/pro/device-binding" method:"get" tags:"voice" summary:"内部-宝宝 Pro 绑定"`
	DeviceNo string `json:"deviceNo" in:"query" v:"required"`
}

// VoiceInternalPredictProDeviceBindingRes 只读绑定结果。
type VoiceInternalPredictProDeviceBindingRes struct {
	Bound bool `json:"bound"`
}

// VoiceInternalPredictProAfterWriteReq 写回后只补发，不写 Pro 键。
type VoiceInternalPredictProAfterWriteReq struct {
	g.Meta   `path:"/voice/internal/api/predict/pro/after-write" method:"post" tags:"voice" summary:"内部-Pro 写回后补发"`
	DeviceNo string `json:"deviceNo" v:"required"`
	WxId     int64  `json:"wxId"`
}

// VoiceInternalPredictProWritebackReq history CUD 后由 voice 取 JSON 并写回 Pro 键。
type VoiceInternalPredictProWritebackReq struct {
	g.Meta                `path:"/voice/internal/api/predict/pro/writeback" method:"post" tags:"voice" summary:"内部-Pro 写回"`
	DeviceNo              string `json:"deviceNo" v:"required"`
	Mutation              string `json:"mutation"`
	CreatedNonAppointment bool   `json:"createdNonAppointment"`
	WxId                  int64  `json:"wxId"`
	HistoryId             int64  `json:"historyId"`
	EventId               int64  `json:"eventId"`
	EventNumber           int64  `json:"eventNumber"`
	StartTime             int64  `json:"startTime"`
	EndTime               int64  `json:"endTime"`
}

// VoiceInternalPredictProWritebackRes 空。
type VoiceInternalPredictProWritebackRes struct{}

// VoiceInternalPredictProAfterWriteRes 空。
type VoiceInternalPredictProAfterWriteRes struct{}
