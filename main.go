package main

import (
	"ditiketin-be/config"
	"ditiketin-be/config/database"
	"ditiketin-be/config/redis"
	"ditiketin-be/entity"
	"ditiketin-be/routes"
	"fmt"
	"os"

	"github.com/gin-gonic/gin"
)

func InitializeApp() *gin.Engine {
	config.InitConfig()

	r := gin.Default()

	redis.ConnectRedis()
	db := database.ConnectDatabase()

	db.AutoMigrate(&entity.User{}, &entity.Ticket{}, &entity.Event{}, &entity.UserLog{})

	routes.SetupRoutes(r, db)

	return r
}

func main() {
	app := InitializeApp()

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "3000" // Default port
	}
	fmt.Println("Server is running on port " + port)
	app.Run(":" + port)
}
