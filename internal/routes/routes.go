package routes

import (
	"github.com/gin-gonic/gin"
	"GOLANG_SERVICE/internal/handler"
)

func SetupRoutes(r *gin.Engine) {
	api := r.Group("/api")

	api.POST("/users", handler.CreateUser)
	api.GET("/users", handler.GetUsers)
	api.GET("/users/:id", handler.GetUser)
	api.PUT("/users/:id", handler.UpdateUser)
	api.DELETE("/users/:id", handler.DeleteUser)
}