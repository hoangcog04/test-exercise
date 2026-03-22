package middleware

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"dana_map/pkg/cache"
	"dana_map/pkg/dto"

	"github.com/gin-gonic/gin"
)

const (
	assumedOsrmReqPerMin = 60
	assumedUsers         = 10
	MaxAttemps           = assumedOsrmReqPerMin / assumedUsers
	WindowGap            = 60 * time.Second
	LockoutGap           = 24 * time.Hour
)

func RouteRateLimiter(redisClient cache.Cache, ctx *context.Context) gin.HandlerFunc {
	return func(c *gin.Context) {
		getRouteCountKey := fmt.Sprintf("get:route:%s", "anonymous")
		getRouteLockedKey := fmt.Sprintf("%s:locked", getRouteCountKey)
		_, err := redisClient.Get(*ctx, getRouteLockedKey).Result()
		if err == nil {
			c.JSON(http.StatusTooManyRequests, dto.Response{
				Success: false,
				Message: "Too many requests",
			})
			c.Abort()
			return
		}

		c.Next()

		if c.Writer.Status() != http.StatusOK {
			return
		}

		newCount, err := redisClient.Incr(*ctx, getRouteCountKey).Result()
		if err != nil {
			log.Println("redis incr error:", err)
			return
		}
		if newCount == 1 {
			if err := redisClient.Expire(*ctx, getRouteCountKey, WindowGap).Err(); err != nil {
				log.Println("redis expire error:", err)
			}
		}
		if newCount > MaxAttemps {
			if err := redisClient.Set(*ctx, getRouteLockedKey, true, LockoutGap).Err(); err != nil {
				log.Println("redis set lock error:", err)
			}
		}
	}
}
