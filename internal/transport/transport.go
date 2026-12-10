// Package transport 提供 API 客户端共享的有限 HTTP 行为
package transport

import (
	"io"
	"net/http"
	"time"
)

// NewClient 复制调用者的传输层，应用默认超时时间，拒绝重定向，并安装指定的 Cookie
func NewClient(base *http.Client, timeout time.Duration, jar http.CookieJar) *http.Client {
	client := http.Client{}

	if base != nil {
		client = *base
	}

	if client.Timeout <= 0 {
		client.Timeout = timeout
	}

	client.Jar = jar

	// 将重定向响应原样交给调用方，避免自动把请求发送到另一个地址
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &client
}

// ReadBody 读取并关闭响应体，并报告是否超过了限制
func ReadBody(response *http.Response, limit int) ([]byte, bool, error) {
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, int64(limit)+1))

	if err != nil {
		return nil, false, err
	}

	if len(body) > limit {
		return nil, true, nil
	}

	return body, false, nil
}
