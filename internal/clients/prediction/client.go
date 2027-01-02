// Package prediction 出站调用 python-prediction 内部训推。本包不写 Redis。
package prediction

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"hello/internal/platform/httpmeta"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/glog"
)

// EventPredict 推理事件项，字段对齐基础 pending。
type EventPredict struct {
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
	LeafEventId       int64           `json:"leafEventId,omitempty"`
	RootEventId       int64           `json:"rootEventId,omitempty"`
	Reason            json.RawMessage `json:"reason,omitempty"`
}

// ActiveEtaPredict 推理给出的进行中 ETA，字段对齐基础 active-eta。
type ActiveEtaPredict struct {
	RootEventId int64           `json:"rootEventId"`
	LeafEventId int64           `json:"leafEventId"`
	HistoryId   string          `json:"historyId,omitempty"`
	Title       string          `json:"title,omitempty"`
	StartAt     int64           `json:"startAt"`
	ExpectEndAt int64           `json:"expectEndAt"`
	Reason      json.RawMessage `json:"reason,omitempty"`
}

// Alert 结构化节律告警。
type Alert struct {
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

// InferResult 推理响应。
type InferResult struct {
	Ready          bool               `json:"ready"`
	Reason         string             `json:"reason"`
	SampleCount    int                `json:"sampleCount"`
	Events         []EventPredict     `json:"events"`
	Alerts         []Alert            `json:"alerts"`
	ActiveEtas     []ActiveEtaPredict `json:"activeEtas"`
	RetrainStarted bool               `json:"retrainStarted"`
}

// TrainResult 训练响应。
type TrainResult struct {
	Ready       bool   `json:"ready"`
	Trained     bool   `json:"trained"`
	Reason      string `json:"reason"`
	SampleCount int    `json:"sampleCount"`
}

// StatusResult 只读模型运维状态；trained=true 表示已有可用在线模型。
type StatusResult struct {
	Trained              bool   `json:"trained"`
	Reason               string `json:"reason"`
	Message              string `json:"message"`
	TrainedAt            int64  `json:"trainedAt"`
	Version              int    `json:"version"`
	SampleCount          int    `json:"sampleCount"`
	SampleGate           int    `json:"sampleGate"`
	SampleKnown          bool   `json:"sampleKnown"`
	SampleReady          bool   `json:"sampleReady"`
	IntervalUpdates      int    `json:"intervalUpdates"`
	DurationUpdates      int    `json:"durationUpdates"`
	AmountUpdates        int    `json:"amountUpdates"`
	LastLearnedHistoryId int    `json:"lastLearnedHistoryId"`
	LastLearnedStartTime int    `json:"lastLearnedStartTime"`
}

func envInternalSecret() string {
	return strings.TrimSpace(os.Getenv("DEVICE_GATEWAY_INTERNAL_SECRET"))
}

func predictionBase() (string, string, error) {
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("PYTHON_PREDICTION_URL")), "/")
	if base == "" {
		return "", "", newCallError(FailKindUnconfigured, 0, "未配置 PYTHON_PREDICTION_URL", nil)
	}
	secret := envInternalSecret()
	if secret == "" {
		return "", "", newCallError(FailKindUnconfigured, 0, "未配置 DEVICE_GATEWAY_INTERNAL_SECRET", nil)
	}
	return base, secret, nil
}

func getJSON(ctx context.Context, path string, timeout time.Duration) ([]byte, error) {
	base, secret, err := predictionBase()
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set(httpmeta.HeaderDeviceGatewayInternalSecret, secret)
	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(req)
	if err != nil {
		glog.Warningf(ctx, "[clients/prediction] %s 调用失败 err=%v", path, err)
		return nil, newCallError(FailKindUnreachable, 0, err.Error(), err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		glog.Warningf(ctx, "[clients/prediction] %s HTTP=%d body=%s", path, resp.StatusCode, string(body))
		return nil, newCallError(FailKindHTTP, resp.StatusCode, ExtractPythonDetail(body), nil)
	}
	return body, nil
}

func postJSON(ctx context.Context, path string, payload interface{}, timeout time.Duration) ([]byte, error) {
	base, secret, err := predictionBase()
	if err != nil {
		return nil, err
	}
	raw, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+path, bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(httpmeta.HeaderDeviceGatewayInternalSecret, secret)
	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(req)
	if err != nil {
		glog.Warningf(ctx, "[clients/prediction] %s 调用失败 err=%v", path, err)
		return nil, newCallError(FailKindUnreachable, 0, err.Error(), err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		glog.Warningf(ctx, "[clients/prediction] %s HTTP=%d body=%s", path, resp.StatusCode, string(body))
		return nil, newCallError(FailKindHTTP, resp.StatusCode, ExtractPythonDetail(body), nil)
	}
	return body, nil
}

// Status 只读查询宝宝是否已有可用在线模型。禁止用 Train/Infer 探活。
func Status(ctx context.Context, deviceNo string) (*StatusResult, error) {
	dn := strings.TrimSpace(deviceNo)
	if dn == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	body, err := getJSON(ctx, "/v1/internal/status?deviceNo="+url.QueryEscape(dn), 15*time.Second)
	if err != nil {
		return nil, err
	}
	var out StatusResult
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, gerror.WrapCode(gcode.CodeInternalError, err, "prediction status 解析失败")
	}
	return &out, nil
}

// Train 按宝宝首训/训练。
func Train(ctx context.Context, deviceNo string) (*TrainResult, error) {
	body, err := postJSON(ctx, "/v1/internal/train", map[string]string{"deviceNo": strings.TrimSpace(deviceNo)}, 30*time.Second)
	if err != nil {
		return nil, err
	}
	var out TrainResult
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, gerror.WrapCode(gcode.CodeInternalError, err, "prediction train 解析失败")
	}
	return &out, nil
}

// DeliverNotify Pro 学习送达通知载荷。
type DeliverNotify struct {
	DeviceNo              string
	Mutation              string
	CreatedNonAppointment bool
	WxID                  int64
	HistoryID             int64
	EventID               int64
	EventNumber           int64
	StartTime             int64
	EndTime               int64
}

// DeliverJSON 通知 python-prediction 学习推理并取回预测 JSON。调用方通常异步触发。
func DeliverJSON(ctx context.Context, n DeliverNotify) (*InferResult, error) {
	return deliverJSON(ctx, n, 120*time.Second)
}

func deliverJSON(ctx context.Context, n DeliverNotify, timeout time.Duration) (*InferResult, error) {
	dn := strings.TrimSpace(n.DeviceNo)
	if dn == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	payload := map[string]interface{}{
		"deviceNo":              dn,
		"mutation":              strings.TrimSpace(n.Mutation),
		"createdNonAppointment": n.CreatedNonAppointment,
	}
	if n.WxID > 0 {
		payload["wxId"] = n.WxID
	}
	if n.CreatedNonAppointment && n.HistoryID > 0 {
		payload["historyId"] = n.HistoryID
		payload["eventId"] = n.EventID
		payload["eventNumber"] = n.EventNumber
		payload["startTime"] = n.StartTime
		payload["endTime"] = n.EndTime
	}
	body, err := postJSON(ctx, "/v1/internal/deliver", payload, timeout)
	if err != nil {
		return nil, err
	}
	var out InferResult
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, newCallError(FailKindParse, 0, err.Error(), err)
	}
	if out.Events == nil {
		out.Events = []EventPredict{}
	}
	if out.Alerts == nil {
		out.Alerts = []Alert{}
	}
	if out.ActiveEtas == nil {
		out.ActiveEtas = []ActiveEtaPredict{}
	}
	return &out, nil
}

// NotifyDeliver 通知 python-prediction 学习推理；成功只表示已取回 JSON，不写 Pro 键。
func NotifyDeliver(ctx context.Context, n DeliverNotify) error {
	_, err := DeliverJSON(ctx, n)
	return err
}

// NotifyDeliverAsync fire-and-forget 通知 Python；失败只打日志，不阻断调用方。
func NotifyDeliverAsync(n DeliverNotify) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
		defer cancel()
		if err := NotifyDeliver(ctx, n); err != nil {
			glog.Warningf(ctx, "[clients/prediction] deliver notify failed deviceNoLen=%d err=%v", len(strings.TrimSpace(n.DeviceNo)), err)
		}
	}()
}

// InferPrefixReq 准确率重放用的前缀窗推理入参。截止点不含该历史行自身。
type InferPrefixReq struct {
	DeviceNo        string
	BeforeStartTime int64
	BeforeHistoryID int64
}

// InferPrefix 用当前在线模型、截到目标行之前的历史窗推理。
// 不得改走现网 infer：直播 infer 只返回墙钟之后的 nextAt，不能给历史行打戳。
func InferPrefix(ctx context.Context, req InferPrefixReq) (*InferResult, error) {
	dn := strings.TrimSpace(req.DeviceNo)
	if dn == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "deviceNo 不能为空")
	}
	if req.BeforeStartTime <= 0 || req.BeforeHistoryID <= 0 {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "前缀截止无效")
	}
	body, err := postJSON(ctx, "/v1/internal/infer-prefix", map[string]interface{}{
		"deviceNo":        dn,
		"beforeStartTime": req.BeforeStartTime,
		"beforeHistoryId": req.BeforeHistoryID,
	}, 20*time.Second)
	if err != nil {
		return nil, err
	}
	var out InferResult
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, newCallError(FailKindParse, 0, err.Error(), err)
	}
	if out.Events == nil {
		out.Events = []EventPredict{}
	}
	if out.Alerts == nil {
		out.Alerts = []Alert{}
	}
	if out.ActiveEtas == nil {
		out.ActiveEtas = []ActiveEtaPredict{}
	}
	return &out, nil
}

// Infer 按各预测桶当时最近至多 30 条非预约推理。createdNonAppointment 仅新建非预约时为 true。
// 本方法只取 JSON，不写 Redis；业务送达走 NotifyDeliver。
func Infer(ctx context.Context, deviceNo string, createdNonAppointment bool) (*InferResult, error) {
	body, err := postJSON(ctx, "/v1/internal/infer", map[string]interface{}{
		"deviceNo":              strings.TrimSpace(deviceNo),
		"createdNonAppointment": createdNonAppointment,
	}, 20*time.Second)
	if err != nil {
		return nil, err
	}
	var out InferResult
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, gerror.WrapCode(gcode.CodeInternalError, err, "prediction infer 解析失败")
	}
	if out.Events == nil {
		out.Events = []EventPredict{}
	}
	if out.Alerts == nil {
		out.Alerts = []Alert{}
	}
	if out.ActiveEtas == nil {
		out.ActiveEtas = []ActiveEtaPredict{}
	}
	return &out, nil
}
