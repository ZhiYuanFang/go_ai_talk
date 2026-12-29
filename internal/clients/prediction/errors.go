package prediction

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	// FailKindUnconfigured 缺少 PYTHON_PREDICTION_URL 或内部密钥。
	FailKindUnconfigured = "unconfigured"
	// FailKindUnreachable 超时或无法建立连接。
	FailKindUnreachable = "unreachable"
	// FailKindHTTP 预测服务返回非 200。
	FailKindHTTP = "http"
	// FailKindParse 成功响应无法解析为约定 JSON。
	FailKindParse = "parse"

	failDetailMaxRunes = 500
)

// CallError 可区分的 prediction 调用失败，供 Pro 写回填写 Hub 定位字段。
type CallError struct {
	Kind       string
	HTTPStatus int
	Detail     string
	Err        error
}

func (e *CallError) Error() string {
	if e == nil {
		return "prediction 调用失败"
	}
	switch e.Kind {
	case FailKindUnconfigured:
		if e.Detail != "" {
			return e.Detail
		}
		return "预测服务未配置"
	case FailKindUnreachable:
		if e.Detail != "" {
			return "prediction 调用失败: " + e.Detail
		}
		return "prediction 调用失败"
	case FailKindHTTP:
		if e.Detail != "" {
			return fmt.Sprintf("prediction HTTP %d: %s", e.HTTPStatus, e.Detail)
		}
		return fmt.Sprintf("prediction HTTP %d", e.HTTPStatus)
	case FailKindParse:
		if e.Detail != "" {
			return "prediction deliver 解析失败: " + e.Detail
		}
		return "prediction deliver 解析失败"
	default:
		if e.Err != nil {
			return e.Err.Error()
		}
		return "prediction 调用失败"
	}
}

func (e *CallError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

func newCallError(kind string, status int, detail string, err error) *CallError {
	return &CallError{
		Kind:       kind,
		HTTPStatus: status,
		Detail:     SanitizeFailDetail(detail),
		Err:        err,
	}
}

// ExtractPythonDetail 从 FastAPI 错误正文取出 detail；没有则回落原始正文。
func ExtractPythonDetail(body []byte) string {
	raw := strings.TrimSpace(string(body))
	if raw == "" {
		return ""
	}
	var obj map[string]json.RawMessage
	if json.Unmarshal(body, &obj) != nil {
		return SanitizeFailDetail(raw)
	}
	detailRaw, ok := obj["detail"]
	if !ok || len(detailRaw) == 0 || string(detailRaw) == "null" {
		return SanitizeFailDetail(raw)
	}
	var s string
	if json.Unmarshal(detailRaw, &s) == nil {
		return SanitizeFailDetail(s)
	}
	return SanitizeFailDetail(strings.TrimSpace(string(detailRaw)))
}

// SanitizeFailDetail 截断、去换行，并去掉内部密钥原文。
func SanitizeFailDetail(detail string) string {
	s := strings.TrimSpace(detail)
	if s == "" {
		return ""
	}
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	secret := strings.TrimSpace(envInternalSecret())
	if secret != "" {
		s = strings.ReplaceAll(s, secret, "[redacted]")
	}
	if utf8.RuneCountInString(s) <= failDetailMaxRunes {
		return s
	}
	runes := []rune(s)
	return string(runes[:failDetailMaxRunes])
}
