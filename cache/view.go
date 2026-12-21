package cache

import (
	"context"
	"time"
)

type View struct {
	cache      *Cache
	module     string
	ttl        time.Duration
	dependents []*View
}

func NewView(cache *Cache, module string, ttl time.Duration, deps ...*View) *View {
	v := &View{cache: cache, module: module, ttl: ttl}
	for _, dep := range deps {
		dep.dependents = append(dep.dependents, v)
	}
	return v
}

func Cached[T any](ctx context.Context, v *View, rest string, fn func(ctx context.Context) (T, error)) (T, error) {
	key := v.cache.VerKey(v.cache.Version(ctx, v.module), v.module, rest)

	var cached T
	if v.cache.GetJSON(ctx, key, &cached) {
		return cached, nil
	}

	val, err := fn(ctx)
	if err != nil {
		var zero T
		return zero, err
	}

	v.cache.SetJSON(ctx, key, val, v.ttl)
	return val, nil
}

func Update[T any](ctx context.Context, v *View, fn func(ctx context.Context) (T, error)) (T, error) {
	defer v.invalidate(ctx)
	return fn(ctx)
}

func (v *View) invalidate(ctx context.Context) {
	v.cache.BumpVersion(ctx, v.module)
	for _, dep := range v.dependents {
		dep.invalidate(ctx)
	}
}
