package oidc

import (
	"context"
	"sync"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/internal/coalesce"
)

// signingKeyCache 为一个已发布的地址共享检索、失败退避和缓存的密钥
type signingKeyCache struct {
	uri            string
	mu             sync.Mutex
	loads          coalesce.Group[keySet]
	keys           map[string]keyEntry
	keysExpire     time.Time
	keysFetchedAt  time.Time
	keysFetchError error
}

// signingKeys 选择当前发现文档所命名的键集的缓存
func (c *Client) signingKeys(uri string) *signingKeyCache {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.signing == nil || c.signing.uri != uri {
		c.signing = &signingKeyCache{uri: uri}
	}
	return c.signing
}

// cachedSigningKeys 返回当前的密钥集或最近的检索失败
func (c *signingKeyCache) cachedSigningKeys() (keySet, bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.keys) > 0 && time.Now().Before(c.keysExpire) {
		return keySet{keys: c.keys, expires: c.keysExpire}, true, nil
	}

	if c.keysFetchError != nil && time.Since(c.keysFetchedAt) < 10*time.Second {
		return keySet{}, true, c.keysFetchError
	}
	return keySet{}, false, nil
}

// loadSigningKeys 在缓存锁之外获取并发布经过验证的密钥集
func (c *signingKeyCache) loadSigningKeys(ctx context.Context, client *Client) (keySet, error) {
	snapshot, err := client.fetchKeys(ctx, c.uri)
	c.mu.Lock()
	c.keysFetchedAt, c.keysFetchError = time.Now(), err
	if err == nil {
		c.keys, c.keysExpire = snapshot.keys, snapshot.expires
	}
	c.mu.Unlock()
	return snapshot, err
}

// prepareSigningKeys 确保在轮换凭据之前，已验证的密钥是可用的
func (c *Client) prepareSigningKeys(ctx context.Context, doc Discovery) error {
	cache := c.signingKeys(doc.JWKSURI)
	if _, ready, err := cache.cachedSigningKeys(); ready {
		return err
	}

	// 合并并发的密钥加载，在实际访问网络前再检查一次缓存
	_, err := cache.loads.Do(ctx, func(ctx context.Context) (keySet, error) {
		if snapshot, ready, err := cache.cachedSigningKeys(); ready {
			return snapshot, err
		}
		return cache.loadSigningKeys(ctx, c)
	}, issuerLoadCancelled)
	return err
}
