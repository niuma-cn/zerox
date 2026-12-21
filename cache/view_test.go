package cache

import (
	"context"
	"errors"
	"testing"
	"time"
)

func newTestView(t *testing.T, module string, ttl time.Duration, deps ...*View) (*Cache, *View) {
	t.Helper()
	c := newWithStore(newMemoryStore(), "core", true)
	return c, NewView(c, module, ttl, deps...)
}

func TestCachedMissThenHit(t *testing.T) {
	_, view := newTestView(t, "dict", time.Hour)
	ctx := context.Background()

	calls := 0
	fn := func(context.Context) (string, error) {
		calls++
		return "value", nil
	}

	for i := 0; i < 3; i++ {
		got, err := Cached(ctx, view, "resolve:gender", fn)
		if err != nil {
			t.Fatalf("第 %d 次读取失败: %v", i, err)
		}
		if got != "value" {
			t.Fatalf("第 %d 次读取 = %q, 期望 value", i, got)
		}
	}

	if calls != 1 {
		t.Fatalf("回源次数 = %d, 期望 1（后两次应命中缓存）", calls)
	}
}

func TestCachedUsesViewTTL(t *testing.T) {
	c, view := newTestView(t, "dict", 90*time.Minute)
	ctx := context.Background()

	if _, err := Cached(ctx, view, "resolve:x", func(context.Context) (string, error) {
		return "v", nil
	}); err != nil {
		t.Fatalf("读取失败: %v", err)
	}

	ms, ok := c.st.(*memoryStore)
	if !ok {
		t.Fatal("测试应使用 memoryStore")
	}
	key := c.VerKey(0, "dict", "resolve:x")
	ttl, ok := ms.TTL(key)
	if !ok {
		t.Fatalf("未写入缓存键 %s", key)
	}
	if want := int((90 * time.Minute) / time.Second); ttl != want {
		t.Fatalf("TTL = %d 秒, 期望 %d", ttl, want)
	}
}

func TestCachedSourceErrorNotCached(t *testing.T) {
	c, view := newTestView(t, "dict", time.Hour)
	ctx := context.Background()

	wantErr := errors.New("db down")
	_, err := Cached(ctx, view, "resolve:x", func(context.Context) (string, error) {
		return "", wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("err = %v, 期望原样返回 %v", err, wantErr)
	}

	ms := c.st.(*memoryStore)
	if _, ok := ms.TTL(c.VerKey(0, "dict", "resolve:x")); ok {
		t.Fatal("回源失败不应写入缓存")
	}
}

func TestUpdateInvalidates(t *testing.T) {
	c, view := newTestView(t, "dict", time.Hour)
	ctx := context.Background()

	if _, err := Cached(ctx, view, "resolve:x", func(context.Context) (string, error) {
		return "old", nil
	}); err != nil {
		t.Fatalf("预置缓存失败: %v", err)
	}
	if got := c.Version(ctx, "dict"); got != 0 {
		t.Fatalf("初始版本号 = %d, 期望 0", got)
	}

	if _, err := Update(ctx, view, func(context.Context) (string, error) {
		return "written", nil
	}); err != nil {
		t.Fatalf("Update 失败: %v", err)
	}

	if got := c.Version(ctx, "dict"); got != 1 {
		t.Fatalf("Update 后版本号 = %d, 期望 1", got)
	}

	calls := 0
	got, err := Cached(ctx, view, "resolve:x", func(context.Context) (string, error) {
		calls++
		return "new", nil
	})
	if err != nil {
		t.Fatalf("读取失败: %v", err)
	}
	if got != "new" {
		t.Fatalf("Update 后读到 %q, 期望 new（旧值应已失效）", got)
	}
	if calls != 1 {
		t.Fatalf("回源次数 = %d, 期望 1", calls)
	}
}

func TestUpdateInvalidatesOnError(t *testing.T) {
	c, view := newTestView(t, "dict", time.Hour)
	ctx := context.Background()

	wantErr := errors.New("constraint violation")
	_, err := Update(ctx, view, func(context.Context) (string, error) {
		return "", wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("err = %v, 期望原样返回 %v", err, wantErr)
	}

	if got := c.Version(ctx, "dict"); got != 1 {
		t.Fatalf("失败后版本号 = %d, 期望 1（报错也要失效）", got)
	}
}

func TestUpdateInvalidatesOnPanic(t *testing.T) {
	c, view := newTestView(t, "dict", time.Hour)
	ctx := context.Background()

	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("闭包 panic 应向上传播")
			}
		}()
		_, _ = Update(ctx, view, func(context.Context) (string, error) {
			panic("boom")
		})
	}()

	if got := c.Version(ctx, "dict"); got != 1 {
		t.Fatalf("panic 后版本号 = %d, 期望 1", got)
	}
}

func TestUpdateCascadesToDependents(t *testing.T) {
	c := newWithStore(newMemoryStore(), "core", true)
	dictView := NewView(c, "dict", time.Hour)
	detailView := NewView(c, "dict_detail", time.Hour, dictView)

	ctx := context.Background()

	for _, v := range []*View{dictView, detailView} {
		if _, err := Cached(ctx, v, "k", func(context.Context) (string, error) {
			return "v", nil
		}); err != nil {
			t.Fatalf("预置缓存失败: %v", err)
		}
	}

	if _, err := Update(ctx, dictView, func(context.Context) (string, error) {
		return "written", nil
	}); err != nil {
		t.Fatalf("Update 失败: %v", err)
	}

	if got := c.Version(ctx, "dict"); got != 1 {
		t.Fatalf("dict 版本号 = %d, 期望 1", got)
	}
	if got := c.Version(ctx, "dict_detail"); got != 1 {
		t.Fatalf("dict_detail 版本号 = %d, 期望 1（依赖联级应失效）", got)
	}

	before := c.Version(ctx, "dict")
	if _, err := Update(ctx, detailView, func(context.Context) (string, error) {
		return "written", nil
	}); err != nil {
		t.Fatalf("Update 失败: %v", err)
	}
	if got := c.Version(ctx, "dict"); got != before {
		t.Fatalf("写 dict_detail 后 dict 版本号 = %d, 期望保持 %d（单向依赖）", got, before)
	}
}

func TestViewDisabledIsNoOp(t *testing.T) {
	st := newMemoryStore()
	c := newWithStore(st, "core", false)
	view := NewView(c, "dict", time.Hour)
	ctx := context.Background()

	calls := 0
	for i := 0; i < 2; i++ {
		got, err := Cached(ctx, view, "k", func(context.Context) (string, error) {
			calls++
			return "v", nil
		})
		if err != nil {
			t.Fatalf("读取失败: %v", err)
		}
		if got != "v" {
			t.Fatalf("got = %q, 期望 v", got)
		}
	}
	if calls != 2 {
		t.Fatalf("回源次数 = %d, 期望 2（关闭缓存时每次都回源）", calls)
	}
	if len(st.data) != 0 {
		t.Fatalf("关闭缓存时不应写入任何键，实际 %d 个", len(st.data))
	}

	if _, err := Update(ctx, view, func(context.Context) (string, error) {
		return "written", nil
	}); err != nil {
		t.Fatalf("Update 失败: %v", err)
	}
	if got := c.Version(ctx, "dict"); got != 0 {
		t.Fatalf("关闭缓存时版本号 = %d, 期望恒 0", got)
	}
}

func TestViewReadFailureFallsBack(t *testing.T) {
	st := newMemoryStore()
	st.failGet = true
	c := newWithStore(st, "core", true)
	view := NewView(c, "dict", time.Hour)
	ctx := context.Background()

	got, err := Cached(ctx, view, "k", func(context.Context) (string, error) {
		return "from-db", nil
	})
	if err != nil {
		t.Fatalf("读缓存故障不应让请求失败: %v", err)
	}
	if got != "from-db" {
		t.Fatalf("got = %q, 期望 from-db", got)
	}
}

func TestViewBumpFailureIsFailOpen(t *testing.T) {
	st := newMemoryStore()
	st.failIncr = true
	c := newWithStore(st, "core", true)
	view := NewView(c, "dict", time.Hour)
	ctx := context.Background()

	got, err := Update(ctx, view, func(context.Context) (string, error) {
		return "written", nil
	})
	if err != nil {
		t.Fatalf("bump 失败不应影响写路径: %v", err)
	}
	if got != "written" {
		t.Fatalf("got = %q, 期望 written", got)
	}
}
