// 预测事项临近离线提醒：Redis 待办权威 + 延时 MQ 叫醒 + 推前校验。
// 设计见 openspec/changes/predict-imminent-offline-push。
package voice

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	deviceclient "hello/internal/clients/device"
	historyclient "hello/internal/clients/history"
	pushclient "hello/internal/clients/push"
	"hello/internal/platform/cachekit"
	"hello/internal/platform/eventkit"
	"hello/internal/platform/predictcfg"
	"hello/internal/shared/mq"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/glog"
)

const (
	predictImminentHistoryWindowSec   = 1800 // 近有操作不推：固定 30 分钟，不跟随 lead
	predictImminentSyncLockTTL        = 5 * time.Second
	predictImminentQueueName          = "voice.predict.imminent.q"
	predictImminentConsumerEnabledEnv = "VOICE_PREDICT_IMMINENT_MQ_CONSUMER_ENABLED"
	predictImminentPrefetchEnv        = "VOICE_PREDICT_IMMINENT_MQ_PREFETCH"
	// predictImminentMaxDelayMs 对齐 rabbitmq_delayed_message_exchange 的 ERL_MAX_T（2^32−1 毫秒，约 49.7 天）。
	// 超过该值插件会 nodelay 立刻投递，导致疫苗等远 nextAt 误推；超限时只写 Redis、不发 MQ。
	predictImminentMaxDelayMs = 4294967295
)

var predictImminentCache = cachekit.Default()

// predictImminentLeadSeconds 读取提前叫醒秒数；与 history LA 进窗共用 predictcfg.LeadSeconds。
// Args: 无（读环境变量 VOICE_PREDICT_IMMINENT_LEAD_SECONDS）
// Returns: 非负整数秒；0 表示立即发延时消息（火点已过或配置为 0）。
func predictImminentLeadSeconds() int64 {
	return predictcfg.LeadSeconds()
}

// predictImminentPushDedupTTL 推送去重键 TTL，与 leadSeconds 对齐（同一 VOICE_PREDICT_IMMINENT_LEAD_SECONDS）。
// 业务：LEAD=0 时仍至少 1 秒，避免 Redis EX 0 / 去重瞬时失效。
// Returns: 正 duration，最小 1s。
func predictImminentPushDedupTTL() time.Duration {
	sec := predictImminentLeadSeconds()
	if sec < 1 {
		sec = 1
	}
	return time.Duration(sec) * time.Second
}

// PredictImminentPendingItem Redis / MQ 共用待办项（含可选 expect，对账仍仅 eventId+nextAt）。
// ParentEventName 供 Python 意图按根名反推；不参与调度/去重。expectLeafTitle 已废弃不落库。
type PredictImminentPendingItem struct {
	EventId           int64           `json:"eventId"`
	NextAt            int64           `json:"nextAt"`
	Title             string          `json:"title,omitempty"`
	ParentEventName   string          `json:"parentEventName,omitempty"`
	ExpectKind        string          `json:"expectKind,omitempty"`
	ExpectDurationSec int64           `json:"expectDurationSec,omitempty"`
	ExpectAmount      float64         `json:"expectAmount,omitempty"`
	ExpectUnit        string          `json:"expectUnit,omitempty"`
	LastStart         int64           `json:"lastStart,omitempty"`
	MedianSec         int64           `json:"medianSec,omitempty"`
	MissedTips        []int64         `json:"missedTips,omitempty"`
	LeafEventId       int64           `json:"leafEventId,omitempty"`
	RootEventId       int64           `json:"rootEventId,omitempty"`
	Reason            json.RawMessage `json:"reason,omitempty"`
}

// predictImminentFirePayload 延时消息体；消费时须与 Redis 中 eventId+nextAt 一致；expect 透传供拼 alert。
type predictImminentFirePayload struct {
	DeviceNo          string  `json:"deviceNo"`
	EventId           int64   `json:"eventId"`
	NextAt            int64   `json:"nextAt"`
	Title             string  `json:"title,omitempty"`
	ExpectKind        string  `json:"expectKind,omitempty"`
	ExpectDurationSec int64   `json:"expectDurationSec,omitempty"`
	ExpectAmount      float64 `json:"expectAmount,omitempty"`
	ExpectUnit        string  `json:"expectUnit,omitempty"`
	Rail              string  `json:"rail,omitempty"` // basic|pro；空视为 basic
}

// SyncPredictImminentPending 全量替换宝宝待办并为可调度条目发延时叫醒。
// Args: wxID 触发用户；deviceNo 宝宝；items 全量列表（可空=清空）。
// Returns: 写入条数、错误。
// Side Effects: Redis 写；delayMs 在插件上限内时 PublishDelayed；超限跳过 MQ 仍算成功；不主动 cancel 旧 MQ。
func SyncPredictImminentPending(ctx context.Context, wxID int64, deviceNo string, items []PredictImminentPendingItem) (int, error) {
	deviceNo = strings.TrimSpace(deviceNo)
	if wxID <= 0 {
		return 0, gerror.NewCode(gcode.CodeInvalidParameter, "缺少登录用户")
	}
	if deviceNo == "" {
		return 0, gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	// 绑机校验：会话 wx 当前绑定须与请求 deviceNo 一致。
	bound, err := deviceclient.FetchDeviceNoByWxID(ctx, wxID)
	if err != nil {
		return 0, err
	}
	if strings.TrimSpace(bound) != deviceNo {
		return 0, gerror.NewCode(gcode.CodeNotAuthorized, "deviceNo 与当前绑机不一致")
	}

	lockKey, err := cachekit.PredictImminentSyncLockKey(deviceNo)
	if err != nil {
		return 0, err
	}
	got, lockErr := predictImminentCache.SetNXEX(ctx, lockKey, "1", predictImminentSyncLockTTL)
	if lockErr != nil {
		glog.Warningf(ctx, "[predict-imminent] synclock err deviceNoLen=%d err=%v", len(deviceNo), lockErr)
	} else if !got {
		return 0, gerror.NewCode(gcode.CodeOperationFailed, "同步繁忙，请稍后重试")
	}
	defer func() { _ = predictImminentCache.Del(ctx, lockKey) }()

	// 规范化：丢弃非法项；同 eventId 保留列表中靠后的（最后写入赢语义在整表替换层）。
	cleaned := make([]PredictImminentPendingItem, 0, len(items))
	seen := make(map[int64]int) // eventId -> index in cleaned
	for _, it := range items {
		if it.EventId <= 0 || it.NextAt <= 0 {
			continue
		}
		it.Title = strings.TrimSpace(it.Title)
		it.ParentEventName = strings.TrimSpace(it.ParentEventName)
		it = applyIntegerExpectAmount(it)
		if idx, ok := seen[it.EventId]; ok {
			cleaned[idx] = it
			continue
		}
		seen[it.EventId] = len(cleaned)
		cleaned = append(cleaned, it)
	}

	pendingKey, err := cachekit.PredictImminentPendingKey(deviceNo)
	if err != nil {
		return 0, err
	}
	// 本 PUT 整表替换日程；LA 经 history schedule Refresh（trailing 300ms）投影。
	if len(cleaned) == 0 {
		// 空列表：清空 Redis，不发取消类 MQ（旧消息靠消费校验作废）。
		if delErr := predictImminentCache.Del(ctx, pendingKey); delErr != nil {
			glog.Warningf(ctx, "[predict-imminent] clear pending failed deviceNoLen=%d err=%v", len(deviceNo), delErr)
			return 0, gerror.WrapCode(gcode.CodeInternalError, delErr, "清空待办失败")
		}
		refreshUnifiedLiveActivity(ctx, deviceNo)
		return 0, nil
	}

	raw, _ := json.Marshal(cleaned)
	if setErr := predictImminentCache.Set(ctx, pendingKey, string(raw)); setErr != nil {
		return 0, gerror.WrapCode(gcode.CodeInternalError, setErr, "写入待办失败")
	}

	pub, pubErr := mq.NewHTTPPublisherForDelayed()
	if pubErr != nil {
		return 0, gerror.WrapCode(gcode.CodeInternalError, pubErr, "延时发布器不可用")
	}
	now := time.Now().Unix()
	leadSec := predictImminentLeadSeconds()
	for _, it := range cleaned {
		delayMs := (it.NextAt - leadSec - now) * 1000
		if delayMs < 0 {
			delayMs = 0
		}
		// 远端：超过插件可表达 delay 则不发 MQ，避免 nodelay 立刻投递误推；条目已在 Redis。
		if delayMs > predictImminentMaxDelayMs {
			glog.Warningf(ctx, "[predict-imminent] skip PublishDelayed reason=delay_exceeds_plugin_max deviceNoLen=%d eventId=%d nextAt=%d delayMs=%d maxDelayMs=%d",
				len(deviceNo), it.EventId, it.NextAt, delayMs, predictImminentMaxDelayMs)
			continue
		}
		// expect 与 title 一并写入延时载荷，消费时直接拼后缀，不再回查客户端。
		payload := predictImminentFirePayload{
			DeviceNo:          deviceNo,
			EventId:           it.EventId,
			NextAt:            it.NextAt,
			Title:             it.Title,
			ExpectKind:        it.ExpectKind,
			ExpectDurationSec: it.ExpectDurationSec,
			ExpectAmount:      it.ExpectAmount,
			ExpectUnit:        it.ExpectUnit,
			Rail:              PredictRailBasic,
		}
		if err := pub.PublishDelayed(ctx, eventkit.RoutingVoicePredictImminentFire.String(), delayMs, payload); err != nil {
			glog.Warningf(ctx, "[predict-imminent] PublishDelayed failed deviceNoLen=%d eventId=%d err=%v", len(deviceNo), it.EventId, err)
			return len(cleaned), gerror.WrapCode(gcode.CodeInternalError, err, "延时消息发布失败")
		}
	}
	refreshUnifiedLiveActivity(ctx, deviceNo)
	return len(cleaned), nil
}

// refreshUnifiedLiveActivity 经 clients/history 触发 LA Refresh（history 侧 300ms 合并）；失败仅 WARN。
// 业务：仅 pending PUT / MQ 到点调用；active-eta / history CUD 不得调用。
func refreshUnifiedLiveActivity(ctx context.Context, deviceNo string) {
	if err := historyclient.RefreshBabyLiveActivity(ctx, deviceNo); err != nil {
		glog.Warningf(ctx, "[predict-imminent] la_refresh_failed deviceNoLen=%d err=%v", len(deviceNo), err)
	}
}

// LoadPredictImminentPending 读取宝宝当前 imminent 待办（供 Python internal GET 与推送校验）。
// Args: deviceNo 宝宝设备号。
// Returns: 列表（缺键/空/非法 JSON 视为空列表，不报错）；系统级 Redis 错误向上返回。
// Side Effects: 仅读 Redis；MUST NOT 发 MQ / 推送。
func LoadPredictImminentPending(ctx context.Context, deviceNo string) ([]PredictImminentPendingItem, error) {
	deviceNo = strings.TrimSpace(deviceNo)
	if deviceNo == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	key, err := cachekit.PredictImminentPendingKey(deviceNo)
	if err != nil {
		return nil, err
	}
	val, ok, err := predictImminentCache.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	// 缺键或空值：按契约返回空列表，不报错（供 Python 双通道降级）。
	if !ok || strings.TrimSpace(val) == "" {
		return []PredictImminentPendingItem{}, nil
	}
	var list []PredictImminentPendingItem
	if unmarshalErr := json.Unmarshal([]byte(val), &list); unmarshalErr != nil {
		glog.Warningf(ctx, "[predict-imminent] corrupt json deviceNoLen=%d err=%v", len(deviceNo), unmarshalErr)
		return []PredictImminentPendingItem{}, nil
	}
	if list == nil {
		return []PredictImminentPendingItem{}, nil
	}
	return applyIntegerExpectAmountList(list), nil
}

// loadPredictImminentPending 推送路径读取待办；语义同 LoadPredictImminentPending。
func loadPredictImminentPending(ctx context.Context, deviceNo string) ([]PredictImminentPendingItem, error) {
	return LoadPredictImminentPending(ctx, deviceNo)
}

// pendingMatches 判断 Redis 是否仍有相同 eventId+nextAt。
func pendingMatches(list []PredictImminentPendingItem, eventID, nextAt int64) bool {
	for _, it := range list {
		if it.EventId == eventID && it.NextAt == nextAt {
			return true
		}
	}
	return false
}

// classifyStalePending 分类 stale 原因，便于生产 Warning 日志排查（不打印完整 deviceNo）。
// Returns: reason（stale_empty_pending / stale_event_absent / stale_next_at_mismatch）、redisNextAt（仅 mismatch 时有意义）。
func classifyStalePending(list []PredictImminentPendingItem, eventID, fireNextAt int64) (reason string, redisNextAt int64) {
	if len(list) == 0 {
		return "stale_empty_pending", 0
	}
	for _, it := range list {
		if it.EventId != eventID {
			continue
		}
		if it.NextAt == fireNextAt {
			// 调用方应先 pendingMatches；此处兜底。
			return "", it.NextAt
		}
		return "stale_next_at_mismatch", it.NextAt
	}
	return "stale_event_absent", 0
}

// handlePredictImminentFire 处理单条延时叫醒；业务路径一律成功返回（Ack），禁止 requeue / 二次 Publish。
func handlePredictImminentFire(ctx context.Context, body []byte) error {
	var msg predictImminentFirePayload
	if err := json.Unmarshal(body, &msg); err != nil {
		glog.Warningf(ctx, "[predict-imminent] skip reason=bad_payload err=%v", err)
		return nil // Ack
	}
	msg.DeviceNo = strings.TrimSpace(msg.DeviceNo)
	if msg.DeviceNo == "" || msg.EventId <= 0 || msg.NextAt <= 0 {
		glog.Warningf(ctx, "[predict-imminent] skip reason=invalid_fire deviceNoLen=%d eventId=%d nextAt=%d",
			len(msg.DeviceNo), msg.EventId, msg.NextAt)
		return nil
	}

	rail := normalizePredictRail(msg.Rail)
	var list []PredictImminentPendingItem
	var err error
	if rail == PredictRailPro {
		list, err = LoadPredictProImminentPending(ctx, msg.DeviceNo)
	} else {
		list, err = loadPredictImminentPending(ctx, msg.DeviceNo)
	}
	if err != nil {
		glog.Warningf(ctx, "[predict-imminent] skip reason=load_pending_err deviceNoLen=%d eventId=%d nextAt=%d err=%v",
			len(msg.DeviceNo), msg.EventId, msg.NextAt, err)
		return nil
	}
	if !pendingMatches(list, msg.EventId, msg.NextAt) {
		reason, redisNextAt := classifyStalePending(list, msg.EventId, msg.NextAt)
		glog.Warningf(ctx, "[predict-imminent] skip reason=%s rail=%s deviceNoLen=%d eventId=%d fireNextAt=%d redisNextAt=%d pendingCount=%d",
			reason, rail, len(msg.DeviceNo), msg.EventId, msg.NextAt, redisNextAt, len(list))
		return nil
	}

	// 进行中闸与 30 分钟历史闸按宝宝事实，两轨共用；须在按 wx 去重占位之前。
	if open, openErr := predictImminentOpenHistoryExists(ctx, msg.DeviceNo, msg.EventId); openErr != nil {
		glog.Warningf(ctx, "[predict-imminent] skip reason=in_progress_check_err deviceNoLen=%d eventId=%d err=%v (dedup not occupied)",
			len(msg.DeviceNo), msg.EventId, openErr)
		return nil
	} else if open {
		glog.Warningf(ctx, "[predict-imminent] skip reason=in_progress deviceNoLen=%d eventId=%d nextAt=%d",
			len(msg.DeviceNo), msg.EventId, msg.NextAt)
		return nil
	}
	if recent, histErr := predictImminentHistoryExists(ctx, msg.DeviceNo, msg.EventId); histErr != nil {
		glog.Warningf(ctx, "[predict-imminent] skip reason=history_check_err deviceNoLen=%d eventId=%d err=%v",
			len(msg.DeviceNo), msg.EventId, histErr)
		return nil
	} else if recent {
		glog.Warningf(ctx, "[predict-imminent] skip reason=history_exists deviceNoLen=%d eventId=%d nextAt=%d",
			len(msg.DeviceNo), msg.EventId, msg.NextAt)
		return nil
	}

	wxIDs, _, listErr := deviceclient.RemoteListWxIDsByDeviceNo(ctx, msg.DeviceNo)
	if listErr != nil {
		glog.Warningf(ctx, "[predict-imminent] skip reason=list_wx_err deviceNoLen=%d eventId=%d err=%v",
			len(msg.DeviceNo), msg.EventId, listErr)
		return nil
	}
	if len(wxIDs) == 0 {
		glog.Warningf(ctx, "[predict-imminent] skip reason=no_bound_wx deviceNoLen=%d eventId=%d nextAt=%d",
			len(msg.DeviceNo), msg.EventId, msg.NextAt)
		return nil
	}
	title := strings.TrimSpace(msg.Title)
	if title == "" {
		glog.Warningf(ctx, "[predict-imminent] skip reason=empty_title deviceNoLen=%d eventId=%d nextAt=%d",
			len(msg.DeviceNo), msg.EventId, msg.NextAt)
		return nil
	}
	nick := "宝宝"
	if profile, profErr := DeviceProfile().GetProfile(ctx, msg.DeviceNo); profErr != nil {
		glog.Warningf(ctx, "[predict-imminent] profile_err deviceNoLen=%d eventId=%d err=%v (fallback nick=宝宝)",
			len(msg.DeviceNo), msg.EventId, profErr)
	} else if n := strings.TrimSpace(profile.BabyName); n != "" {
		nick = n
	}
	laTitle := nick + "要" + title + "了"
	alert := laTitle
	if suffix := buildPredictImminentExpectSuffix(msg); suffix != "" {
		alert += suffix
	}
	data := map[string]string{
		"bizType":  pushclient.BizPredictImminent,
		"deviceNo": msg.DeviceNo,
		"eventId":  strconv.FormatInt(msg.EventId, 10),
		"nextAt":   strconv.FormatInt(msg.NextAt, 10),
		"rail":     rail,
	}
	glog.Infof(ctx, "[predict-imminent] push_attempt rail=%s deviceNoLen=%d eventId=%d nextAt=%d wxCount=%d alertLen=%d expectKind=%s la=%v",
		rail, len(msg.DeviceNo), msg.EventId, msg.NextAt, len(wxIDs), len(alert), strings.TrimSpace(msg.ExpectKind), predictLiveActivityEnabled())
	refreshUnifiedLiveActivity(ctx, msg.DeviceNo)
	for _, wxID := range wxIDs {
		effective, expired := ResolveEffectivePredictRail(ctx, wxID)
		if expired {
			catchUpImminentForWx(ctx, msg.DeviceNo, wxID, PredictRailBasic)
		}
		if effective != rail {
			continue
		}
		sendImminentToWx(ctx, wxID, rail, msg.EventId, alert, data)
	}
	return nil
}

func sendImminentToWx(ctx context.Context, wxID int64, rail string, eventID int64, alert string, data map[string]string) {
	dedupKey, err := cachekit.PredictImminentPushedRailKey(wxID, rail, eventID)
	if err != nil {
		glog.Warningf(ctx, "[predict-imminent] skip reason=dedup_key_err wxId=%d err=%v", wxID, err)
		return
	}
	ok, nxErr := predictImminentCache.SetNXEX(ctx, dedupKey, "1", predictImminentPushDedupTTL())
	if nxErr != nil {
		glog.Warningf(ctx, "[predict-imminent] skip reason=dedup_setnx_err wxId=%d err=%v", wxID, nxErr)
		return
	}
	if !ok {
		glog.Warningf(ctx, "[predict-imminent] skip reason=dedup_hit wxId=%d rail=%s eventId=%d", wxID, rail, eventID)
		return
	}
	if !tryOccupyImminentRateLimitRail(ctx, wxID, rail) {
		glog.Warningf(ctx, "[predict-imminent] skip reason=rate_limit_1min wxId=%d rail=%s eventId=%d", wxID, rail, eventID)
		return
	}
	if pushErr := pushclient.PushByBizType(ctx, wxID, pushclient.BizPredictImminent, alert, 0, false, data); pushErr != nil {
		glog.Warningf(ctx, "[predict-imminent] push_failed wxId=%d eventId=%d err=%v", wxID, eventID, pushErr)
	}
}

// catchUpImminentForWx 切换/到期后只对该 wx 补发新轨已进窗项。
func catchUpImminentForWx(ctx context.Context, deviceNo string, wxID int64, rail string) {
	rail = normalizePredictRail(rail)
	var list []PredictImminentPendingItem
	var err error
	if rail == PredictRailPro {
		list, err = LoadPredictProImminentPending(ctx, deviceNo)
	} else {
		list, err = LoadPredictImminentPending(ctx, deviceNo)
	}
	if err != nil || len(list) == 0 {
		return
	}
	now := time.Now().Unix()
	lead := predictImminentLeadSeconds()
	nick := "宝宝"
	if profile, profErr := DeviceProfile().GetProfile(ctx, deviceNo); profErr == nil {
		if n := strings.TrimSpace(profile.BabyName); n != "" {
			nick = n
		}
	}
	for _, it := range list {
		if it.EventId <= 0 || it.NextAt <= 0 {
			continue
		}
		if it.NextAt-lead > now {
			continue
		}
		if open, openErr := predictImminentOpenHistoryExists(ctx, deviceNo, it.EventId); openErr != nil || open {
			continue
		}
		if recent, histErr := predictImminentHistoryExists(ctx, deviceNo, it.EventId); histErr != nil || recent {
			continue
		}
		title := strings.TrimSpace(it.Title)
		if title == "" {
			continue
		}
		msg := predictImminentFirePayload{
			DeviceNo: deviceNo, EventId: it.EventId, NextAt: it.NextAt, Title: title,
			ExpectKind: it.ExpectKind, ExpectDurationSec: it.ExpectDurationSec,
			ExpectAmount: it.ExpectAmount, ExpectUnit: it.ExpectUnit, Rail: rail,
		}
		alert := nick + "要" + title + "了"
		if suffix := buildPredictImminentExpectSuffix(msg); suffix != "" {
			alert += suffix
		}
		data := map[string]string{
			"bizType":  pushclient.BizPredictImminent,
			"deviceNo": deviceNo,
			"eventId":  strconv.FormatInt(it.EventId, 10),
			"nextAt":   strconv.FormatInt(it.NextAt, 10),
			"rail":     rail,
		}
		sendImminentToWx(ctx, wxID, rail, it.EventId, alert, data)
	}
}

// predictImminentHistoryExists 近 30 分钟是否已有同类 history（根则含后代叶子）。
func predictImminentHistoryExists(ctx context.Context, deviceNo string, eventID int64) (bool, error) {
	ids, err := expandEventIDsForHistory(ctx, eventID)
	if err != nil {
		return false, err
	}
	now := time.Now().Unix()
	start := now - predictImminentHistoryWindowSec
	list, err := DeviceHistory().ListHistoryFilter(ctx, deviceNo, ids, start, now, 1, "", false)
	if err != nil {
		return false, err
	}
	return len(list) > 0, nil
}

// predictImminentOpenHistoryExists 同类事件是否有进行中（end_time=0）记录；根则展开叶子后经 history 契约查询。
func predictImminentOpenHistoryExists(ctx context.Context, deviceNo string, eventID int64) (bool, error) {
	ids, err := expandEventIDsForHistory(ctx, eventID)
	if err != nil {
		return false, err
	}
	return DeviceHistory().HasOpenHistory(ctx, deviceNo, ids)
}

// expandEventIDsForHistory 将可能为一级根的 eventID 展开为根+全部后代叶子。
func expandEventIDsForHistory(ctx context.Context, rootOrLeaf int64) ([]int64, error) {
	events, err := DeviceAdmin().ListEvents(ctx)
	if err != nil {
		return []int64{rootOrLeaf}, err
	}
	children := make(map[int64][]int64)
	for _, e := range events {
		pid := e.ParentId
		if pid < 0 {
			pid = 0
		}
		children[pid] = append(children[pid], e.Id)
	}
	out := []int64{rootOrLeaf}
	queue := []int64{rootOrLeaf}
	seen := map[int64]struct{}{rootOrLeaf: {}}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, c := range children[cur] {
			if _, ok := seen[c]; ok {
				continue
			}
			seen[c] = struct{}{}
			out = append(out, c)
			queue = append(queue, c)
		}
	}
	return out, nil
}

// StartPredictImminentMQConsumer voice-service 启动延时叫醒 consumer（AMQP push，非 ticker）。
// 环境变量 VOICE_PREDICT_IMMINENT_MQ_CONSUMER_ENABLED 默认 true；false 时不订阅。
func StartPredictImminentMQConsumer(ctx context.Context) {
	if !predictImminentConsumerEnabled() {
		glog.Infof(ctx, "[predict-imminent] consumer disabled by %s", predictImminentConsumerEnabledEnv)
		return
	}
	amqpURL, err := predictImminentAMQPURL()
	if err != nil {
		glog.Warningf(ctx, "[predict-imminent] AMQP disabled: %v", err)
		return
	}
	eventkit.RunSharedAMQPConsumers(ctx, eventkit.SharedAMQPConfig{
		URL: amqpURL,
		Subscriptions: []eventkit.AMQPQueueSubscription{{
			QueueName:         predictImminentQueueName,
			Prefetch:          predictImminentPrefetch(),
			ConsumerTagPrefix: "voice-predict-imminent",
			Handler: func(ctx context.Context, queueName, routingKey string, body []byte) error {
				_ = queueName
				_ = routingKey
				// 业务路径一律 nil → Ack；禁止 Nack requeue / 消费内二次 PublishDelayed。
				return handlePredictImminentFire(ctx, body)
			},
		}},
	})
	glog.Infof(ctx, "[predict-imminent] AMQP consumer started queue=%s", predictImminentQueueName)
}

func predictImminentConsumerEnabled() bool {
	v := strings.TrimSpace(strings.ToLower(os.Getenv(predictImminentConsumerEnabledEnv)))
	if v == "" {
		return true
	}
	return v != "0" && v != "false" && v != "off"
}

func predictImminentPrefetch() int {
	n := 5
	if v := strings.TrimSpace(os.Getenv(predictImminentPrefetchEnv)); v != "" {
		if p, err := strconv.Atoi(v); err == nil && p > 0 {
			n = p
		}
	}
	return n
}

func predictImminentAMQPURL() (string, error) {
	if u := strings.TrimSpace(os.Getenv("RABBITMQ_AMQP_URL")); u != "" {
		return u, nil
	}
	host := strings.TrimSpace(os.Getenv("RABBITMQ_HOST"))
	if host == "" {
		host = "rabbitmq"
	}
	port := "5672"
	if v := strings.TrimSpace(os.Getenv("RABBITMQ_AMQP_PORT")); v != "" {
		port = v
	}
	user := strings.TrimSpace(os.Getenv("MQ_USER"))
	if user == "" {
		user = "guest"
	}
	pass := os.Getenv("MQ_PASSWORD")
	if strings.TrimSpace(pass) == "" {
		pass = "guest"
	}
	return fmt.Sprintf("amqp://%s:%s@%s:%s/", user, pass, host, port), nil
}

// buildPredictImminentExpectSuffix 按 D1 矩阵从火点载荷拼「，预计这次约…」；非法返回空串。
// Args: msg 延时叫醒载荷（expect 字段可空）。
// Returns: 后缀（含前导中文逗号）或 ""。
func buildPredictImminentExpectSuffix(msg predictImminentFirePayload) string {
	kind := strings.TrimSpace(msg.ExpectKind)
	switch kind {
	case "duration":
		if msg.ExpectDurationSec <= 0 {
			return ""
		}
		return "，预计这次约" + formatExpectDurationCN(msg.ExpectDurationSec)
	case "amount":
		if msg.ExpectAmount <= 0 {
			return ""
		}
		// expectLeafTitle 已废弃：仅拼数量+单位，兼容旧客户端仍传 leaf 但不消费。
		unit := strings.TrimSpace(msg.ExpectUnit)
		return "，预计这次约" + formatExpectAmountNumber(msg.ExpectAmount) + unit
	default:
		// 空或未知 kind：整段忽略
		return ""
	}
}

// formatExpectDurationCN 将秒格式化为中文时长，算法等价 Flutter formatTodayTotalAmount（小时浮点 + round）。
//
// Args: sec 预计用时秒（调用方保证 >0）。
// Returns:「不足1分钟」/「N分钟」/「N小时」/「N小时M分钟」。
func formatExpectDurationCN(sec int64) string {
	if sec <= 0 {
		return "不足1分钟"
	}
	hours := float64(sec) / 3600.0
	if hours < 1.0/60.0 {
		return "不足1分钟"
	}
	if hours < 1 {
		mins := int(math.Round(hours * 60))
		if mins < 1 {
			return "不足1分钟"
		}
		return fmt.Sprintf("%d分钟", mins)
	}
	h := int(math.Floor(hours))
	m := int(math.Round((hours - float64(h)) * 60))
	if m == 0 {
		return fmt.Sprintf("%d小时", h)
	}
	// round 可能进位到 60 分钟
	if m == 60 {
		return fmt.Sprintf("%d小时", h+1)
	}
	return fmt.Sprintf("%d小时%d分钟", h, m)
}

// roundExpectAmount 预估用量半档向上收成整数；非正则 0。
func roundExpectAmount(amount float64) float64 {
	if amount <= 0 || math.IsNaN(amount) || math.IsInf(amount, 0) {
		return 0
	}
	n := math.Round(amount)
	if n <= 0 {
		return 0
	}
	return n
}

// applyIntegerExpectAmount 把用量格收成整数；收成后不再为正就剥掉用量格。
func applyIntegerExpectAmount(it PredictImminentPendingItem) PredictImminentPendingItem {
	kind := strings.TrimSpace(it.ExpectKind)
	if it.ExpectAmount <= 0 && kind != "amount" {
		return it
	}
	n := roundExpectAmount(it.ExpectAmount)
	if n <= 0 {
		if kind == "amount" {
			it.ExpectKind = ""
			it.ExpectUnit = ""
		}
		it.ExpectAmount = 0
		return it
	}
	it.ExpectAmount = n
	return it
}

func applyIntegerExpectAmountList(list []PredictImminentPendingItem) []PredictImminentPendingItem {
	for i := range list {
		list[i] = applyIntegerExpectAmount(list[i])
	}
	return list
}

// formatExpectAmountNumber 用量数字展示：只输出整数。
func formatExpectAmountNumber(amount float64) string {
	n := roundExpectAmount(amount)
	if n <= 0 {
		return ""
	}
	return strconv.FormatInt(int64(n), 10)
}
