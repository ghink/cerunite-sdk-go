// Package sdkerrors 定义了稳定的 SDK 失败情况以及结构化的错误上下文
package sdkerrors

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"slices"
)

// Fault 标识一个稳定的 SDK 错误类别
type Fault struct{ message string }

// faults 在包初始化期间声明了稳定的类别
var faults []*Fault

// newFault 创建稳定的 SDK 错误类别
func newFault(message string) *Fault {
	fault := &Fault{message: message}
	faults = append(faults, fault)
	return fault
}

// Error 返回稳定的失败信息
func (e *Fault) Error() string {
	if e == nil {
		return ErrSDKFailure.message
	}
	return e.message
}

// WithContext 用操作注释说明失败情况
func (e *Fault) WithContext(operation string) *ContextError {
	if e == nil {
		return nil
	}
	return &ContextError{fault: e, cause: e, Operation: identifier(operation)}
}

// WithResourceID 用资源标识符标注失败情况
func (e *Fault) WithResourceID(id string) *ContextError {
	if e == nil {
		return nil
	}
	return &ContextError{fault: e, cause: e, ResourceID: resourceIdentifier(id)}
}

// ContextError 在消息中不暴露其原因，同时携带结构化的上下文
type ContextError struct {
	// Operation 标识失败的操作
	Operation string `json:"operation"`
	// ResourceID 标识受影响的资源
	ResourceID string `json:"resource_id"`
	fault      *Fault
	cause      error
}

// Error 返回稳定的消息，不包含诊断值
func (e *ContextError) Error() string {
	if e == nil || e.fault == nil {
		return ErrSDKFailure.Error()
	}
	return e.fault.Error()
}

// Unwrap 保留失败链
func (e *ContextError) Unwrap() error {
	if e == nil || e.cause == nil {
		return ErrSDKFailure
	}
	return e.cause
}

// WithResourceID 保留内部上下文并添加选定的标识符
func (e *ContextError) WithResourceID(id string) *ContextError {
	if e == nil {
		return nil
	}
	return wrapContext(e, identifier(e.Operation), resourceIdentifier(id))
}

// WithCause 在 SDK 失败类别之外，还保留了一个次要原因
func (e *ContextError) WithCause(cause error) *ContextError {
	if e == nil {
		return classifyCause(nil, cause)
	}
	out := *e

	if cause != nil {
		out.cause = errors.Join(e.Unwrap(), cause)
	}

	return &out
}

// WithContext 将失败与操作及稳定类别一起包装起来
func WithContext(err error, operation string) error {
	if err == nil {
		return nil
	}
	_, resources := contextIdentifiers(err)
	return wrapContext(err, identifier(operation), firstIdentifier(resources))
}

// WithResourceID 用有边界的资源标识符注释失败情况
func WithResourceID(err error, id string) error {
	if err == nil {
		return nil
	}
	operations, _ := contextIdentifiers(err)
	return wrapContext(err, firstIdentifier(operations), resourceIdentifier(id))
}

// WithCause 在不暴露其诊断文本的情况下，对非零原因进行分类
func WithCause(fault *Fault, cause error) error {
	if cause == nil {
		return nil
	}
	return classifyCause(fault, cause)
}

// classifyCause 保留提供的分类和次要错误链
func classifyCause(fault *Fault, cause error) *ContextError {
	if cause == nil {
		return nil
	}
	if fault == nil {
		fault = ErrSDKFailure
	}
	operations, resources := contextIdentifiers(cause)
	return &ContextError{fault: fault, cause: errors.Join(fault, cause),
		Operation: firstIdentifier(operations), ResourceID: firstIdentifier(resources)}
}

// wrapContext 保留已知的第一个分类和完整的错误链
func wrapContext(err error, operation, resourceID string) *ContextError {
	var fault *Fault

	if !errors.As(err, &fault) || fault == nil {
		fault = ErrSDKFailure
		err = errors.Join(fault, err)
	}

	return &ContextError{fault: fault, cause: err, Operation: operation, ResourceID: resourceID}
}

// Operations 按错误遍历顺序返回不同的操作标识符
func Operations(err error) []string {
	operations, _ := contextIdentifiers(err)
	return operations
}

// ResourceIDs 以错误遍历顺序返回不同的资源标识符
func ResourceIDs(err error) []string {
	_, resources := contextIdentifiers(err)
	return resources
}

// contextIdentifiers 收集与包装和合并的错误相关的有界诊断标识符
func contextIdentifiers(err error) (operations, resources []string) {
	pending := []error{err}
	for visited := 0; len(pending) > 0 && visited < 64; visited++ {
		current := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		if detail, ok := current.(*ContextError); ok {
			if detail == nil {
				continue
			}
			operations = appendIdentifier(operations, detail.Operation)
			resources = appendIdentifier(resources, detail.ResourceID)
		}

		// 同时遍历单一原因和多个原因的错误链，提取可公开的诊断标识
		switch chain := current.(type) {
		case interface{ Unwrap() []error }:
			children := chain.Unwrap()
			for index := min(len(children), 16) - 1; index >= 0; index-- {
				pending = append(pending, children[index])
			}
		case interface{ Unwrap() error }:
			pending = append(pending, chain.Unwrap())
		}
	}
	return operations, resources
}

// appendIdentifier 确保诊断标识符的唯一性
func appendIdentifier(values []string, value string) []string {
	if value = identifier(value); value != "" && !slices.Contains(values, value) {
		return append(values, value)
	}
	return values
}

// firstIdentifier 返回最近的可用诊断标识符
func firstIdentifier(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return values[0]
}

// resourceIdentifier URL 形式的标识符，不暴露其内容
func resourceIdentifier(value string) string {
	if simple := identifier(value); simple != "" {
		return simple
	}
	if len(value) > 4096 {
		return ""
	}
	u, err := url.Parse(value)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return ""
	}
	digest := sha256.Sum256([]byte(value))
	return fmt.Sprintf("url_%s", hex.EncodeToString(digest[:]))
}

// identifier 确保操作和资源标识符的安全性，以便于进行诊断
func identifier(value string) string {
	if len(value) > 128 {
		return ""
	}
	for _, char := range value {
		if !(char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' || char >= '0' && char <= '9' ||
			char == '_' || char == '.' || char == '-') {
			return ""
		}
	}
	return value
}

// ErrSDKFailure 标识未分类的 SDK 故障
var ErrSDKFailure = newFault("sdk failure")

// ErrOAuthRejected 标识被拒绝的 OAuth 操作
var ErrOAuthRejected = newFault("oauth request rejected")

// ErrRandomSource 标识失败的加密随机源
var ErrRandomSource = newFault("cryptographic random source unavailable")

// ErrManagementRejected 标识被拒绝的管理操作
var ErrManagementRejected = newFault("management request rejected")

// ErrPersonalRejected 标识被拒绝的个人操作
var ErrPersonalRejected = newFault("personal request rejected")

// ErrAPIInput 标识无效的 JSON API 请求
var ErrAPIInput = newFault("invalid api request")

// ErrAPIResponse 检测到无效的 JSON API 响应
var ErrAPIResponse = newFault("invalid api response")

// ErrAPIRejected 标识被拒绝的 JSON API 操作
var ErrAPIRejected = newFault("api request rejected")

// ErrAPITransport 标识失败的 JSON API 传输
var ErrAPITransport = newFault("api transport failed")

// String 返回无上下文的失败信息
func (e *ContextError) String() string { return e.Error() }

// GoString 返回一个无上下文的失败表示形式
func (e *ContextError) GoString() string { return e.Error() }
