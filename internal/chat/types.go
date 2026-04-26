package chat

import (
	"github.com/gorilla/websocket"
)

type Message struct {
	ID             string `json:"id"`
	Content        string `json:"content" binding:"required"`
	SenderUsername string `json:"sender_username" binding:"required"`
}

type Client struct {
	ID       string
	Hub      *Hub
	conn     *websocket.Conn
	send     chan Message
	Username string
	RoomID   string
}

type InternMsg struct {
	Message Message
	RoomID  string
}
