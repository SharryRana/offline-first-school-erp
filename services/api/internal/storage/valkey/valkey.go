package valkey

import (
	"context"
	"strconv"

	"github.com/redis/go-redis/v9"
)

func Connect(ctx context.Context, addr string, password string, dbValue string) (*redis.Client, error) {
	db, err := strconv.Atoi(dbValue)
	if err != nil {
		db = 0
	}

	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, err
	}

	return client, nil
}
