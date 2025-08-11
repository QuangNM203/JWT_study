package routes

import (
	"awesomeProject/controllers"

	"github.com/gin-gonic/gin"
)

func SetupRouter(r *gin.Engine) {

	user := r.Group("/users")
	{
		user.POST("/signup", controllers.Signup)
		user.POST("/login", controllers.Login)
		user.Use(controllers.JWTAuth())
		{
			user.GET("/:userid", controllers.GetUserByID)
		}
	}
}
