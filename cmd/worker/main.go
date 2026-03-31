package main

import (
	"context"
	"encoding/json"
	"job-queue/internal/config"
	"job-queue/internal/job"
	"job-queue/internal/logger"
	"job-queue/internal/queue"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"go.uber.org/zap"
)

func main() {
	logger.Init()
	defer logger.Sync()

	cfg := config.Load()
	q := queue.NewQueue(cfg.RedisAddr)
	store := job.NewRedisJobStore(q.Client)
	p := job.NewProcessor()

	// Register Handlers
	p.Register("email", job.SendEmailHandler)
	p.Register("image", job.ProcessImageHandler)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var wg sync.WaitGroup

	logger.Info("Worker starting", zap.String("queue", cfg.QueueName))

	// Background Scheduler
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-ctx.Done():
				return
			default:
				if err := q.PollScheduled(ctx, cfg.ScheduledKey, cfg.QueueName); err != nil {
					logger.Error("Scheduler error", zap.Error(err))
				}
				time.Sleep(1 * time.Second)
			}
		}
	}()

	// Worker Loop
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-ctx.Done():
				return
			default:
				data, err := q.Dequeue(ctx, cfg.QueueName, 5*time.Second)
				if err != nil {
					if err.Error() == "redis: nil" {
						continue
					}
					logger.Error("Worker dequeue error", zap.Error(err))
					time.Sleep(1 * time.Second)
					continue
				}

				var j job.Job
				if err := json.Unmarshal(data, &j); err != nil {
					logger.Error("Worker unmarshal error", zap.Error(err))
					continue
				}

				log := logger.Log.With(zap.String("job_id", j.ID), zap.String("type", j.Type))

				// Update to InProcess
				j.Status = job.StatusInProcess
				j.UpdatedAt = time.Now()
				store.Save(ctx, j)

				// Process
				if err := p.Process(j); err != nil {
					log.Error("Job processing failed", zap.Error(err))

					j.Retries++
					j.ErrorReason = err.Error()
					j.UpdatedAt = time.Now()

					if j.Retries >= j.MaxRetries {
						j.Status = job.StatusFailed
						now := time.Now()
						j.FailedAt = &now
						log.Warn("Job reached max retries, moving to DLQ")
						store.Save(ctx, j)
						q.MarkFailed(ctx, cfg.DLQName, j)
					} else {
						j.Status = job.StatusRetrying
						backoff := job.CalculateBackoff(j.Retries)
						retryAt := time.Now().Add(backoff)
						j.RetryAt = retryAt

						log.Info("Job scheduled for retry", zap.Int("attempt", j.Retries), zap.Duration("backoff", backoff))
						store.Save(ctx, j)
						q.Schedule(ctx, cfg.ScheduledKey, j, retryAt)
					}
					continue
				}

				// Success
				j.Status = job.StatusCompleted
				j.UpdatedAt = time.Now()
				store.Save(ctx, j)
				log.Info("Job completed successfully")
			}
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("Shutting down worker...")
	cancel()
	wg.Wait()
	logger.Info("Worker exited")
}
