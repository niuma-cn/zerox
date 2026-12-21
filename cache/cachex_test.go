package cache

import (
	"context"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/zeromicro/go-zero/core/stores/redis"
)

func newTestRedis(t *testing.T) *redis.Redis {
	t.Helper()

	host := os.Getenv("TEST_REDIS_HOST")
	if host == "" {
		host = "127.0.0.1:6379"
	}

	rdb, err := redis.NewRedis(redis.RedisConf{Host: host, Type: redis.NodeType})
	if err != nil {
		t.Skipf("redis(%s) 不可达，跳过集成测试: %v", host, err)
	}
	if !rdb.Ping() {
		t.Skipf("redis(%s) 不可达，跳过集成测试", host)
	}

	return rdb
}

func newTestCache(t *testing.T, enabled bool) (*Cache, *redis.Redis, func(t *testing.T)) {
	t.Helper()

	rdb := newTestRedis(t)
	c := New(rdb, "cachex-test", enabled)

	cleanup := func(t *testing.T) {
		t.Helper()
		for _, pattern := range []string{"cachex-test:data:*", "cachex-test:mod:v*:*", "cachex-test:ver:*"} {
			keys, err := rdb.Keys(pattern)
			if err != nil {
				t.Fatalf("清理键失败: %v", err)
			}
			if len(keys) > 0 {
				if _, err := rdb.Del(keys...); err != nil {
					t.Fatalf("清理键失败: %v", err)
				}
			}
		}
	}
	cleanup(t)
	return c, rdb, cleanup
}

func TestGetSetJSONRoundTrip(t *testing.T) {
	c, _, cleanup := newTestCache(t, true)
	defer cleanup(t)
	ctx := context.Background()

	type payload struct {
		Total int      `json:"total"`
		Names []string `json:"names"`
	}
	want := payload{Total: 2, Names: []string{"未知", "男"}}

	key := c.Key("data:fixed")
	c.SetJSON(ctx, key, want, time.Minute)

	var got payload
	if !c.GetJSON(ctx, key, &got) {
		t.Fatal("写入后应命中缓存")
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("GetJSON = %+v, 期望 %+v", got, want)
	}

	c.Del(ctx, key)
	if c.GetJSON(ctx, key, &got) {
		t.Fatal("删除后不应命中")
	}
}

func TestVersionedKeyInvalidation(t *testing.T) {
	c, rdb, cleanup := newTestCache(t, true)
	defer cleanup(t)
	ctx := context.Background()

	var v0 []string
	key := c.VerKey(c.Version(ctx, "mod"), "mod", "resolve:gender")
	c.SetJSON(ctx, key, []string{"v0 数据"}, time.Minute)
	if !c.GetJSON(ctx, key, &v0) {
		t.Fatal("首次写入应命中")
	}

	c.BumpVersion(ctx, "mod")
	ver := c.Version(ctx, "mod")
	if ver != 1 {
		t.Fatalf("Bump 后版本号 = %d, 期望 1", ver)
	}

	if exists, _ := rdb.Exists(key); exists {
		t.Log("旧键物理存在属预期，等待 TTL 淘汰")
	}
	newKey := c.VerKey(ver, "mod", "resolve:gender")
	c.SetJSON(ctx, newKey, []string{"v1 数据"}, time.Minute)
	var got []string
	if !c.GetJSON(ctx, newKey, &got) || len(got) != 1 || got[0] != "v1 数据" {
		t.Fatalf("新版本键应命中, got=%v", got)
	}
}

func TestDisabledCacheIsNoOp(t *testing.T) {
	c, rdb, cleanup := newTestCache(t, false)
	defer cleanup(t)
	ctx := context.Background()

	key := c.Key("data:disabled")
	c.SetJSON(ctx, key, "x", time.Minute)

	var got string
	if c.GetJSON(ctx, key, &got) {
		t.Fatal("关闭开关时不应命中")
	}
	if c.Version(ctx, "mod") != 0 {
		t.Fatal("关闭开关时版本号应恒为 0")
	}
	if exists, _ := rdb.Exists(key); exists {
		t.Fatal("关闭开关时不应写入任何键")
	}
}

func TestCorruptedValueFallsBack(t *testing.T) {
	c, rdb, cleanup := newTestCache(t, true)
	defer cleanup(t)
	ctx := context.Background()

	key := c.Key("data:corrupted")
	if err := rdb.SetexCtx(ctx, key, "{not-json", int(time.Minute/time.Second)); err != nil {
		t.Fatalf("预置坏数据失败: %v", err)
	}

	var got string
	if c.GetJSON(ctx, key, &got) {
		t.Fatal("损坏内容应按未命中处理")
	}
	if exists, _ := rdb.Exists(key); exists {
		t.Fatal("损坏键应被删除以便回源后重写")
	}
}
