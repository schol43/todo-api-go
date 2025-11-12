package routes

import (
	"todo-api-go/controllers"

	"github.com/gin-gonic/gin"
)

func TodoRoutes(router *gin.Engine) {
	router.POST("/todos", controllers.CreateTodo)
	router.GET("/todos", controllers.GetTodos)
	router.PUT("/todos/:id", controllers.UpdateTodo)
	router.DELETE("/todos/:id", controllers.DeleteTodo)
}
