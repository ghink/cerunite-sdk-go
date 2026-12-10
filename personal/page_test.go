package personal

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// pageServer 根据选定的分页元数据，为会话列表提供响应
func pageServer(body *string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte(*body)) }))
}

// sessionItems 显示选定的会话条目数量
func sessionItems(count int) string {
	items := make([]string, count)

	for index := range items {
		items[index] = fmt.Sprintf(`{"id":"session-%d"}`, index)
	}

	return fmt.Sprintf("[%s]", strings.Join(items, ","))
}

// TestPersonalPageSizeFollowsServer 服务器声明可以接受任何一致的页面大小
func TestPersonalPageSizeFollowsServer(t *testing.T) {
	body := ""
	server := pageServer(&body)
	defer server.Close()
	client, err := New(Config{APIOrigin: server.URL, Token: personalFixtureToken(), AllowLocalHTTP: true})

	if err != nil {
		t.Fatal(err)
	}

	for _, item := range []struct{ size, count int }{{50, 50}, {100, 100}, {25, 3}, {1, 1}, {pageSizeLimit, 0}} {
		body = fmt.Sprintf(`{"items":%s,"total":%d,"page":1,"page_size":%d}`, sessionItems(item.count), item.count, item.size)
		page, err := client.Sessions(context.Background(), 1)

		if err != nil || page.PageSize != item.size || len(page.Items) != item.count {
			t.Fatal("consistent page was rejected", item.size, item.count, err)
		}
	}
}

// TestPersonalPageConsistency 拒绝与请求或自身项目相矛盾的分页元数据
func TestPersonalPageConsistency(t *testing.T) {
	body := ""
	server := pageServer(&body)
	defer server.Close()
	client, err := New(Config{APIOrigin: server.URL, Token: personalFixtureToken(), AllowLocalHTTP: true})

	if err != nil {
		t.Fatal(err)
	}

	for name, invalid := range map[string]string{
		"more items than the page size": fmt.Sprintf(`{"items":%s,"total":3,"page":1,"page_size":2}`, sessionItems(3)),
		"missing page size":             `{"items":[],"total":0,"page":1}`,
		"negative page size":            `{"items":[],"total":0,"page":1,"page_size":-1}`,
		"unbounded page size":           fmt.Sprintf(`{"items":[],"total":0,"page":1,"page_size":%d}`, pageSizeLimit+1),
		"negative total":                `{"items":[],"total":-1,"page":1,"page_size":50}`,
		"missing items":                 `{"total":0,"page":1,"page_size":50}`,
		"another page":                  `{"items":[],"total":0,"page":2,"page_size":50}`,
	} {
		body = invalid

		if _, err := client.Sessions(context.Background(), 1); !errors.Is(err, sdkerrors.ErrInvalidPersonalPage) {
			t.Fatal("inconsistent page was accepted", name, err)
		}
	}
}

// TestPersonalTimeoutDefault 用默认的有限时间替代缺失或无效的调用者超时
func TestPersonalTimeoutDefault(t *testing.T) {
	for _, timeout := range []time.Duration{0, -time.Second} {
		client, err := New(Config{
			APIOrigin: "https://api.example.com", Token: personalFixtureToken(), HTTPClient: &http.Client{Timeout: timeout},
		})

		if err != nil || client.http.Timeout != 10*time.Second {
			t.Fatal("unbounded timeout was accepted", timeout, err)
		}
	}
}
