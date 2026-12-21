package cache

import (
	"context"
	"testing"
	"time"
)

func TestViewIntegrationRedis(t *testing.T) {
	c, _, cleanup := newTestCache(t, true)
	defer cleanup(t)
	ctx := context.Background()

	view := NewView(c, "mod", 2*time.Minute)

	calls := 0
	fn := func(context.Context) (string, error) {
		calls++
		return "v1", nil
	}
	if _, err := Cached(ctx, view, "resolve:x", fn); err != nil {
		t.Fatalf("首次读取失败: %v", err)
	}
	if _, err := Cached(ctx, view, "resolve:x", fn); err != nil {
		t.Fatalf("第二次读取失败: %v", err)
	}
	if calls != 1 {
		t.Fatalf("回源次数 = %d, 期望 1（第二次应命中）", calls)
	}

	key := c.VerKey(c.Version(ctx, "mod"), "mod", "resolve:x")
	var got string
	if !c.GetJSON(ctx, key, &got) {
		t.Fatalf("键 %s 应可读（与 VerKey 形态一致）", key)
	}
	if got != "v1" {
		t.Fatalf("缓存值 = %q, 期望 v1", got)
	}

	ttl, err := c.st.(redisStore).rds.Ttl(key)
	if err != nil {
		t.Fatalf("读取 TTL 失败: %v", err)
	}
	if ttl <= 0 {
		t.Fatalf("TTL = %v, 期望 > 0", ttl)
	}

	if _, err := Update(ctx, view, func(context.Context) (string, error) {
		return "written", nil
	}); err != nil {
		t.Fatalf("Update 失败: %v", err)
	}
	if ver := c.Version(ctx, "mod"); ver != 1 {
		t.Fatalf("Update 后版本号 = %d, 期望 1", ver)
	}

	newKey := c.VerKey(c.Version(ctx, "mod"), "mod", "resolve:x")
	if newKey == key {
		t.Fatal("失效后键应变化")
	}
	if c.GetJSON(ctx, newKey, &got) {
		t.Fatal("失效后新键应未命中")
	}
}

func TestViewIntegrationIncrAtomicity(t *testing.T) {
	c, _, cleanup := newTestCache(t, true)
	defer cleanup(t)
	ctx := context.Background()

	view := NewView(c, "mod", time.Minute)
	for want := int64(1); want <= 3; want++ {
		if _, err := Update(ctx, view, func(context.Context) (string, error) {
			return "w", nil
		}); err != nil {
			t.Fatalf("Update 失败: %v", err)
		}
		if got := c.Version(ctx, "mod"); got != want {
			t.Fatalf("第 %d 次 bump 后版本号 = %d, 期望 %d", want, got, want)
		}
	}
}
