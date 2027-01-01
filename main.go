package main

import (
	"chatapp/base/appconfig"
	controller "chatapp/controllers"
	"chatapp/dto/in/opcodes"
	"chatapp/dto/out"
	"chatapp/middlewares"
	"chatapp/objects"
	service "chatapp/services"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/net/websocket"
)

type Server struct {
	messageList []*objects.Message

	mu sync.Mutex

	messageService service.MessageService

	userService service.UserService

	wsService service.WsService

	userController controller.UserController

	messageController controller.MessageController

	denpaController controller.DenpaController

	config *appconfig.Config

	hostname string
}

func NewServer(config *appconfig.Config) *Server {

	usersrv := service.NewUserService(config)
	msgsrv := service.NewMessageService(config)

	s := &Server{
		config:         config,
		messageService: msgsrv,
		userService:    usersrv,
		wsService : service.NewWsService(&usersrv, &msgsrv),
	}

	if config.Server.TLS {
		s.hostname = "https://" + config.Server.Host + ":"
	} else {
		s.hostname = "http://" + config.Server.Host + ":"
	}

	s.hostname += strconv.Itoa(s.config.Server.Port)
	println(s.hostname)

	return s
}

func splitLines(s string) []string {
	var lines []string
	for _, line := range strings.Split(s, "\n") {
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

func (s *Server) handleUpload(ctx *gin.Context) {
	handler, err := ctx.FormFile("file")
	os.ReadDir("uploads/")
	token := ctx.PostForm("token")

	user := s.userService.Validate(token)

	if err != nil {
		fmt.Println("formfile error: ", err)
		ctx.Status(400)
		return
	}

	if user == nil {
		fmt.Println("invalid token")
		ctx.Status(400)
		return
	}

	content, err := handler.Open()
	if err != nil {
		fmt.Println("open error: ", err)
		ctx.Status(400)
		return
	}
	defer content.Close()
	fileBytes, err := io.ReadAll(content)
	filenameSplit := strings.Split(handler.Filename, ".")
	filename := strings.Join(filenameSplit[0:len(filenameSplit)-1], "") + time.Now().Format("15_04_05.") + filenameSplit[len(filenameSplit)-1]
	err = os.WriteFile("uploads/"+filename, fileBytes, 0644)
	if err != nil {
		fmt.Println("write error: ", err)
	}

	msg := objects.Message{
		Id:      0,
		Sender:  user,
		Content: s.hostname + "/files/" + filename,
		Time:    time.Now().Local(),
	}

	s.mu.Lock()
	savedmsg := s.messageService.Save(msg)
	s.mu.Unlock()
	resMsg := dto_out.SendMessage{
		Action:   opcodes.SendMessage,
		Id:       savedmsg.Id,
		Sender:   savedmsg.Sender.Username,
		SenderId: savedmsg.Sender.Id,
		Content:  savedmsg.Content,
		Time:     savedmsg.Time.Format("15:04:05"),
		Avatar:   savedmsg.Sender.Avatar,
	}
	fmt.Println("uplaoded file: ", filename)

	s.wsService.Broadcast(&resMsg)
	ctx.Status(http.StatusOK)
}

func (s *Server) setupRoutes(router *gin.Engine, config *appconfig.Config) {
	group := router.Group("/", middlewares.CorsMiddleware(config))
	{
		controller.NewUserController(group, s.config, &s.userService, &s.messageService, &s.wsService)
		controller.NewMessageController(group, s.config, s.messageService, s.userService, s.wsService.Broadcast)
		controller.NewDenpaController(group, s.config, s.userService)
	}

	router.GET("/ws", func(ctx *gin.Context) {
		handler := websocket.Handler(s.wsService.HandleWS)
		handler.ServeHTTP(ctx.Writer, ctx.Request)
	})

	router.POST("/upload", middlewares.CorsMiddleware(config), s.handleUpload)
	router.OPTIONS("/upload", middlewares.CorsMiddleware(config))

	router.Static("/files/", "uploads")
}

func main() {
	config, err := appconfig.NewConfig("conf/app_cfg.yml")
	if err != nil {
		fmt.Println("error loading config: ", err)
	}

	server := NewServer(config)

	router := gin.Default()
	server.setupRoutes(router, config)

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", config.Server.Port),
		Handler: router,
	}

	fmt.Println("Listening on port", config.Server.Port)

	if config.Server.TLS {
		err = srv.ListenAndServeTLS("fullchain.pem", "privkey.pem")
	} else {
		err = srv.ListenAndServe()
	}
	if err != nil && err != http.ErrServerClosed {
		fmt.Println("server error: ", err)
	}
}
