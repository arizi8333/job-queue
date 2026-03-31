package main

import (
	"context"
	"job-queue/internal/config"
	"job-queue/internal/job"
	"job-queue/internal/logger"
	"job-queue/internal/queue"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func main() {
	logger.Init()
	defer logger.Sync()

	cfg := config.Load()

	r := gin.Default()
	q := queue.NewQueue(cfg.RedisAddr)
	store := job.NewRedisJobStore(q.Client)

	// Middleware: API Key Auth
	apiKeyAuth := func(c *gin.Context) {
		key := c.GetHeader("X-API-KEY")
		if key != cfg.APIKey {
			logger.Error("Unauthorized access attempt", zap.String("key", key))
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			c.Abort()
			return
		}
		c.Next()
	}

	r.Use(apiKeyAuth)

	// API Routes
	r.POST("/job", func(c *gin.Context) {
		var req struct {
			Type    string `json:"type"`
			Payload string `json:"payload"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		j := job.Job{
			ID:         uuid.NewString(),
			Type:       req.Type,
			Payload:    req.Payload,
			Status:     job.StatusPending,
			Retries:    0,
			MaxRetries: cfg.MaxRetries,
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
		}

		if err := store.Save(c.Request.Context(), j); err != nil {
			logger.Error("Failed to save job status", zap.String("job_id", j.ID), zap.Error(err))
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save job status"})
			return
		}

		if err := q.Enqueue(c.Request.Context(), cfg.QueueName, j); err != nil {
			logger.Error("Failed to enqueue job", zap.String("job_id", j.ID), zap.Error(err))
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to enqueue job"})
			return
		}

		logger.Info("Job enqueued successfully", zap.String("job_id", j.ID), zap.String("type", j.Type))
		c.JSON(http.StatusOK, j)
	})

	r.GET("/job/:id", func(c *gin.Context) {
		id := c.Param("id")
		j, err := store.GetByID(c.Request.Context(), id)
		if err != nil {
			logger.Error("Failed to fetch job status", zap.String("job_id", id), zap.Error(err))
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch job status"})
			return
		}
		if j == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Job not found"})
			return
		}
		c.JSON(http.StatusOK, j)
	})

	// Requeue from DLQ
	r.POST("/job/requeue-dlq", func(c *gin.Context) {
		count, err := q.MoveQueue(c.Request.Context(), cfg.DLQName, cfg.QueueName)
		if err != nil {
			logger.Error("Failed to requeue jobs from DLQ", zap.Error(err))
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to requeue jobs"})
			return
		}
		logger.Info("Jobs requeued from DLQ", zap.Int64("count", count))
		c.JSON(http.StatusOK, gin.H{"message": "Jobs requeued successfully", "count": count})
	})

	// Graceful Shutdown Setup
	srv := &http.Server{
		Addr:    ":" + cfg.APIPort,
		Handler: r,
	}

	go func() {
		logger.Info("API Server starting", zap.String("port", cfg.APIPort))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("API Server failed to start", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("Shutting down API server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatal("API Server forced to shutdown", zap.Error(err))
	}

	logger.Info("API Server exited")
}
