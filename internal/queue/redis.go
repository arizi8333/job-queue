package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type QueueInterface interface {
	Enqueue(ctx context.Context, queueName string, job interface{}) error
	Dequeue(ctx context.Context, queueName string, timeout time.Duration) ([]byte, error)
	MarkFailed(ctx context.Context, dlqName string, job interface{}) error
	Schedule(ctx context.Context, zsetName string, job interface{}, runAt time.Time) error
	PollScheduled(ctx context.Context, zsetName string, mainQueueName string) error
	MoveQueue(ctx context.Context, src, dest string) (int64, error)
	CountQueue(ctx context.Context, queueName string) (int64, error)
}

type Queue struct {
	Client *redis.Client
}

func NewQueue(addr string) *Queue {
	rdb := redis.NewClient(&redis.Options{
		Addr: addr,
	})
	return &Queue{Client: rdb}
}

// Enqueue pushes a job to the specified queue
func (q *Queue) Enqueue(ctx context.Context, queueName string, job interface{}) error {
	data, err := json.Marshal(job)
	if err != nil {
		return err
	}
	return q.Client.LPush(ctx, queueName, data).Err()
}

// Dequeue pulls a job from the specified queue (blocking)
func (q *Queue) Dequeue(ctx context.Context, queueName string, timeout time.Duration) ([]byte, error) {
	res, err := q.Client.BRPop(ctx, timeout, queueName).Result()
	if err != nil {
		return nil, err
	}
	// res[0] is the queue name, res[1] is the value
	return []byte(res[1]), nil
}

// MarkFailed adds a job to the Dead Letter Queue
func (q *Queue) MarkFailed(ctx context.Context, dlqName string, job interface{}) error {
	data, err := json.Marshal(job)
	if err != nil {
		return err
	}
	return q.Client.LPush(ctx, dlqName, data).Err()
}

// Schedule adds a job to a sorted set for delayed execution
func (q *Queue) Schedule(ctx context.Context, zsetName string, job interface{}, runAt time.Time) error {
	data, err := json.Marshal(job)
	if err != nil {
		return err
	}
	return q.Client.ZAdd(ctx, zsetName, redis.Z{
		Score:  float64(runAt.Unix()),
		Member: data,
	}).Err()
}

// PollScheduled moves ready jobs from sorted set to the main queue
func (q *Queue) PollScheduled(ctx context.Context, zsetName string, mainQueueName string) error {
	now := time.Now().Unix()

	// Get jobs where score (timestamp) <= now
	jobs, err := q.Client.ZRangeByScore(ctx, zsetName, &redis.ZRangeBy{
		Min: "-inf",
		Max: fmt.Sprintf("%d", now),
	}).Result()

	if err != nil {
		return err
	}

	for _, jobData := range jobs {
		// Move to main queue
		if err := q.Client.LPush(ctx, mainQueueName, jobData).Err(); err != nil {
			return err
		}
		// Remove from scheduled set
		if err := q.Client.ZRem(ctx, zsetName, jobData).Err(); err != nil {
			return err
		}
	}

	return nil
}

// MoveQueue moves all jobs from one queue to another
func (q *Queue) MoveQueue(ctx context.Context, src, dest string) (int64, error) {
	var count int64
	for {
		// RPopLPush moves an item from src to dest atomically
		res, err := q.Client.RPopLPush(ctx, src, dest).Result()
		if err != nil {
			if err == redis.Nil {
				break
			}
			return count, err
		}
		if res != "" {
			count++
		}
	}
	return count, nil
}

// CountQueue returns the number of items in a queue
func (q *Queue) CountQueue(ctx context.Context, queueName string) (int64, error) {
	return q.Client.LLen(ctx, queueName).Result()
}
