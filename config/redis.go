package config

import (
	"context"
	"os"

	"doctor-pdf/backend/logger"
	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

var (
	RedisClient    *redis.Client
	AsynqClient    *asynq.Client
	AsynqInspector *asynq.Inspector
	RedisOpt       asynq.RedisConnOpt
)

func InitRedis() {
	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "localhost:6379"
	}

	RedisClient = redis.NewClient(&redis.Options{
		Addr: redisURL,
	})

	// Check connection
	if err := RedisClient.Ping(context.Background()).Err(); err != nil {
		logger.Log.Warn("Failed to connect to Redis, features like rate-limiting and jobs may fail", zap.Error(err))
	} else {
		logger.Log.Info("Connected to Redis successfully")
	}

	RedisOpt = asynq.RedisClientOpt{Addr: redisURL}
	AsynqClient = asynq.NewClient(RedisOpt)
	AsynqInspector = asynq.NewInspector(RedisOpt)
}
