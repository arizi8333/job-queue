package job

import (
	"fmt"
	"job-queue/internal/logger"
	"math"
	"time"

	"go.uber.org/zap"
)

type Processor struct {
	Handlers map[string]func(payload string) error
}

func NewProcessor() *Processor {
	return &Processor{
		Handlers: make(map[string]func(payload string) error),
	}
}

func (p *Processor) Register(jobType string, handler func(payload string) error) {
	p.Handlers[jobType] = handler
}

func (p *Processor) Process(j Job) error {
	handler, ok := p.Handlers[j.Type]
	if !ok {
		return fmt.Errorf("no handler found for job type: %s", j.Type)
	}

	logger.Info("Processing job", zap.String("job_id", j.ID), zap.String("type", j.Type))
	return handler(j.Payload)
}

// CalculateBackoff calculates the duration for the next retry based on retry count
func CalculateBackoff(retries int) time.Duration {
	// 2^(retries-1) * 5 seconds
	return time.Duration(math.Pow(2, float64(retries-1))) * 5 * time.Second
}

// Example Handlers
func SendEmailHandler(payload string) error {
	logger.Info("Sending email", zap.String("payload", payload))
	return nil
}

func ProcessImageHandler(payload string) error {
	logger.Info("Processing image", zap.String("payload", payload))
	return nil
}
