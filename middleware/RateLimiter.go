package middleware

import (
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type clientData struct {
	time []time.Time
}

var (
	requestPerMinute = 5
	client           = make(map[string]*clientData)
	mu               sync.Mutex
)

func CustomRateLimiter() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ip := ctx.ClientIP()
		mu.Lock()
		data, exists := client[ip]
		if !exists {
			data = &clientData{
				time: []time.Time{},
			}
			client[ip] = data
		}
	}
}
