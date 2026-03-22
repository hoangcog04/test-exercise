package api

import (
	"context"

	"dana_map/pkg/adapter"
	"dana_map/pkg/cache"
	"dana_map/pkg/database"
	"dana_map/pkg/middleware"

	"github.com/gin-gonic/gin"
)

func NewRouter(db database.Database, redisClient cache.Cache, adapter *adapter.RestAdapter, ctx *context.Context) *gin.Engine {
	routeService := NewRouteService(db, redisClient, adapter, ctx)
	r := gin.Default()
	r.Use(middleware.RequestID())
	r.Use(middleware.Cors())

	v1 := r.Group("/api/v1")
	v1.POST("/routes", middleware.RouteRateLimiter(redisClient, ctx), routeService.FindRoute)
	v1.GET("/routes/history", routeService.ListHistory)

	return r
}
