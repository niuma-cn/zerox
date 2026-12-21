package cache

import (
	"context"
	"errors"
	"strconv"
	"sync"

	"github.com/zeromicro/go-zero/core/stores/redis"
)

var errStoreUnavailable = errors.New("cachex: store unavailable")

type store interface {
	Get(ctx context.Context, key string) (string, error)
	Setex(ctx context.Context, key, value string, seconds int) error
	Del(ctx context.Context, keys ...string) (int, error)
	Incr(ctx context.Context, key string) (int64, error)
}

type redisStore struct {
	rds *redis.Redis
}

func (s redisStore) Get(ctx context.Context, key string) (string, error) {
	return s.rds.GetCtx(ctx, key)
}

func (s redisStore) Setex(ctx context.Context, key, value string, seconds int) error {
	return s.rds.SetexCtx(ctx, key, value, seconds)
}

func (s redisStore) Del(ctx context.Context, keys ...string) (int, error) {
	return s.rds.DelCtx(ctx, keys...)
}

func (s redisStore) Incr(ctx context.Context, key string) (int64, error) {
	return s.rds.IncrCtx(ctx, key)
}

type memoryStore struct {
	mu       sync.Mutex
	data     map[string]string
	expires  map[string]int
	failIncr bool
	failGet  bool
}

func newMemoryStore() *memoryStore {
	return &memoryStore{data: make(map[string]string), expires: make(map[string]int)}
}

func (s *memoryStore) Get(_ context.Context, key string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failGet {
		return "", errStoreUnavailable
	}
	return s.data[key], nil
}

func (s *memoryStore) Setex(_ context.Context, key, value string, seconds int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = value
	s.expires[key] = seconds
	return nil
}

func (s *memoryStore) Del(_ context.Context, keys ...string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, k := range keys {
		if _, ok := s.data[k]; ok {
			delete(s.data, k)
			delete(s.expires, k)
			n++
		}
	}
	return n, nil
}

func (s *memoryStore) Incr(_ context.Context, key string) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failIncr {
		return 0, errStoreUnavailable
	}
	cur := int64(0)
	if v, ok := s.data[key]; ok && v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			cur = n
		}
	}
	cur++
	s.data[key] = strconv.FormatInt(cur, 10)
	return cur, nil
}

func (s *memoryStore) TTL(key string) (int, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.expires[key]
	return v, ok
}
