package job

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type JobStore interface {
	Save(ctx context.Context, j Job) error
	GetByID(ctx context.Context, id string) (*Job, error)
}

type RedisJobStore struct {
	Client *redis.Client
	Prefix string
}

func NewRedisJobStore(client *redis.Client) *RedisJobStore {
	return &RedisJobStore{
		Client: client,
		Prefix: "job_status:",
	}
}

func (s *RedisJobStore) Save(ctx context.Context, j Job) error {
	data, err := json.Marshal(j)
	if err != nil {
		return err
	}
	key := fmt.Sprintf("%s%s", s.Prefix, j.ID)
	// Set with 7 days expiration for completed/failed jobs
	return s.Client.Set(ctx, key, data, 7*24*time.Hour).Err()
}

func (s *RedisJobStore) GetByID(ctx context.Context, id string) (*Job, error) {
	key := fmt.Sprintf("%s%s", s.Prefix, id)
	data, err := s.Client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, err
	}

	var j Job
	if err := json.Unmarshal(data, &j); err != nil {
		return nil, err
	}
	return &j, nil
}
