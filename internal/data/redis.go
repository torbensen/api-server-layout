package data

import (
	"context"
	"time"

	"api-server-layout/internal/conf"

	"github.com/go-redis/redis/v8"
	"github.com/go-kratos/kratos/v2/log"
)

// NewRedisClient creates a new Redis client
func NewRedisClient(c *conf.Data, logger log.Logger) (*redis.Client, func(), error) {
	helper := log.NewHelper(logger)

	opts := &redis.Options{
		Addr:     c.Redis.Addr,
		Password: c.Redis.Password,
		DB:       int(c.Redis.Db),
	}

	if c.Redis.ReadTimeout != nil {
		opts.ReadTimeout = c.Redis.ReadTimeout.AsDuration()
	}
	if c.Redis.WriteTimeout != nil {
		opts.WriteTimeout = c.Redis.WriteTimeout.AsDuration()
	}
	if c.Redis.DialTimeout != nil {
		opts.DialTimeout = c.Redis.DialTimeout.AsDuration()
	}

	client := redis.NewClient(opts)

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		helper.Errorf("failed connecting to redis: %v", err)
		return nil, nil, err
	}

	cleanup := func() {
		helper.Info("closing redis connection")
		if err := client.Close(); err != nil {
			helper.Errorf("failed closing redis connection: %v", err)
		}
	}

	helper.Info("redis connection established")
	return client, cleanup, nil
}

