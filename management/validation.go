package management

import (
	"encoding/json"
	"strings"

	"git.ghink.net/ghink/cerunite-sdk-go/internal/validation"
)

// 阶段名称用于指代拒绝了管理请求的那个端点
const (
	// StageToken 标记由令牌端点拒绝，其中机器凭据本身被拒绝了
	StageToken = "management_token"
	// StageResource 资源操作导致拒绝处理
	StageResource = "management_resource"
	// StageRevocation 通过撤销端点标记拒绝行为
	StageRevocation = "management_revoke"
)

// managementStage 将端点名称指定为请求路径所属的路径
func managementStage(path string) string {
	switch {
	case path == "/management/token":
		return StageToken
	case path == "/management/revoke":
		return StageRevocation
	}

	return StageResource
}

// protocolCode 保留一个有限的下划线 OAuth 错误代码
func protocolCode(raw []byte) string {
	var payload struct {
		Error string `json:"error"`
	}

	if json.Unmarshal(raw, &payload) != nil || len(payload.Error) == 0 || len(payload.Error) > 64 {
		return ""
	}

	for _, char := range payload.Error {
		if char != '_' && (char < 'a' || char > 'z') {
			return ""
		}
	}

	return payload.Error
}

// managementRejection 保持凭据端点和资源字段数据的 OAuth 代码一致性，以确保资源封装的连贯性
func managementRejection(status int, path string, raw []byte) *Error {
	failure := &Error{Status: status}

	// 令牌端点返回 OAuth 错误，管理资源返回业务错误，按请求路径选用解析方式
	if !strings.HasPrefix(path, "/management/v1/") {
		failure.Code = protocolCode(raw)
		return failure
	}

	if status < 400 || status >= 500 {
		return failure
	}

	var envelope struct {
		Code int             `json:"code"`
		Key  string          `json:"error_key"`
		Data json.RawMessage `json:"data"`
	}

	if json.Unmarshal(raw, &envelope) == nil && envelope.Code == status && envelope.Key == "field_validation" {
		failure.Validation = validation.Decode(envelope.Data)
	}

	return failure
}
