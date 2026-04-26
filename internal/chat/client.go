package chat

import (
	"RealtimeChat/pkg/auth"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 1024
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// A modifier pour push en prod !!!!!!!
	CheckOrigin: func(r *http.Request) bool { return true },
}

func (c *Client) readPump() {
	defer func() {
		c.Hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		var raw map[string]any
		if err := c.conn.ReadJSON(&raw); err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("client %s read error %d", c.ID, err)
			}
			break
		}

		content, ok2 := raw["content"].(string)
		if !ok2 || content == "" {
			log.Printf("invalid message for client %s", c.ID)
			continue
		}

		msg := Message{
			ID:             fmt.Sprintf("%s-%d", c.ID, time.Now().UnixNano()),
			SenderUsername: c.Username,
			Content:        content,
		}

		c.Hub.broadcast <- InternMsg{
			Message: msg,
			RoomID:  c.RoomID,
		}
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteJSON(message); err != nil {
				return
			}
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func ServewsMessaging(hub *Hub, c *gin.Context) {
	userID, username, roomID, err := auth.UserDataExtractor(c)
	if err != nil {
		log.Printf("error %s", err)
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("upgrade error %s", err)
		return
	}

	client := &Client{
		ID:       userID,
		Hub:      hub,
		conn:     conn,
		send:     make(chan Message, 256),
		Username: username,
		RoomID:   roomID,
	}
	log.Printf("client connected %s", client.ID)

	hub.register <- client

	go client.writePump()
	go client.readPump()
}
