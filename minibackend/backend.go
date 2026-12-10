package minibackend

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/internal/trustedurl"
	"git.ghink.net/ghink/cerunite-sdk-go/oidc"
	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// Config 配置单应用原生登录处理程序
type Config struct {
	// Client 为公共本地应用执行签发方操作
	Client *oidc.Client
	// ConnectionID 选择已配置的平台连接
	ConnectionID string
	// RedirectURI 设置与签发方注册的应用回调
	RedirectURI string
	// Origin 独立于请求头，指定确切的业务 API 来源
	Origin string
	// AllowLocalHTTP 允许业务源和重定向 URI 进行回传 HTTP 请求
	AllowLocalHTTP bool
	// MaxSessions 保留会话，包括待清理的会话，默认设置为 1000，且限制在 10000 个以内
	MaxSessions int
	// AnonymousTTL 限制初始未认证的会话，默认设置为十分钟，且最长不超过一小时
	AnonymousTTL time.Duration
	// SessionTTL 从验证登录开始，默认设置为 30 分钟，且限制为 30 天
	SessionTTL time.Duration
	// ClientAddress 为配额解析一个受信任的客户端 IP，默认情况下直接转发到直接对等方，不转发标头
	ClientAddress func(*http.Request) string
}

// miniBusinessSession 保留已验证的身份和待清理的单个业务凭据
type miniBusinessSession struct {
	mu             sessionMutex
	expires        time.Time
	flow           *oidc.MiniLogin
	login          *oidc.LoginResult
	accessDeadline time.Time
	verification   *oidc.TokenVerificationError
	closing        bool
}

// miniBootstrapLimit 统计一个地址配额窗口内的匿名会话请求数量
type miniBootstrapLimit struct {
	until time.Time
	count int
}

// Backend 负责处理原生登录和内存中的不透明业务会话
type Backend struct {
	config   Config
	host     string
	mu       sync.Mutex
	sessions map[string]*miniBusinessSession // 哈希处理，不要使用原始业务令牌
	limits   map[string]miniBootstrapLimit
	now      func() time.Time
	closed   bool
}

// New 验证配置并创建业务会话的 HTTP 处理程序
func New(cfg Config) (*Backend, error) {
	if !cfg.Client.IsPublic() || cfg.ConnectionID == "" || len(cfg.ConnectionID) > 128 {
		return nil, sdkerrors.ErrInvalidMiniBackendConfig.WithContext("mini_backend_config.client")
	}
	origin, err := trustedurl.Parse(cfg.Origin, cfg.AllowLocalHTTP)
	if err != nil || cfg.Origin != fmt.Sprintf("%s://%s", origin.Scheme, origin.Host) {
		return nil, sdkerrors.ErrInvalidBusinessAPIOrigin.WithContext("mini_backend_config.origin").WithCause(err)
	}
	if _, err = trustedurl.Callback(cfg.RedirectURI, cfg.AllowLocalHTTP); err != nil {
		return nil, sdkerrors.ErrInvalidMiniBackendRedirect.WithContext("mini_backend_config.redirect").WithCause(err)
	}

	// 为匿名访问权限和认证有效期设定独立限制
	if cfg.MaxSessions == 0 {
		cfg.MaxSessions = 1000
	}
	if cfg.AnonymousTTL == 0 {
		cfg.AnonymousTTL = 10 * time.Minute
	}
	if cfg.ClientAddress == nil {
		cfg.ClientAddress = directClientAddress
	}
	if cfg.SessionTTL == 0 {
		cfg.SessionTTL = 30 * time.Minute
	}
	if cfg.MaxSessions < 1 || cfg.MaxSessions > 10000 || cfg.AnonymousTTL < time.Minute || cfg.AnonymousTTL > time.Hour ||
		cfg.SessionTTL < time.Minute || cfg.SessionTTL > 30*24*time.Hour {
		return nil, sdkerrors.ErrInvalidMiniBackendLimits.WithContext("mini_backend_config.limits")
	}
	return &Backend{config: cfg, host: origin.Host, sessions: map[string]*miniBusinessSession{}, limits: map[string]miniBootstrapLimit{}, now: time.Now}, nil
}
