package api

import (
	"encoding/json"
	"strings"
)

// issuedText 从凭据投递中读取一个非空文本字段
func issuedText(raw json.RawMessage) string {
	var value string
	if json.Unmarshal(raw, &value) != nil {
		return ""
	}
	return strings.TrimSpace(value)
}

// validIssuedField 验证一个必需的投递值与其声明的协议类型是否匹配
func validIssuedField(raw json.RawMessage, rule, kind string) bool {
	switch rule {
	case "string":
		return issuedText(raw) != ""
	case "clientKind":
		return kind == "public" || kind == "confidential"
	case "clientSecret":
		return kind == "public" && raw == nil || issuedText(raw) != ""
	case "number":
		var seconds int64
		return json.Unmarshal(raw, &seconds) == nil && seconds > 0 && seconds <= 1<<53-1
	case "strings":
		return validIssuedStrings(raw)
	case "id", "uid", "client_id":
		var record map[string]json.RawMessage
		return json.Unmarshal(raw, &record) == nil && issuedText(record[rule]) != ""
	}
	return false
}

// validIssuedStrings 验证每个传递的编码是否为非空字符串
func validIssuedStrings(raw json.RawMessage) bool {
	var values []string
	if json.Unmarshal(raw, &values) != nil || len(values) == 0 {
		return false
	}
	for _, value := range values {
		if strings.TrimSpace(value) == "" {
			return false
		}
	}
	return true
}

// validIssuedResponse 在发布结果之前，验证已注册的凭据投递
func validIssuedResponse(operation Operation, data json.RawMessage) bool {
	fields := issuedFields[operation]
	if fields == nil {
		return true
	}
	var members map[string]json.RawMessage
	if json.Unmarshal(data, &members) != nil || members == nil {
		return false
	}
	var kind string
	if _, ok := fields["kind"]; ok && json.Unmarshal(members["kind"], &kind) != nil {
		return false
	}

	// 根据当前操作的响应契约逐字段检查，验证通过才将凭据交给调用方
	for field, rule := range fields {
		if !validIssuedField(members[field], rule, kind) {
			return false
		}
	}
	return true
}
