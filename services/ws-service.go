package service

import (
	dto_in "chatapp/dto/in"
	"chatapp/dto/in/opcodes"
	dto_out "chatapp/dto/out"
	"chatapp/objects"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/websocket"
)

type WsService interface {
	HandleWS(ws *websocket.Conn)
	ReadLoop(ws *websocket.Conn)
	Broadcast(r dto_out.WebSockRes)
}

type wsService struct {
	userService    *UserService
	messageService *MessageService
	mu             sync.Mutex
	conns          map[*websocket.Conn]string // ws to token

}

func (s *wsService) HandleWS(ws *websocket.Conn) {
	var address = ws.RemoteAddr().String()

	if !(strings.Contains(address, "touhou.ir") || strings.Contains(address, "localhost")) {
		ws.Close()
		return
	}
	fmt.Println("new incoming connection from client: ", ws.RemoteAddr())

	s.ReadLoop(ws)
}

func (s *wsService) ReadLoop(ws *websocket.Conn) {
	decoder := json.NewDecoder(ws)
	for {
		var msg dto_in.Message
		if err := decoder.Decode(&msg); err != nil {
			if err == io.EOF {
				break
			}
			fmt.Println("read error:", err)
			break
		}

		user := (*s.userService).Validate(msg.Token)

		if user == nil || user.Permission < objects.Verified {
			fmt.Println("user not found")
			continue
		}

		switch msg.OpCode {
		case opcodes.Auth:
			s.mu.Lock()
			s.conns[ws] = msg.Token
			s.mu.Unlock()

		case opcodes.SendMessage:
			message := &objects.Message{
				Id:      0,
				Sender:  user,
				Time:    time.Now().Local(),
				Content: msg.Content,
			}

			s.mu.Lock()
			savedmsg := (*s.messageService).Save(*message)
			s.mu.Unlock()
			resMsg := dto_out.SendMessage{
				Action:   msg.OpCode,
				Id:       savedmsg.Id,
				Sender:   savedmsg.Sender.Username,
				SenderId: savedmsg.Sender.Id,
				Content:  savedmsg.Content,
				Time:     savedmsg.Time.Format("15:04:05"),
				Avatar:   savedmsg.Sender.Avatar,
			}

			if strings.HasPrefix(message.Content, ">profile") {
				messageSplit := strings.Split(message.Content, " ")
				if len(messageSplit) == 2 {
					url := messageSplit[1]
					user.Avatar = url

					s.mu.Lock()
					(*s.userService).UpdateById(user.Id, *user)
					s.mu.Unlock()
				}
			}

			jsonMsg := fmt.Sprintf("%s-%s: %s", time.Now().Local(), user.Username, msg.Content)
			fmt.Println(jsonMsg)
			s.Broadcast(&resMsg)

		}
	}
}

func (s *wsService) Broadcast(r dto_out.WebSockRes) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for ws := range s.conns {
		go func(ws *websocket.Conn) {
			if user := (*s.userService).Validate(s.conns[ws]); user == nil {
				fmt.Printf("Unauthorized WS: %s != %s\n", s.conns[ws], s.conns[ws])
				ws.Close()

				s.mu.Lock()
				delete(s.conns, ws)
				s.mu.Unlock()
				return
			}
			switch r.OpCode() {
			case opcodes.SendMessage, opcodes.DeleteMessage, opcodes.EditMessage:
				b, err := json.Marshal(r)
				if err != nil {
					println("Marshal error: ", err)
					return
				}

				if _, err := ws.Write(b); err != nil {
					fmt.Println("write err ", err)
					ws.Close()
					s.mu.Lock()

					delete(s.conns, ws)
					s.mu.Unlock()
				}
			default:
				println("Unknow OP Code ", r.OpCode())
			}

		}(ws)
	}

}

func NewWsService(userService *UserService, messageService *MessageService) WsService {
	return &wsService{
		userService: userService,
		messageService: messageService,
		conns: make(map[*websocket.Conn]string),
	}
}
