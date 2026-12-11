package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"git.ghink.net/ghink/cerunite-sdk-go/internal/transport"
	"git.ghink.net/ghink/cerunite-sdk-go/internal/validation"
	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// envelope 模仿 API 结果和拒绝消息共享的 JSON 包装格式
type envelope struct {
	ErrorKey  json.RawMessage `json:"error_key"`
	ErrorCode json.RawMessage `json:"error_code"`
	Code      *int            `json:"code"`
	Message   json.RawMessage `json:"msg"`
	Data      json.RawMessage `json:"data"`
}

// defaultResponseLimit 限制普通 API 响应和下载的最大字节数
const defaultResponseLimit = 8 << 20

// templateResponseLimit 为 4 MiB 的模板配置预留 JSON 转义和外层响应所需的空间
const templateResponseLimit = (4<<20)*6 + (1 << 20)

// jsonResponseLimit 仅在成功读取或写入含邮件模板的设置时扩大响应上限
func jsonResponseLimit(method, path string, status int) int {
	if status < 200 || status >= 300 {
		return defaultResponseLimit
	}
	resource, _, _ := strings.Cut(path, "?")
	resource = strings.TrimSuffix(resource, "/")
	switch method {
	case http.MethodPost:
		if resource == "/admin/clients" {
			return templateResponseLimit
		}
	case http.MethodGet, http.MethodPatch:
		id, matched := strings.CutPrefix(resource, "/admin/clients/")
		if resource == "/admin/settings" || matched && id != "" && !strings.Contains(id, "/") {
			return templateResponseLimit
		}
	}
	return defaultResponseLimit
}

// readResponse 读取有限制的响应体并关闭传输流
func readResponse(response *http.Response, limit int) ([]byte, error) {
	// 先按上限读取响应体，再把完整内容交给协议解码器
	body, oversized, err := transport.ReadBody(response, limit)

	if err != nil {
		failure := sdkerrors.NewAPIError[ErrorCode](response.StatusCode, 0, sdkerrors.ErrAPITransport.WithContext("api_response").WithCause(err))
		return nil, transport.RateLimit(response, failure)
	}

	if oversized {
		return nil, transport.RateLimit(response, responseFailure(response.StatusCode, 0, "response_size", nil))
	}

	return body, nil
}

// errorKey 保留有限制的可机器读取的恢复操作
func errorKey(raw json.RawMessage) string {
	return identifier(raw, false)
}

// errorCode 保留一个有限制的机器可读故障标识符
func errorCode(raw json.RawMessage) ErrorCode {
	return ErrorCode(identifier(raw, true))
}

// identifier 保留一个有限范围的小写标识符，可选中包含数字
func identifier(raw json.RawMessage, digits bool) string {
	var value string

	if json.Unmarshal(raw, &value) != nil || len(value) == 0 || len(value) > 64 {
		return ""
	}

	for _, char := range value {
		letter := char == '_' || (char >= 'a' && char <= 'z')

		if !letter && !(digits && char >= '0' && char <= '9') {
			return ""
		}
	}

	return value
}

// publicMessage 在拒绝时，最多保留 512 个字符的发布消息
func publicMessage(raw json.RawMessage) string {
	var value string

	if json.Unmarshal(raw, &value) != nil {
		return ""
	}

	if text := []rune(value); len(text) > 512 {
		return string(text[:512])
	}

	return value
}

// rejection 将被拒绝的包裹映射至其稳定状态、密钥、消息、重试延迟以及字段元数据
func rejection(response *http.Response, wrapper envelope) *Error {
	failure := &Error{
		Status: response.StatusCode, Code: *wrapper.Code, ErrorKey: errorKey(wrapper.ErrorKey), ErrorCode: errorCode(wrapper.ErrorCode),
		PublicMessage: publicMessage(wrapper.Message), RetryAfter: responseRetryAfter(response),
	}

	if failure.ErrorKey == "field_validation" && failure.Status >= 400 && failure.Status < 500 && failure.Code == failure.Status {
		failure.Validation = validation.Decode(wrapper.Data)
	}

	return failure
}

// unwrap 验证 JSON 封装格式是否正确，并返回被接受的请求的数据
func unwrap(response *http.Response, body []byte) (envelope, error) {
	var wrapper envelope
	err := json.Unmarshal(body, &wrapper)

	if err != nil || wrapper.Code == nil || wrapper.Data == nil {
		return envelope{}, transport.RateLimit(response, responseFailure(response.StatusCode, 0, "response_envelope", err))
	}

	if response.StatusCode < 200 || response.StatusCode >= 300 || (*wrapper.Code != response.StatusCode && *wrapper.Code != 200) {
		return envelope{}, transport.RateLimit(response, rejection(response, wrapper))
	}

	return wrapper, nil
}

// decodeData 将接受的数据解码为所需的结果
func decodeData(response *http.Response, wrapper envelope, output any) error {
	if output == nil {
		return nil
	}

	if err := json.Unmarshal(wrapper.Data, output); err != nil {
		return responseFailure(response.StatusCode, *wrapper.Code, "response_data", err)
	}

	return nil
}

// decode 验证 JSON 封装格式，并解码其解包后的数据
func decode(response *http.Response, body []byte, output any) error {
	wrapper, err := unwrap(response, body)

	if err != nil {
		return err
	}

	return decodeData(response, wrapper, output)
}

// downloadRejection 处理被拒绝的出口时的错误信息，或回退到其 HTTP 状态
func downloadRejection(response *http.Response, body []byte) error {
	failure := decode(response, body, nil)

	if errors.Is(failure, sdkerrors.ErrAPIRejected) {
		return failure
	}

	return transport.RateLimit(response, &Error{Status: response.StatusCode, RetryAfter: responseRetryAfter(response)})
}
