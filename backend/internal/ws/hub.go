package ws

import (
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

// Hub coordinates WebSocket clients across rooms and conversations.
type Hub struct {
	upgrader websocket.Upgrader

	clientsMu sync.RWMutex
	clients   map[*Client]struct{}

	conversationSubs map[int64]map[*Client]struct{}
	roomSubs         map[string]map[*Client]struct{}

	register   chan *Client
	unregister chan *Client
	broadcast  chan ServerMessage
}

// NewHub constructs a Hub with default upgrader settings.
func NewHub() *Hub {
	return &Hub{
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true }, // TODO: tighten with allowed origins
		},
		clients:          make(map[*Client]struct{}),
		conversationSubs: make(map[int64]map[*Client]struct{}),
		roomSubs:         make(map[string]map[*Client]struct{}),
		register:         make(chan *Client),
		unregister:       make(chan *Client),
		broadcast:        make(chan ServerMessage),
	}
}

// ServeHTTP upgrades the connection and registers the client.
func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("ws upgrade error: %v", err)
		return
	}
	client := NewClient(h, conn)
	h.register <- client
	go client.readPump()
	go client.writePump()
}

// Run pumps register/unregister/broadcast channels.
func (h *Hub) Run() {
	for {
		select {
		case c := <-h.register:
			h.clientsMu.Lock()
			h.clients[c] = struct{}{}
			h.clientsMu.Unlock()
		case c := <-h.unregister:
			h.removeClient(c)
		case msg := <-h.broadcast:
			h.dispatch(msg)
		}
	}
}

func (h *Hub) removeClient(c *Client) {
	h.clientsMu.Lock()
	delete(h.clients, c)
	// TODO: clean up conversationSubs and roomSubs membership
	h.clientsMu.Unlock()
	_ = c.conn.Close()
}

func (h *Hub) dispatch(msg ServerMessage) {
	// TODO: handle conversation_message and room_message broadcasts
}
