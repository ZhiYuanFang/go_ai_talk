package v1

import (
	"encoding/json"

	"github.com/gogf/gf/v2/frame/g"
)

// PredictImminentPendingEventItem 客户端上报的单条待发生预测节点。
// expect* 为可选（omitempty）：胜出用量/用时结构化字段，供到点推送追加「约」后缀；非法时服务端仅发基句。
// parentEventName：可选根事件字典名，供 Python 意图反推；缺省兼容旧客户端。
// expectLeafTitle：历史客户端可能仍传；本契约不绑定该字段（静默忽略，不落库/不进推送）。
type PredictImminentPendingEventItem struct {
	EventId           int64           `json:"eventId" v:"required|min:1" dc:"叶子事件 ID；无子时为该根自身"`
	NextAt            int64           `json:"nextAt" v:"required|min:1" dc:"下次发生 unix 秒"`
	Title             string          `json:"title" dc:"展示名；空则服务端到点不发可见推送"`
	ParentEventName   string          `json:"parentEventName,omitempty" dc:"根事件字典 name；空=无父；供意图反推"`
	ExpectKind        string          `json:"expectKind,omitempty" dc:"duration|amount；胜出线种类"`
	ExpectDurationSec int64           `json:"expectDurationSec,omitempty" dc:"预计用时秒；kind=duration 且 >0 时有效"`
	ExpectAmount      float64         `json:"expectAmount,omitempty" dc:"预计用量；kind=amount 且 >0 时有效"`
	ExpectUnit        string          `json:"expectUnit,omitempty" dc:"用量单位，如毫升；可空"`
	MissedTips        []int64         `json:"missedTips,omitempty" dc:"最近漏记猜点 unix 秒，最多 3 个"`
	LeafEventId       int64           `json:"leafEventId,omitempty" dc:"叶子 eventId，过渡期可与 eventId 相同"`
	RootEventId       int64           `json:"rootEventId,omitempty" dc:"所属根事件 ID；分组与关推演用"`
	LastStart         int64           `json:"lastStart,omitempty" dc:"该叶子最近发生 unix 秒"`
	Reason            json.RawMessage `json:"reason,omitempty" dc:"Pro 预测原因；pending 不要求携带"`
}

// DevicePredictImminentPendingPutReq 全量替换宝宝待发生预测列表（最后写入赢）。
// 客户端：孪生仓 Flutter 在每次预测更新后调用；须登录且 deviceNo 与会话绑机一致。
// 离线推送依赖用户已 POST /app/api/push/register。
type DevicePredictImminentPendingPutReq struct {
	g.Meta   `path:"/device/api/predict/imminent/pending" method:"put" tags:"device" summary:"全量同步预测临近待办（Redis）"`
	DeviceNo string                            `json:"deviceNo" v:"required" dc:"宝宝设备号"`
	Events   []PredictImminentPendingEventItem `json:"events" dc:"待发生全量列表；空数组清空"`
}

// DevicePredictImminentPendingPutRes 同步结果。
type DevicePredictImminentPendingPutRes struct {
	Count int `json:"count" dc:"写入条数"`
}

// VoiceInternalPredictImminentPendingGetReq 内部按 deviceNo 读取 imminent 待办（供 Python）。
// 须经 voice internal 密钥中间件；缺键返回空 events。
type VoiceInternalPredictImminentPendingGetReq struct {
	g.Meta   `path:"/voice/internal/api/predict/imminent/pending" method:"get" tags:"voice" summary:"内部-预测临近待办列表"`
	DeviceNo string `json:"deviceNo" in:"query" v:"required" dc:"宝宝设备号"`
	WxId     int64  `json:"wxId" in:"query" dc:"可选；有正值时按该 wx 已存选用选轨"`
}

// VoiceInternalPredictImminentPendingGetRes 内部读响应；字段与 App PUT events 条目对齐。
type VoiceInternalPredictImminentPendingGetRes struct {
	Events []PredictImminentPendingEventItem `json:"events" dc:"当前待办列表；无键时为空数组"`
}

// VoiceAdminPredictImminentPendingGetReq Hub 管理端按 deviceNo 只读 imminent 待办。
// 须经 voice Admin 口令（gateway 注入 X-Admin-Password）；缺键返回空 events；不改写 Redis。
type VoiceAdminPredictImminentPendingGetReq struct {
	g.Meta   `path:"/voice/admin/api/predict/imminent/pending" method:"get" tags:"voice-admin" summary:"管理端-预测临近待办列表"`
	DeviceNo string `json:"deviceNo" in:"query" v:"required" dc:"宝宝设备号"`
}

// VoiceAdminPredictImminentPendingGetRes 管理端读响应；字段与 App PUT / internal GET 对齐。
type VoiceAdminPredictImminentPendingGetRes struct {
	Events []PredictImminentPendingEventItem `json:"events" dc:"当前待办列表；无键时为空数组"`
}
