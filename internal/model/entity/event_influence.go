package entity

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// InfluenceEventIDList 事件「影响本事件的事件」id 列表。
// 库内为 JSON 文本，对外 JSON 始终序列化为数字数组（空则 []）。
type InfluenceEventIDList []int64

// MarshalJSON 保证 nil 也输出 []，避免 options 缺字段被当成「全部影响」。
func (l InfluenceEventIDList) MarshalJSON() ([]byte, error) {
	if l == nil {
		return []byte("[]"), nil
	}
	return json.Marshal([]int64(l))
}

// UnmarshalJSON 接受数字数组；null 视为空名单。
func (l *InfluenceEventIDList) UnmarshalJSON(data []byte) error {
	raw := strings.TrimSpace(string(data))
	if raw == "" || raw == "null" {
		*l = InfluenceEventIDList{}
		return nil
	}
	var ids []int64
	if err := json.Unmarshal(data, &ids); err != nil {
		return err
	}
	if ids == nil {
		ids = []int64{}
	}
	*l = InfluenceEventIDList(ids)
	return nil
}

// Scan 从数据库 TEXT/JSON 读出名单。
func (l *InfluenceEventIDList) Scan(src interface{}) error {
	if l == nil {
		return fmt.Errorf("InfluenceEventIDList Scan 目标为空")
	}
	if src == nil {
		*l = InfluenceEventIDList{}
		return nil
	}
	var raw string
	switch v := src.(type) {
	case string:
		raw = v
	case []byte:
		raw = string(v)
	default:
		return fmt.Errorf("InfluenceEventIDList 无法从 %T 扫描", src)
	}
	ids, err := ParseInfluenceEventIDsJSON(raw)
	if err != nil {
		return err
	}
	*l = InfluenceEventIDList(ids)
	return nil
}

// Value 写入数据库 JSON 文本。
func (l InfluenceEventIDList) Value() (driver.Value, error) {
	if l == nil {
		return "[]", nil
	}
	b, err := json.Marshal([]int64(l))
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

// ParseInfluenceEventIDsJSON 解析库内或表单 JSON 数组；空串视为空名单。
func ParseInfluenceEventIDsJSON(raw string) ([]int64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "null" {
		return []int64{}, nil
	}
	if strings.HasPrefix(raw, "[") {
		var ids []int64
		if err := json.Unmarshal([]byte(raw), &ids); err != nil {
			return nil, err
		}
		if ids == nil {
			return []int64{}, nil
		}
		return ids, nil
	}
	// 兼容逗号分隔，便于 multipart 调试。
	parts := strings.Split(raw, ",")
	out := make([]int64, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		n, err := strconv.ParseInt(p, 10, 64)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, nil
}
