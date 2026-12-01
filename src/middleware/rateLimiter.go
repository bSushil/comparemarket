package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type RateLimiter struct {
	clients map[string]*clientData
	mu      sync.Mutex
	rate    int
	window  time.Duration
}

type clientData struct {
	count     int
	resetTime time.Time
}

func NewRateLimiter(rate int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		clients: make(map[string]*clientData),
		rate:    rate,
		window:  window,
	}
}

func (rl *RateLimiter) RateLimiterMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		clientIP := c.ClientIP()
		now := time.Now()
		rl.mu.Lock()

		client, exists := rl.clients[clientIP]
		if !exists || now.After(client.resetTime) {
			rl.clients[clientIP] = &clientData{
				count:     1,
				resetTime: now.Add(rl.window),
			}
			rl.mu.Unlock()
			c.Next()
			return
		}

		if client.count >= rl.rate {
			rl.mu.Unlock()
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "Rate limit exceeded. Please try again later",
			})
			return
		}
		client.count++
		rl.mu.Unlock()
		c.Next()
	}
}
