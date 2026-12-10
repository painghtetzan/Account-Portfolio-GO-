package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

var ErrSessionNotFound = errors.New("session not found or expired")

type RedisStore struct {
	client *redis.Client
}

func NewRedisStore(client *redis.Client) *RedisStore {
	return &RedisStore{client: client}
}

func generateToken(numBytes int) (string, error) {
	b := make([]byte, numBytes)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate random token: %w", err)
	}
	return hex.EncodeToString(b), nil
}

// CreateSession stores session:<token> -> <userID> with a TTL.
func (s *RedisStore) CreateSession(ctx context.Context, userID string, ttl time.Duration) (string, error) {
	token, err := generateToken(32)
	if err != nil {
		return "", err
	}

	key := "session:" + token
	if err := s.client.Set(ctx, key, userID, ttl).Err(); err != nil {
		return "", fmt.Errorf("save session in redis: %w", err)
	}

	return token, nil
}

// GetSessionUserID returns the userID for a valid session token.
func (s *RedisStore) GetSessionUserID(ctx context.Context, token string) (string, error) {
	key := "session:" + token
	userID, err := s.client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return "", ErrSessionNotFound
	}
	if err != nil {
		return "", fmt.Errorf("get session from redis: %w", err)
	}

	return userID, nil
}

// DeleteSession removes a session token (for logout or revocation).
func (s *RedisStore) DeleteSession(ctx context.Context, token string) error {
	key := "session:" + token
	if err := s.client.Del(ctx, key).Err(); err != nil {
		return fmt.Errorf("delete session from redis: %w", err)
	}
	return nil
}

// AllowLoginAttempt increments failed login attempts for identifier (e.g. email or IP)
// within window, returning allowed=false once count exceeds maxAttempts.
func (s *RedisStore) AllowLoginAttempt(ctx context.Context, identifier string, maxAttempts int64, window time.Duration) (bool, error) {
	key := "ratelimit:login:" + identifier

	count, err := s.client.Incr(ctx, key).Result()
	if err != nil {
		return false, fmt.Errorf("increment login rate limit: %w", err)
	}

	// Set expiration only on the first increment so the window isn't reset on every hit.
	if count == 1 {
		if err := s.client.Expire(ctx, key, window).Err(); err != nil {
			return false, fmt.Errorf("set rate limit expiration: %w", err)
		}
	}

	return count <= maxAttempts, nil
}