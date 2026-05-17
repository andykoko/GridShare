// Package websocket provides WebSocket hub for GridShare real-time communication.
package websocket

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Hub maintains the set of active WebSocket connections and broadcasts messages.
type Hub struct {
	clients    map[string]*Client
	broadcast  chan *Message
	register   chan *Client
	unregister chan *Client
	logger     *zap.Logger
	mu         sync.RWMutex
}

// NewHub creates a new WebSocket hub.
func NewHub(logger *zap.Logger) *Hub {
	return &Hub{
		clients:    make(map[string]*Client),
		broadcast:  make(chan *Message, 256),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		logger:     logger,
	}
}

// Run starts the hub's main loop.
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client.ID] = client
			h.mu.Unlock()
			h.logger.Info("client registered",
				zap.String("client_id", client.ID),
				zap.String("type", client.Type),
			)

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client.ID]; ok {
				delete(h.clients, client.ID)
				close(client.Send)
			}
			h.mu.Unlock()
			h.logger.Info("client unregistered",
				zap.String("client_id", client.ID),
				zap.String("type", client.Type),
			)

		case message := <-h.broadcast:
			h.mu.RLock()
			// Send to specific client if target is set
			if message.TargetID != "" {
				if client, ok := h.clients[message.TargetID]; ok {
					select {
					case client.Send <- message:
					default:
						close(client.Send)
						delete(h.clients, message.TargetID)
					}
				}
			} else {
				// Broadcast to all clients of the same type
				for _, client := range h.clients {
					if client.Type == message.Type || message.Type == "" {
						select {
						case client.Send <- message:
						default:
							close(client.Send)
							delete(h.clients, client.ID)
						}
					}
				}
			}
			h.mu.RUnlock()
		}
	}
}

// SendToClient sends a message to a specific client.
func (h *Hub) SendToClient(clientID string, msgType string, payload interface{}) {
	h.broadcast <- &Message{
		TargetID: clientID,
		Type:     msgType,
		Payload:  payload,
	}
}

// SendToType sends a message to all clients of a specific type.
func (h *Hub) SendToType(clientType string, msgType string, payload interface{}) {
	h.broadcast <- &Message{
		Type:    clientType,
		Payload: payload,
	}
}

// GetClientCount returns the number of connected clients.
func (h *Hub) GetClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

// HandleWebSocket handles WebSocket connection requests.
func (h *Hub) HandleWebSocket(c *gin.Context, db *gorm.DB, rdb *redis.Client, cfg interface{}) {
	upgrader := websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin: func(r *http.Request) bool {
			origin := r.Header.Get("Origin")
			// Allow localhost origins for development
			allowedOrigins := []string{
				"http://localhost:3000",
				"http://localhost:5173",
				"http://127.0.0.1:3000",
				"http://127.0.0.1:5173",
			}
			for _, o := range allowedOrigins {
				if o == origin {
					return true
				}
			}
			return false
		},
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		h.logger.Error("failed to upgrade websocket", zap.Error(err))
		return
	}

	connType := c.Param("type")
	id := c.Param("id")

	client := &Client{
		ID:   id,
		Type: connType,
		Hub:  h,
		Conn: conn,
		Send: make(chan *Message, 256),
	}

	h.register <- client

	go client.WritePump()
	go client.ReadPump()
}

// Client represents a WebSocket client connection.
type Client struct {
	ID     string
	Type   string
	Hub    *Hub
	Conn   *websocket.Conn
	Send   chan *Message
}

// ReadPump reads messages from the WebSocket connection.
func (c *Client) ReadPump() {
	defer func() {
		c.Hub.unregister <- c
		c.Conn.Close()
	}()

	c.Conn.SetReadLimit(65536)
	c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.Conn.SetPongHandler(func(string) error {
		c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				c.Hub.logger.Error("websocket read error",
					zap.String("client_id", c.ID),
					zap.Error(err),
				)
			}
			break
		}

		// Handle incoming messages
		msg, err := ParseMessage(message)
		if err != nil {
			c.Hub.logger.Error("failed to parse message",
				zap.String("client_id", c.ID),
				zap.Error(err),
			)
			continue
		}

		// Process the message based on type
		switch msg.Type {
		case "heartbeat":
			// Handle heartbeat
			c.Send <- &Message{
				Type:    "heartbeat",
				Payload: map[string]interface{}{"server_time": time.Now()},
			}
		case "log":
			// Forward log to consumers
			c.Hub.SendToClient(msg.TargetID, "log", msg.Payload)
		case "status_update":
			// Forward status update
			c.Hub.SendToClient(msg.TargetID, "status_update", msg.Payload)
		}
	}
}

// WritePump writes messages to the WebSocket connection.
func (c *Client) WritePump() {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.Send:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			data, err := message.ToJSON()
			if err != nil {
				c.Hub.logger.Error("failed to marshal message",
					zap.String("client_id", c.ID),
					zap.Error(err),
				)
				continue
			}

			if err := c.Conn.WriteMessage(websocket.TextMessage, data); err != nil {
				return
			}

		case <-ticker.C:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
