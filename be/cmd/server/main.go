package main

import (
	"context"
	"log"

	"dana_map/pkg/adapter"
	"dana_map/pkg/api"
	"dana_map/pkg/cache"
	"dana_map/pkg/database"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found")
	}

	redisClient := cache.NewRedisClient()
	db := database.NewDatabase()
	dbWrapper := &database.GormDatabase{DB: db}
	adapter := adapter.NewRestAdapter("router.project-osrm.org", "")
	ctx := context.Background()

	gin.SetMode(gin.DebugMode)

	r := api.NewRouter(dbWrapper, redisClient, adapter, &ctx)

	if err := r.Run(); err != nil {
		log.Fatal(err)
	}
}
