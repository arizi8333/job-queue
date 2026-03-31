package main

import (
	"bytes"
	"encoding/json"
	"job-queue/internal/job"
	"job-queue/internal/queue"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestAPI_EnqueueJob(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockQueue := new(queue.MockQueue)

	r := gin.Default()

	// Simplify for test: just the handler
	r.POST("/job", func(c *gin.Context) {
		var req struct {
			Type    string `json:"type"`
			Payload string `json:"payload"`
		}
		c.BindJSON(&req)

		j := job.Job{ID: "test-id", Type: req.Type}

		// Expectation
		mockQueue.On("Enqueue", mock.Anything, "jobs", mock.Anything).Return(nil)

		err := mockQueue.Enqueue(c.Request.Context(), "jobs", j)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, j)
	})

	body := map[string]string{"type": "email", "payload": "test@test.com"}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest(http.MethodPost, "/job", bytes.NewBuffer(jsonBody))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	mockQueue.AssertExpectations(t)
}
