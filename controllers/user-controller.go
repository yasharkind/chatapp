package controller

import (
	"chatapp/base/appconfig"
	dto_in "chatapp/dto/in"
	dto_out "chatapp/dto/out"
	"chatapp/middlewares"
	"chatapp/objects"
	service "chatapp/services"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserController struct {
	userService service.UserService
	config      *appconfig.Config
}

func (c *UserController) HandleLogin(ctx *gin.Context) {
	var user_dto dto_in.User
	if err := ctx.ShouldBindJSON(&user_dto); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		fmt.Println("decode error: ", err)
		return
	}
	token, err := c.userService.JWTByUsernameAndPassword(user_dto.Username, user_dto.Password)
	if err != nil {
		fmt.Println("jwt error: ", err)
		ctx.Status(http.StatusForbidden)
		return
	}
	ctx.String(http.StatusOK, token)
}

func (c *UserController) HandleUser(ctx *gin.Context) {
	token := ctx.GetHeader("Authorization")
	user := c.userService.Validate(token)
	if user == nil {
		ctx.Status(http.StatusNotFound)
		return
	}
	res := dto_out.User{
		Id:       user.Id,
		Username: user.Username,
		Avatar:   user.Avatar,
	}
	ctx.JSON(http.StatusOK, res)
}

func (c *UserController) HandleSignup(ctx *gin.Context) {
	var dto struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err:=ctx.ShouldBindJSON(dto); err!=nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	var user = objects.User{
		Username:dto.Username,
		Password:dto.Password,
		Avatar: "https://touhou.ir/icon.png",
		Permission:objects.Unverified,
		Bio:"",
	}

	c.userService.Save(user)
}

func NewUserController(router *gin.RouterGroup, config *appconfig.Config, userService service.UserService) *UserController {
	c := UserController{
		config:      config,
		userService: userService,
	}

	router.Static("/avatar/", "avatars")

	router.POST("/login", c.HandleLogin)

	router.Any("/user", c.HandleUser)

	router.POST("/signup", middlewares.RateLimiter(2), c.HandleSignup)

	return &c
}
