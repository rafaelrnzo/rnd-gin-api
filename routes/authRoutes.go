package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/rafaelrnzo/go-api/controllers"
)

func AuthRoutes(r *gin.Engine) {
	auth := r.Group("/auth")
	{
		auth.GET("/users", controllers.GetUsers)
	}
}
