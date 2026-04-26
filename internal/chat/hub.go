package chat

import (
	"log"
	"sync"
)

type Hub struct {
	rooms      map[string]map[*Client]bool
	broadcast  chan InternMsg
	register   chan *Client
	unregister chan *Client
	mu         sync.RWMutex
}

func CreateHub() *Hub {
	return &Hub{
		rooms:      make(map[string]map[*Client]bool),
		broadcast:  make(chan InternMsg),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			if h.rooms[client.RoomID] == nil {
				h.rooms[client.RoomID] = make(map[*Client]bool)
			}
			h.rooms[client.RoomID][client] = true
			h.mu.Unlock()
		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.rooms[client.RoomID]; ok {
				delete(h.rooms[client.RoomID], client)
				close(client.send)
			}
			h.mu.Unlock()

		case env := <-h.broadcast:
			h.mu.Lock()

			clientsInRoom := h.rooms[env.RoomID]
			for client := range clientsInRoom {
				select {
				case client.send <- env.Message:
				default:
					log.Printf("client full %s", client.ID)
				}
			}
			h.mu.Unlock()
		}
	}
}
