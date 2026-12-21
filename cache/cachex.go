package cache

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

type Cache struct {
	st      store
	prefix  string
	enabled bool
}

func New(rds *redis.Redis, prefix string, enabled bool) *Cache {
	return &Cache{st: redisStore{rds: rds}, prefix: prefix, enabled: enabled}
}

func newWithStore(st store, prefix string, enabled bool) *Cache {
	return &Cache{st: st, prefix: prefix, enabled: enabled}
}

func NewMemory(prefix string, enabled bool) *Cache {
	return newWithStore(newMemoryStore(), prefix, enabled)
}

func (c *Cache) GetJSON(ctx context.Context, key string, dest any) bool {
	if !c.enabled {
		return false
	}

	val, err := c.st.Get(ctx, key)
	if err != nil {
		logx.WithContext(ctx).Errorf("cachex: get %s: %v", key, err)
		return false
	}
	if val == "" {
		return false
	}

	if err := json.Unmarshal([]byte(val), dest); err != nil {
		logx.WithContext(ctx).Errorf("cachex: unmarshal %s: %v", key, err)
		_, _ = c.st.Del(ctx, key)
		return false
	}
	return true
}

func (c *Cache) SetJSON(ctx context.Context, key string, val any, ttl time.Duration) {
	if !c.enabled || ttl <= 0 {
		return
	}

	buf, err := json.Marshal(val)
	if err != nil {
		logx.WithContext(ctx).Errorf("cachex: marshal %s: %v", key, err)
		return
	}
	if err := c.st.Setex(ctx, key, string(buf), int(ttl/time.Second)); err != nil {
		logx.WithContext(ctx).Errorf("cachex: set %s: %v", key, err)
	}
}

func (c *Cache) Del(ctx context.Context, keys ...string) {
	if !c.enabled || len(keys) == 0 {
		return
	}
	if _, err := c.st.Del(ctx, keys...); err != nil {
		logx.WithContext(ctx).Errorf("cachex: del %v: %v", keys, err)
	}
}

func (c *Cache) Version(ctx context.Context, module string) int64 {
	if !c.enabled {
		return 0
	}

	val, err := c.st.Get(ctx, c.versionKey(module))
	if err != nil || val == "" {
		if err != nil {
			logx.WithContext(ctx).Errorf("cachex: version %s: %v", module, err)
		}
		return 0
	}

	ver, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		logx.WithContext(ctx).Errorf("cachex: version %s: 非法计数值 %q", module, val)
		return 0
	}
	return ver
}

func (c *Cache) BumpVersion(ctx context.Context, module string) {
	if !c.enabled {
		return
	}
	if _, err := c.st.Incr(ctx, c.versionKey(module)); err != nil {
		logx.WithContext(ctx).Errorf("cachex: bump %s: %v", module, err)
	}
}

func (c *Cache) VerKey(ver int64, module, rest string) string {
	return c.prefix + ":" + module + ":v" + strconv.FormatInt(ver, 10) + ":" + rest
}

func (c *Cache) Key(rest string) string {
	return c.prefix + ":" + rest
}

func (c *Cache) versionKey(module string) string {
	return c.prefix + ":ver:" + module
}
