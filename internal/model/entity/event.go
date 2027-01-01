// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// Event is the golang structure for table event.
type Event struct {
	Id            int64  `json:"id"            ` //
	Name          string `json:"name"          ` // 吃奶/睡觉/尿/屎等
	EventType     string `json:"eventType"     ` // 事件类型，number: 计数，time:计时，one:一次性
	Unit          string `json:"unit"          ` // 计数单位，如 ml、次
	ExtraNames    string `json:"extraNames"    ` // name的其它表达方式
	Color         string `json:"color"         ` //
	Logo          string `json:"logo"          ` //
	ParentId      int64  `json:"parentId"      ` // 父类ID
	IsAppointment     int                   `json:"isAppointment"     ` // 1=预约事件（疫苗等；不按作息间隔预测）
	MergePredict      int                   `json:"mergePredict"      ` // 1=合并预测（仅有子根；供 Flutter 算法）
	InfluenceEventIds InfluenceEventIDList  `json:"influenceEventIds" ` // 影响本事件的事件 id 列表；空=不受其它事件影响
}
