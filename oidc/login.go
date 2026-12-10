package oidc

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/internal/trustedurl"
	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// Transaction 存储浏览器绑定、PKCE 凭证和请求的登录参数
type Transaction struct {
	// Issuer 标识拥有该凭证的签发方
	Issuer string
	// ClientID 标识拥有该应用程序的应用程序
	ClientID string
	// Subject 绑定预期的账号
	Subject string
	// Actor 绑定预期的管理员
	Actor string
	// Scopes 记录所请求的身份权限
	Scopes []string
	// Purpose 分别处理登录凭证、注销凭证和冒充凭证
	Purpose string
	// Nonce 绑定返回的身份令牌
	Nonce string
	// Verifier 验证代码的所有权
	Verifier string
	// RedirectURI 绑定已注册的回调
	RedirectURI string
	// BindingHash 绑定发起的浏览器会话
	BindingHash [32]byte
	// ExpiresAt 限制待处理事务的生命周期
	ExpiresAt time.Time
}

// TransactionStore 存储并原子性地消费私有登录事务
type TransactionStore interface {
	// Put 按 state 保存待处理事务，若同键记录已存在则保留原记录
	Put(ctx context.Context, stateKey string, transaction Transaction) error
	// Consume 原子地删除并返回状态键的活跃事务
	Consume(ctx context.Context, stateKey string) (Transaction, error)
}

// MemoryTransactionStore 在内存中保存一次性登录事务，并限制存储数量
type MemoryTransactionStore struct {
	mu      sync.Mutex
	entries map[string]Transaction
	counts  map[string]int
	now     func() time.Time
}

// NewMemoryTransactionStore 创建一种内存中的一次性登录事务存储，具有限制作用
func NewMemoryTransactionStore() *MemoryTransactionStore {
	return &MemoryTransactionStore{entries: make(map[string]Transaction)}
}

// Put 存储一个待处理的登录事务，直到其到期
func (m *MemoryTransactionStore) Put(ctx context.Context, state string, tx Transaction) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.entries == nil {
		m.entries = make(map[string]Transaction)
	}
	if m.counts == nil {
		m.counts = make(map[string]int)
	}

	now := m.currentTime()
	purpose := transactionPurpose(tx.Purpose)
	if len(m.entries) >= 10000 || m.counts[purpose] >= 2500 {
		m.pruneExpired(now)
	}
	if len(m.entries) >= 10000 || m.counts[purpose] >= 2500 {
		return sdkerrors.ErrTooManyPendingLogins
	}

	// 替换已有事务前先处理原记录的用途计数，避免占用两个配额
	if entry, exists := m.entries[state]; exists {
		if now.Before(entry.ExpiresAt) {
			return sdkerrors.ErrDuplicateLoginState
		}
		m.remove(state, entry)
	}
	m.entries[state] = tx
	m.counts[purpose]++
	return nil
}

// transactionPurpose 将内置流程与自定义事务分开归类
func transactionPurpose(purpose string) string {
	switch purpose {
	case "login", "logout", "impersonation":
		return purpose
	default:
		return ""
	}
}

// currentTime 读取存储时钟
func (m *MemoryTransactionStore) currentTime() time.Time {
	if m.now != nil {
		return m.now()
	}
	return time.Now()
}

// pruneExpired 释放不再可使用的条目
func (m *MemoryTransactionStore) pruneExpired(now time.Time) {
	for key, entry := range m.entries {
		if !now.Before(entry.ExpiresAt) {
			m.remove(key, entry)
		}
	}
}

// remove 发布一个待处理的条目及其用途许可
func (m *MemoryTransactionStore) remove(state string, entry Transaction) {
	delete(m.entries, state)
	m.counts[transactionPurpose(entry.Purpose)]--
}

// Consume 原子地删除并返回匹配的登录事务
func (m *MemoryTransactionStore) Consume(ctx context.Context, state string) (Transaction, error) {
	if err := ctx.Err(); err != nil {
		return Transaction{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	tx, ok := m.entries[state]
	if !ok {
		return Transaction{}, sdkerrors.ErrInvalidCallback
	}
	m.remove(state, tx)
	if !m.currentTime().Before(tx.ExpiresAt) {
		return Transaction{}, sdkerrors.ErrInvalidCallback
	}

	return tx, nil
}

// LoginOptions 包含登录尝试的作用域、回调和浏览器绑定
type LoginOptions struct {
	// RedirectURI 选择已注册的回调
	RedirectURI string
	// BrowserBinding 绑定发起的浏览器会话
	BrowserBinding string
	// Scopes 选择请求的身份权限
	Scopes []string
	// UILocales 提供首选的接口语言
	UILocales string
}

// randomValue 生成具有加密随机性的事务值
func randomValue() (string, error) {
	var value [32]byte

	if _, e := rand.Read(value[:]); e != nil {
		return "", sdkerrors.ErrRandomSource.WithContext("random.generate").WithCause(e)
	}

	return base64.RawURLEncoding.EncodeToString(value[:]), nil
}

// NewBrowserBinding 生成随机的浏览器会话绑定
func NewBrowserBinding() (string, error) { return randomValue() }

// transactionKey 根据签发方、客户端和事务目的分离存储的凭证
func (c *Client) transactionKey(purpose, state string) string {
	namespace := sha256.Sum256([]byte(strings.Join([]string{c.config.Issuer, c.config.ClientID}, "\x00")))
	return strings.Join([]string{purpose, base64.RawURLEncoding.EncodeToString(namespace[:]), state}, ":")
}

// BeginLogin 创建与浏览器相关的 PKCE 事务和授权地址
func (c *Client) BeginLogin(ctx context.Context, options LoginOptions) (string, error) {
	if len(options.BrowserBinding) < 32 || len(options.BrowserBinding) > 1024 {
		return "", sdkerrors.ErrBrowserBindingRequired
	}

	if _, e := trustedurl.Callback(options.RedirectURI, c.config.AllowLocalHTTP); e != nil {
		return "", sdkerrors.ErrInvalidLoginRedirect.WithContext("login_begin.redirect").WithCause(e)
	}

	scopes, e := browserLoginScopes(options)
	if e != nil {
		return "", e
	}
	doc, e := c.Discover(ctx)
	if e != nil {
		return "", e
	}

	// 生成一次性浏览器凭证
	state, e := randomValue()

	if e != nil {
		return "", e
	}

	nonce, e := randomValue()

	if e != nil {
		return "", e
	}

	verifier, e := randomValue()

	if e != nil {
		return "", e
	}

	u := c.loginAddress(doc, options, scopes, state, nonce, verifier)
	tx := Transaction{
		Issuer:      c.config.Issuer,
		ClientID:    c.config.ClientID,
		Purpose:     "login",
		Nonce:       nonce,
		Verifier:    verifier,
		RedirectURI: options.RedirectURI,
		BindingHash: sha256.Sum256([]byte(options.BrowserBinding)),
		ExpiresAt:   time.Now().Add(10 * time.Minute),
	}

	if e = c.putTransaction(ctx, c.transactionKey("login", state), tx, "login_begin.store"); e != nil {
		return "", e
	}

	return u.String(), nil
}

// browserLoginScopes 对请求的浏览器身份范围进行标准化和验证
func browserLoginScopes(options LoginOptions) ([]string, error) {
	scopes := append([]string(nil), options.Scopes...)

	if len(scopes) == 0 {
		scopes = []string{"openid", "profile", "email"}
	}

	if !slices.Contains(scopes, "openid") {
		scopes = append([]string{"openid"}, scopes...)
	}
	if !validIdentityScopes(scopes, true) {
		return nil, sdkerrors.ErrUnsupportedIdentityScope.WithContext("login_begin.scopes")
	}

	return scopes, nil
}

// loginAddress 从绑定的浏览器凭证中构建授权地址
func (c *Client) loginAddress(doc Discovery, options LoginOptions, scopes []string, state, nonce, verifier string) *url.URL {
	// 浏览器拿到的是 PKCE 挑战值，原校验值留到授权码兑换阶段
	challenge := sha256.Sum256([]byte(verifier))
	u, _ := url.Parse(doc.AuthorizationEndpoint)
	q := url.Values{
		"client_id":             {c.config.ClientID},
		"redirect_uri":          {options.RedirectURI},
		"response_type":         {"code"},
		"scope":                 {strings.Join(scopes, " ")},
		"state":                 {state},
		"nonce":                 {nonce},
		"code_challenge":        {base64.RawURLEncoding.EncodeToString(challenge[:])},
		"code_challenge_method": {"S256"},
	}

	if options.UILocales != "" {
		q.Set("ui_locales", options.UILocales)
	}

	fields := q.Encode()
	if u.RawQuery != "" {
		fields = strings.Join([]string{u.RawQuery, fields}, "&")
	}
	u.RawQuery = fields
	return u
}

// LoginResult 包含已验证的令牌和完成登录的身份信息
type LoginResult struct {
	// Tokens 包含已颁发的身份凭据
	Tokens TokenSet
	// Claims 包含已验证的身份凭证
	Claims *Claims
}

// CompleteLogin 消费已绑定的事务并验证返回的身份
// 验证失败时，TokenVerificationError 保留已签发的令牌响应
func (c *Client) CompleteLogin(ctx context.Context, callbackURL, browserBinding string) (*LoginResult, error) {
	callback, q, e := parseCallbackURL(callbackURL)
	if e != nil {
		return nil, e
	}
	return c.completeLogin(ctx, q, browserBinding, callback)
}

// CompleteLoginQuery 使用已注册路由的查询参数消费浏览器凭证
// 验证失败时，TokenVerificationError 保留已签发的令牌响应
func (c *Client) CompleteLoginQuery(ctx context.Context, query url.Values, browserBinding string) (*LoginResult, error) {
	return c.completeLogin(ctx, query, browserBinding, nil)
}

// completeLogin 准备发现信息，发起浏览器事务，并验证交换的身份信息
func (c *Client) completeLogin(ctx context.Context, q url.Values, binding string, callback *url.URL) (*LoginResult, error) {
	if err := checkCallbackQuery(q); err != nil {
		return nil, err
	}
	code, rejection := q.Get("code"), q.Get("error")
	var doc Discovery
	if code != "" && rejection == "" {
		var err error
		doc, err = c.Discover(ctx)
		if err != nil {
			return nil, err
		}
	}

	tx, err := c.consumeBoundCallback(ctx, q, binding, "login", callback)
	if err != nil {
		return nil, err
	}
	if rejection != "" {
		return nil, callbackFailure(rejection)
	}
	if code == "" {
		return nil, sdkerrors.ErrInvalidCallback
	}

	// 记录兑换开始时间，并使用本次登录保存的 nonce 校验返回的身份令牌
	started := time.Now()
	tokens, e := c.exchangeTokens(
		ctx, doc,
		url.Values{"grant_type": {"authorization_code"}, "code": {code}, "redirect_uri": {tx.RedirectURI}, "code_verifier": {tx.Verifier}},
	)

	if e != nil {
		return nil, e
	}

	// 校验令牌的身份声明和本次登录的绑定，通过后才允许调用方使用
	return c.verifyLoginTokens(ctx, tokens, started, tx.Nonce, "login")
}

// parseCallbackURL 读取绝对回调地址及其查询参数
func parseCallbackURL(callbackURL string) (*url.URL, url.Values, error) {
	u, e := url.Parse(callbackURL)

	if e != nil || u.Hostname() == "" || u.Opaque != "" || u.User != nil || strings.Contains(callbackURL, "#") ||
		(u.Scheme != "https" && u.Scheme != "http") || len(callbackURL) > 32768 {
		return nil, nil, sdkerrors.ErrInvalidCallback.WithContext("callback.url").WithCause(e)
	}

	// 按字段解析回调查询串，使后续校验能够识别重复参数
	q, e := url.ParseQuery(u.RawQuery)

	if e != nil {
		return nil, nil, sdkerrors.ErrInvalidCallback.WithContext("callback.query").WithCause(e)
	}
	return u, q, nil
}

// checkCallbackQuery 检查回调参数的基数和长度
func checkCallbackQuery(q url.Values) error {
	if len(q["state"]) != 1 || len(q.Get("state")) != 43 {
		return sdkerrors.ErrInvalidCallback
	}

	for _, key := range []string{"code", "error", "iss"} {
		if len(q[key]) > 1 || len(q.Get(key)) > 4096 {
			return sdkerrors.ErrInvalidCallback
		}
	}
	return nil
}

// consumeBoundCallback 验证该事务，并检查其浏览器、签发方和回调绑定
func (c *Client) consumeBoundCallback(ctx context.Context, q url.Values, browserBinding, purpose string, callback *url.URL) (Transaction, error) {
	// 从存储中消费一次性事务，后续核对只能使用这次取出的状态
	tx, e := c.consumeTransaction(ctx, c.transactionKey(purpose, q.Get("state")), "callback.consume")

	if e != nil {
		return Transaction{}, e
	}

	base, err := trustedurl.Callback(tx.RedirectURI, c.config.AllowLocalHTTP)
	binding := sha256.Sum256([]byte(browserBinding))

	if tx.Issuer != c.config.Issuer ||
		tx.ClientID != c.config.ClientID ||
		tx.Purpose != purpose ||
		len(browserBinding) < 32 || len(browserBinding) > 1024 ||
		subtle.ConstantTimeCompare(binding[:], tx.BindingHash[:]) != 1 ||
		!time.Now().Before(tx.ExpiresAt) ||
		err != nil || !matchesFixedQuery(q, base.Query()) ||
		purpose == "login" && (!opaque32(tx.Nonce) || !opaque32(tx.Verifier)) ||
		callback != nil && (callback.Scheme != base.Scheme || callback.Host != base.Host || callbackPath(callback) != callbackPath(base)) {
		return Transaction{}, sdkerrors.ErrInvalidCallback.WithContext("callback.binding").WithCause(err)
	}

	if issuer := q.Get("iss"); issuer != "" && issuer != c.config.Issuer {
		return Transaction{}, sdkerrors.ErrInvalidCallback
	}

	if strings.HasPrefix(strings.ToLower(c.config.ClientID), "https://") && q.Get("iss") == "" {
		return Transaction{}, sdkerrors.ErrInvalidCallback
	}

	return tx, nil
}

// callbackPath 返回在 HTTP 请求中发送的回调的转义路径
func callbackPath(address *url.URL) string {
	if address.Path == "" {
		return "/"
	}
	return address.EscapedPath()
}

// matchesFixedQuery 需要按原始顺序使用每个已注册的值
func matchesFixedQuery(actual, registered url.Values) bool {
	for key, expected := range registered {
		if !slices.Equal(actual[key], expected) {
			return false
		}
	}
	return true
}

// BeginLogout 创建与浏览器绑定的应用注销请求
func (c *Client) BeginLogout(ctx context.Context, idToken, postLogoutURI, browserBinding string) (string, error) {
	if idToken == "" || len(idToken) > 65536 || len(browserBinding) < 32 || len(browserBinding) > 1024 {
		return "", sdkerrors.ErrInvalidLogoutOptions.WithContext("logout_begin.input")
	}

	if _, e := trustedurl.Callback(postLogoutURI, c.config.AllowLocalHTTP); e != nil {
		return "", sdkerrors.ErrInvalidLogoutOptions.WithContext("logout_begin.redirect").WithCause(e)
	}

	// 从颁发者的发现文档取得当前协议端点，再构造本次请求
	doc, e := c.Discover(ctx)

	if e != nil {
		return "", e
	}

	if doc.EndSessionEndpoint == "" {
		return "", sdkerrors.ErrNoEndSessionEndpoint
	}

	state, e := randomValue()

	if e != nil {
		return "", e
	}

	// 将注销功能绑定到发起的浏览器会话中
	tx := Transaction{
		Issuer:      c.config.Issuer,
		ClientID:    c.config.ClientID,
		Purpose:     "logout",
		RedirectURI: postLogoutURI,
		BindingHash: sha256.Sum256([]byte(browserBinding)),
		ExpiresAt:   time.Now().Add(10 * time.Minute),
	}

	if e = c.putTransaction(ctx, c.transactionKey("logout", state), tx, "logout_begin.store"); e != nil {
		return "", e
	}

	u, _ := url.Parse(doc.EndSessionEndpoint)
	u.RawQuery = url.Values{"id_token_hint": {idToken}, "client_id": {c.config.ClientID}, "post_logout_redirect_uri": {postLogoutURI}, "state": {state}}.Encode()
	return u.String(), nil
}

// CompleteLogout 验证并调用应用注销回调
func (c *Client) CompleteLogout(ctx context.Context, callbackURL, browserBinding string) error {
	callback, q, e := parseCallbackURL(callbackURL)
	if e != nil {
		return e
	}
	return c.completeLogout(ctx, q, browserBinding, callback)
}

// CompleteLogoutQuery 验证在已注册注销回调路由上接收到的查询值
func (c *Client) CompleteLogoutQuery(ctx context.Context, query url.Values, browserBinding string) error {
	return c.completeLogout(ctx, query, browserBinding, nil)
}

// completeLogout 消耗一个绑定的注销回调，并对任何签发方拒绝进行分类
func (c *Client) completeLogout(ctx context.Context, query url.Values, binding string, callback *url.URL) error {
	if err := checkCallbackQuery(query); err != nil {
		return err
	}
	if _, err := c.consumeBoundCallback(ctx, query, binding, "logout", callback); err != nil {
		return err
	}
	if code := query.Get("error"); code != "" {
		return callbackFailure(code)
	}
	return nil
}
