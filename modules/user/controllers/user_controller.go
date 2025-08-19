package controller

import (
	"fmt"
	"go-gin-api/modules/user/dto"
	"go-gin-api/modules/user/models"
	"go-gin-api/modules/user/repository"
	"go-gin-api/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserController struct {
	repository *repository.UserRepository
}

func NewUserController(r *repository.UserRepository) *UserController {
	return &UserController{repository: r}
}

// SignUp godoc
// @Summary      User signup
// @Description  Register a new user
// @Tags         User
// @Accept       json
// @Produce      json
// @Param        input  body  dto.CreateUserDto  true  "User signup"
// @Success      201 {object}  any
// @Failure      400  {object} map[string]string
// @Failure      500 {object} map[string]string
// @Router       /api/user/signup [post]
func (c *UserController) SignUp(ctx *gin.Context) {
	var r dto.CreateUserDto
	err := ctx.ShouldBindJSON(&r)
	if err != nil {
		formatted := utils.FormatValidationError(err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": formatted})
		return
	}
	bytes, err := bcrypt.GenerateFromPassword([]byte(r.Password), bcrypt.DefaultCost)

	if err != nil {
		formatted := utils.FormatValidationError(err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": formatted})
		return
	}
	checkUser, err := c.repository.GetByField(&models.UserModel{
		Email:     r.Email,
		DeletedAt: gorm.DeletedAt{},
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err})
		return
	}
	if checkUser != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "User Already Exist"})
		return
	}
	u := models.UserModel{
		Name:     r.Name,
		Email:    r.Email,
		Password: string(bytes),
	}
	if err := c.repository.CreateUser(&u); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusCreated, u)

}

// SignIn godoc
// @Summary  User Signin
// @Description   To make user signin
// @Tags      User
// @Accept   json
// @Produce  json
// @Param    input body dto.SignInDto true "User SignIn"
// @Success  202 {object} any
// @Failure  400 {object} map[string]string
// @Failure  500 {object} map[string]string
// @Router  /api/user/signin [post]
func (c *UserController) SignIn(ctx *gin.Context) {
	var dto dto.SignInDto
	err := ctx.ShouldBindJSON(&dto)
	if err != nil {
		formatted := utils.FormatValidationError(err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": formatted})
		return
	}
	checkUser, err := c.repository.GetByField(&models.UserModel{
		Email:     dto.Email,
		DeletedAt: gorm.DeletedAt{},
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if checkUser == nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}
	err = bcrypt.CompareHashAndPassword([]byte(checkUser.Password), []byte(dto.Password))
	fmt.Println(err)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusAccepted, gin.H{"data": checkUser})

}
