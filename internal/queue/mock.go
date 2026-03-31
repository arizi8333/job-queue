package queue

import (
	"context"
	"time"

	"github.com/stretchr/testify/mock"
)

type MockQueue struct {
	mock.Mock
}

func (m *MockQueue) Enqueue(ctx context.Context, queueName string, job interface{}) error {
	args := m.Called(ctx, queueName, job)
	return args.Error(0)
}

func (m *MockQueue) Dequeue(ctx context.Context, queueName string, timeout time.Duration) ([]byte, error) {
	args := m.Called(ctx, queueName, timeout)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]byte), args.Error(1)
}

func (m *MockQueue) MarkFailed(ctx context.Context, dlqName string, job interface{}) error {
	args := m.Called(ctx, dlqName, job)
	return args.Error(0)
}

func (m *MockQueue) Schedule(ctx context.Context, zsetName string, job interface{}, runAt time.Time) error {
	args := m.Called(ctx, zsetName, job, runAt)
	return args.Error(0)
}

func (m *MockQueue) PollScheduled(ctx context.Context, zsetName string, mainQueueName string) error {
	args := m.Called(ctx, zsetName, mainQueueName)
	return args.Error(0)
}

func (m *MockQueue) MoveQueue(ctx context.Context, src, dest string) (int64, error) {
	args := m.Called(ctx, src, dest)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockQueue) CountQueue(ctx context.Context, queueName string) (int64, error) {
	args := m.Called(ctx, queueName)
	return args.Get(0).(int64), args.Error(1)
}
