package auth

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func newTestStore(t *testing.T) *RedisStore {
	t.Helper()

	rawURL := os.Getenv("REDIS_URL")
	if rawURL == "" {
		t.Skip("REDIS_URL not set; skipping live Redis integration test")
	}

	opt, err := redis.ParseURL(rawURL)
	if err != nil {
		t.Fatalf("parse REDIS_URL: %v", err)
	}
	opt.PoolSize = 5
	opt.MinIdleConns = 1

	rdb := redis.NewClient(opt)
	t.Cleanup(func() {
		_ = rdb.Close()
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		t.Fatalf("redis ping: %v", err)
	}

	return NewRedisStore(rdb)
}

func TestSessionLifecycleAndRateLimit(t *testing.T) {
	store := newTestStore(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	token, err := store.CreateSession(ctx, "user_42", 1*time.Minute)
	if err != nil {
		t.Fatalf("CreateSession error: %v", err)
	}
	t.Cleanup(func() {
		_ = store.DeleteSession(context.Background(), token)
	})

	gotUser, err := store.GetSessionUserID(ctx, token)
	if err != nil {
		t.Fatalf("GetSessionUserID error: %v", err)
	}
	if gotUser != "user_42" {
		t.Fatalf("got user %q, want %q", gotUser, "user_42")
	}

	if err := store.DeleteSession(ctx, token); err != nil {
		t.Fatalf("DeleteSession error: %v", err)
	}

	_, err = store.GetSessionUserID(ctx, token)
	if !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("got err %v, want ErrSessionNotFound", err)
	}

	testID := "test-user@example.com:" + time.Now().Format("150405.000000")
	t.Cleanup(func() {
		_ = store.client.Del(context.Background(), "ratelimit:login:"+testID).Err()
	})

	for i := 1; i <= 3; i++ {
		allowed, err := store.AllowLoginAttempt(ctx, testID, 3, 30*time.Second)
		if err != nil {
			t.Fatalf("attempt %d error: %v", i, err)
		}
		if !allowed {
			t.Fatalf("attempt %d should be allowed", i)
		}
	}

	allowed, err := store.AllowLoginAttempt(ctx, testID, 3, 30*time.Second)
	if err != nil {
		t.Fatalf("4th attempt error: %v", err)
	}
	if allowed {
		t.Fatalf("4th attempt should be blocked")
	}
}