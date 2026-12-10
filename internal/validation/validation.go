// Package validation 解码受限制的配置错误，但不保留响应载荷
package validation

import (
	"encoding/json"
	"math"
	"regexp"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// fieldPath 匹配模式标识符和嵌套属性选择器
var fieldPath = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*(\.[A-Za-z0-9_-]+)*$`)

// Decode 保留一个有效的字段引用和一个可选的完整范围，这些范围来自错误载荷
func Decode(raw json.RawMessage) *sdkerrors.FieldValidation {
	var payload struct {
		Validation json.RawMessage `json:"validation"`
	}

	if json.Unmarshal(raw, &payload) != nil || len(payload.Validation) == 0 {
		return nil
	}

	var value struct {
		Field   string          `json:"field"`
		Minimum json.RawMessage `json:"minimum"`
		Maximum json.RawMessage `json:"maximum"`
		Unit    json.RawMessage `json:"unit"`
	}

	if json.Unmarshal(payload.Validation, &value) != nil || len(value.Field) > 128 || !fieldPath.MatchString(value.Field) {
		return nil
	}

	result := &sdkerrors.FieldValidation{Field: value.Field}

	if len(value.Minimum) == 0 && len(value.Maximum) == 0 && len(value.Unit) == 0 {
		return result
	}

	// 采用与 TypeScript SDK 相同的安全范围，实现完整的整数界限
	var minimum, maximum *float64
	var unit string

	if json.Unmarshal(value.Minimum, &minimum) != nil || json.Unmarshal(value.Maximum, &maximum) != nil ||
		json.Unmarshal(value.Unit, &unit) != nil || minimum == nil || maximum == nil || *minimum > *maximum ||
		*minimum < -9007199254740991 || *maximum > 9007199254740991 || math.Trunc(*minimum) != *minimum || math.Trunc(*maximum) != *maximum {
		return nil
	}

	if unit != "number" && unit != "characters" && unit != "bytes" && unit != "items" {
		return nil
	}

	lower, upper := int64(*minimum), int64(*maximum)
	result.Minimum, result.Maximum, result.Unit = &lower, &upper, unit
	return result
}
