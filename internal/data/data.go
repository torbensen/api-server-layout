package data

import (
	"api-server-layout/internal/data/ent"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-redis/redis/v8"
	"github.com/google/wire"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(NewData, NewEntClient, NewRedisClient, NewGreeterRepo)

// Data .
type Data struct {
	db    *ent.Client
	redis *redis.Client
}

// NewData .
func NewData(entClient *ent.Client, redisClient *redis.Client, logger log.Logger) (*Data, func(), error) {
	helper := log.NewHelper(logger)

	d := &Data{
		db:    entClient,
		redis: redisClient,
	}

	cleanup := func() {
		helper.Info("closing the data resources")
	}

	return d, cleanup, nil
}
