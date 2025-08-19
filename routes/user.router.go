package routes

import (
	controller "go-gin-api/modules/user/controllers"
	"go-gin-api/modules/user/repository"

	"github.com/gin-gonic/gin"
)

func UserRouter(rg *gin.RouterGroup) {
	userRepo := repository.NewRepository()
	userController := controller.NewUserController(userRepo)
	users := rg.Group("/user")
	{
		users.POST("/signup", userController.SignUp)
		users.POST("/signin", userController.SignIn)
	}
}
