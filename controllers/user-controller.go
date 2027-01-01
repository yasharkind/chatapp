package controller

import (
	"chatapp/base/appconfig"
	dto_in "chatapp/dto/in"
	dto_out "chatapp/dto/out"
	"chatapp/middlewares"
	"chatapp/objects"
	service "chatapp/services"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type UserController struct {
	userService *service.UserService
	ws *service.WsService
	messageService *service.MessageService
	config      *appconfig.Config
}

func (c *UserController) HandleLogin(ctx *gin.Context) {
	var user_dto dto_in.User
	if err := ctx.ShouldBindJSON(&user_dto); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		fmt.Println("decode error: ", err)
		return
	}
	token, err := (*c.userService).JWTByUsernameAndPassword(user_dto.Username, user_dto.Password)
	if err != nil {
		fmt.Println("jwt error: ", err)
		ctx.Status(http.StatusForbidden)
		return
	}
	ctx.String(http.StatusOK, token)
}

func (c *UserController) HandleUser(ctx *gin.Context) {
	token := ctx.GetHeader("Authorization")
	user := (*c.userService).Validate(token)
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

func (c *UserController) HandleUserById(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.Status(http.StatusBadRequest)
		return
	}

	if id == -1 {
		c.HandleUser(ctx)
		return
	}


	user, err := (*c.userService).FindById(id)
	if err != nil {
		ctx.Status(404)
		return
	}
	dto := struct {
		Username          string `json:"username"`
		Avatar            string `json:"avatar"`
		FavoriteCharacter string `json:"favorite_character"`
		Bio               string `json:"bio"`
	}{Username: user.Username, Avatar: user.Avatar, FavoriteCharacter: user.FavoriteCharacter, Bio: user.Bio}
	ctx.JSON(200, dto)
}

func (c *UserController) HandleSignup(ctx *gin.Context) {
	var dto struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := ctx.ShouldBindJSON(&dto); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		log.Println(err)
		return
	}

	var user = objects.User{
		Username:   dto.Username,
		Password:   dto.Password,
		Avatar:     "https://touhou.ir/icon.png",
		Permission: objects.Unverified,
		Bio:        "",
	}

	new_user, err := (*c.userService).Save(user)

	if err != nil {
		ctx.JSON(400, gin.H{"error": "this username already exists"})
		return
	}

	

	ctx.JSON(200, gin.H{"success": "you may now login with your account"})
	msg := (*c.messageService).Save(objects.Message{Id: 0, Sender: new_user, Time: time.Now().Local(), Content: "!!A new user has joined touhou.ir and is awaiting approval"})
	
	(*c.ws).Broadcast(&dto_out.SendMessage{Id: msg.Id, Sender: new_user.Username, SenderId: new_user.Id, Time: time.Now().Format("15:04:05"), Avatar: user.Avatar})
}

func NewUserController(router *gin.RouterGroup, config *appconfig.Config, userService *service.UserService, messageService *service.MessageService, ws *service.WsService) *UserController {
	c := UserController{
		config:      config,
		userService: userService,
		messageService: messageService,
		ws: ws,
	}

	router.Static("/avatar/", "avatars")

	router.POST("/login", c.HandleLogin)

	router.GET("/user/:id", middlewares.CorsMiddleware(config), c.HandleUserById)
	router.OPTIONS("/user/:id", middlewares.CorsMiddleware(config))
	// router.GET("/user/:id", middlewares.CorsMiddleware(), func(ctx *gin.Context){
		//ctx.Status(200)
	//})

	router.Any("/user", middlewares.CorsMiddleware(config), c.HandleUser)

	router.POST("/signup", middlewares.RateLimiter(2), c.HandleSignup)

	return &c
}
