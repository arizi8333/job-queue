package job

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCalculateBackoff(t *testing.T) {
	tests := []struct {
		retries  int
		expected time.Duration
	}{
		{retries: 1, expected: 5 * time.Second},
		{retries: 2, expected: 10 * time.Second},
		{retries: 3, expected: 20 * time.Second},
		{retries: 4, expected: 40 * time.Second},
	}

	for _, tt := range tests {
		t.Run(string(rune(tt.retries)), func(t *testing.T) {
			assert.Equal(t, tt.expected, CalculateBackoff(tt.retries))
		})
	}
}

func TestJobStatus(t *testing.T) {
	j := Job{
		ID:     "test-1",
		Status: StatusPending,
	}

	assert.Equal(t, StatusPending, j.Status)

	j.Status = StatusInProcess
	assert.Equal(t, StatusInProcess, j.Status)
}
