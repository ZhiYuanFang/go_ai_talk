package cachekit

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	// voiceClinicRatePrefix 胖宝 Clinic WS 限流；会话/摘要键已废弃，不再提供 builder。
	voiceClinicRatePrefix     = "voice:clinic:rate:"
	voiceSessionDefaultPrefix = "voice:session:"
)

// VoiceSessionKeyPrefix 可通过 VOICE_SESSION_REDIS_PREFIX 覆盖。
func VoiceSessionKeyPrefix() string {
	if p := strings.TrimSpace(os.Getenv("VOICE_SESSION_REDIS_PREFIX")); p != "" {
		return p
	}
	return voiceSessionDefaultPrefix
}

// VoiceSessionKey 设备语音会话 JSON；TTL 见 voiceChat session 配置。
func VoiceSessionKey(deviceNo string) string {
	return VoiceSessionKeyPrefix() + strings.TrimSpace(deviceNo)
}

// VoiceGuardRateKey 文本接口分钟桶限流；TTL 90s。
func VoiceGuardRateKey(deviceNo, minuteBucket string) string {
	return fmt.Sprintf("voice:guard:rate:%s:%s", deviceNo, minuteBucket)
}

// VoiceGuardIdemKey 文本幂等窗口；TTL 见 VOICE_IDEMPOTENCY_TTL。
func VoiceGuardIdemKey(deviceNo string, hash uint32) string {
	return fmt.Sprintf("voice:guard:idem:%s:%d", deviceNo, hash)
}

// VoiceClinicRateKey 诊所固定窗口限流计数（answer_done 成功后递增）。
func VoiceClinicRateKey(wxID int64) string {
	return voiceClinicRatePrefix + strconv.FormatInt(wxID, 10)
}

// CareAlertDailyKey 遗留：宝宝日护理留意列表 JSON；identifier = deviceNo:day（已不再用于短路）。
func CareAlertDailyKey(deviceNo, dayYYYYMMDD string) (string, error) {
	id := strings.TrimSpace(deviceNo) + ":" + strings.TrimSpace(dayYYYYMMDD)
	return Key(DomainVoice, "carealert", "daily", id)
}

// CareAlertDailyLockKey 生成 single-flight 分布式锁；键含 wxId+deviceNo。
func CareAlertDailyLockKey(wxID int64, deviceNo string) (string, error) {
	id := fmt.Sprintf("%d:%s", wxID, strings.TrimSpace(deviceNo))
	return Key(DomainVoice, "carealert", "lock", id)
}

// CareAlertDailyUsageKey 值得留意按用户日限计数；identifier = wxId:yyyyMMdd（Asia/Shanghai）。
func CareAlertDailyUsageKey(wxID int64, dayYYYYMMDD string) (string, error) {
	id := fmt.Sprintf("%d:%s", wxID, strings.TrimSpace(dayYYYYMMDD))
	return Key(DomainVoice, "carealert", "usage", id)
}

// GrowthTrajectoryDailyUsageKey 成长轨迹按用户日限计数；identifier = wxId:yyyyMMdd（Asia/Shanghai）。
func GrowthTrajectoryDailyUsageKey(wxID int64, dayYYYYMMDD string) (string, error) {
	id := fmt.Sprintf("%d:%s", wxID, strings.TrimSpace(dayYYYYMMDD))
	return Key(DomainVoice, "growthtraj", "daily", id)
}

// PredictImminentPendingKey 宝宝预测待发生全量列表 JSON（权威在 Redis，无 TTL，靠客户端全量替换；刷库丢失可接受）。
// identifier = deviceNo；跨 voice 同步写与延时消费读。
func PredictImminentPendingKey(deviceNo string) (string, error) {
	return Key(DomainVoice, "predict", "pending", strings.TrimSpace(deviceNo))
}

// PredictImminentSyncLockKey 同宝宝同步短锁，防并发半更新；TTL 由业务 SetNXEX 传入（秒级）。
func PredictImminentSyncLockKey(deviceNo string) (string, error) {
	return Key(DomainVoice, "predict", "synclock", strings.TrimSpace(deviceNo))
}

// PredictImminentPushedKey 同一 (deviceNo,eventId) 推送去重；TTL 由业务按 VOICE_PREDICT_IMMINENT_LEAD_SECONDS（leadSeconds，至少 1s）传入；跨 consumer 实例共享。
func PredictImminentPushedKey(deviceNo string, eventID int64) (string, error) {
	id := fmt.Sprintf("%s:%d", strings.TrimSpace(deviceNo), eventID)
	return Key(DomainVoice, "predict", "pushed", id)
}

// PredictActiveEtaKey 宝宝进行中计时 ETA 全量列表 JSON（权威在 Redis，无 TTL，靠客户端全量替换；与 imminent pending 分键）。
// identifier = deviceNo；App PUT 写、Python 经 internal GET 读。
func PredictActiveEtaKey(deviceNo string) (string, error) {
	return Key(DomainVoice, "predict", "activeeta", strings.TrimSpace(deviceNo))
}

// PredictActiveEtaSyncLockKey 同宝宝 active-eta 同步短锁，防并发半更新；TTL 由业务 SetNXEX 传入（秒级）。
func PredictActiveEtaSyncLockKey(deviceNo string) (string, error) {
	return Key(DomainVoice, "predict", "activeetasynclock", strings.TrimSpace(deviceNo))
}

// PredictImminentRateLimitKey 用户级 Imminent 扇出 1/min 闸（先到占坑）；identifier=wxId；TTL 由业务 SetNXEX 传入（通常 60s）。
// 基础轨沿用本键；Pro 轨见 PredictImminentRateLimitRailKey。
func PredictImminentRateLimitKey(wxID int64) (string, error) {
	return Key(DomainVoice, "predict", "imminentrate", strconv.FormatInt(wxID, 10))
}

// PredictProImminentPendingKey Pro 轨 imminent 全量列表；identifier=deviceNo。仅 Go 权威写入。
func PredictProImminentPendingKey(deviceNo string) (string, error) {
	return Key(DomainVoice, "predict", "propending", strings.TrimSpace(deviceNo))
}

// PredictProActiveEtaKey Pro 轨进行中 ETA；identifier=deviceNo。仅 Go 权威写入。
func PredictProActiveEtaKey(deviceNo string) (string, error) {
	return Key(DomainVoice, "predict", "proactiveeta", strings.TrimSpace(deviceNo))
}

// PredictProAlertsKey Pro 轨结构化告警 JSON；identifier=deviceNo。
func PredictProAlertsKey(deviceNo string) (string, error) {
	return Key(DomainVoice, "predict", "proalerts", strings.TrimSpace(deviceNo))
}

// PredictProDisplayKey Pro 展示快照 JSON（events/alerts/activeEtas/displayStatus/message）。
// identifier=deviceNo。与推送权威键分离；CUD 不得删除本键。
func PredictProDisplayKey(deviceNo string) (string, error) {
	return Key(DomainVoice, "predict", "prodisplay", strings.TrimSpace(deviceNo))
}

// PredictMlHistoryKey Pro/ML 专用历史窗 JSON；identifier=deviceNo。
// 去掉预约后按 startTime 最近最多 1000 条非预约；无 TTL。Go 写、Python 只读。
func PredictMlHistoryKey(deviceNo string) (string, error) {
	return Key(DomainVoice, "predict", "mlhistory", strings.TrimSpace(deviceNo))
}

// PredictForecastOffKey 按宝宝关闭推演的根 eventId JSON 数组；identifier=deviceNo。
// 无 TTL。键缺失表示全部根推演开启。Go 覆盖写入，Python deliver 只读。
func PredictForecastOffKey(deviceNo string) (string, error) {
	return Key(DomainVoice, "predict", "forecastoff", strings.TrimSpace(deviceNo))
}

// PredictRailChoiceKey 某 wx 当前预测轨选用 basic|pro；identifier=wxId。无记录默认 basic。
func PredictRailChoiceKey(wxID int64) (string, error) {
	return Key(DomainVoice, "predict", "rail", strconv.FormatInt(wxID, 10))
}

// PredictImminentPushedRailKey 按 (wxId, rail, eventId) 去重；TTL 由业务按 leadSeconds 传入。
func PredictImminentPushedRailKey(wxID int64, rail string, eventID int64) (string, error) {
	id := fmt.Sprintf("%d:%s:%d", wxID, strings.TrimSpace(rail), eventID)
	return Key(DomainVoice, "predict", "pushedrail", id)
}

// PredictImminentRateLimitRailKey 按 (wxId, rail) 的 1 分钟闸。
func PredictImminentRateLimitRailKey(wxID int64, rail string) (string, error) {
	id := fmt.Sprintf("%d:%s", wxID, strings.TrimSpace(rail))
	return Key(DomainVoice, "predict", "imminentraterail", id)
}

// PredictImminentActivitySlotKey 每用户 Imminent Live Activity 单槽跟踪（存 activityId）；identifier=wxId；无固定 TTL，靠 end/清场删除。
func PredictImminentActivitySlotKey(wxID int64) (string, error) {
	return Key(DomainVoice, "predict", "imminentact", strconv.FormatInt(wxID, 10))
}

// PredictTimingActivitySlotKey Timing Live Activity 跟踪；identifier=deviceNo:historyId；无固定 TTL，闭合时删除。
func PredictTimingActivitySlotKey(deviceNo string, historyID int64) (string, error) {
	id := fmt.Sprintf("%s:%d", strings.TrimSpace(deviceNo), historyID)
	return Key(DomainVoice, "predict", "timingact", id)
}
