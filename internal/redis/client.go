package redisclient

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

func NewFromEnv() (*redis.Client, error) {
	addr := strings.TrimSpace(os.Getenv("REDIS_ADDR"))
	if addr == "" {
		return nil, errors.New("REDIS_ADDR is required")
	}

	username := strings.TrimSpace(os.Getenv("REDIS_USERNAME"))
	password := os.Getenv("REDIS_PASSWORD")
	useTLS := strings.EqualFold(strings.TrimSpace(os.Getenv("REDIS_TLS")), "true")

	opts := &redis.Options{
		Addr:            addr,
		Username:        username,
		Password:        password,
		DialTimeout:     5 * time.Second,
		ReadTimeout:     3 * time.Second,
		WriteTimeout:    3 * time.Second,
		PoolSize:        10,
		MinIdleConns:    2,
		ConnMaxIdleTime: 5 * time.Minute,
	}

	if useTLS {
		host := addr
		if idx := strings.LastIndex(addr, ":"); idx != -1 {
			host = addr[:idx]
		}
		opts.TLSConfig = &tls.Config{
			MinVersion: tls.VersionTLS12,
			ServerName: host,
		}
	}

	client := redis.NewClient(opts)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("failed to ping redis: %w", err)
	}

	return client, nil
}