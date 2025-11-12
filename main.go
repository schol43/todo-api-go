package main

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"os"
	"todo-api-go/config"
	"todo-api-go/middleware"
	"todo-api-go/routes"
)

func main() {
	godotenv.Load()

	r := gin.Default()
	r.Use(cors.Default())
	r.Use(middleware.Logger())
	config.ConnectDB()
	routes.TodoRoutes(r)
	port := os.Getenv("PORT")
	r.Run(":" + port)
}
