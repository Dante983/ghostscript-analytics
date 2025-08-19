package websocket

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

const (
	// Time allowed to write a message to the peer
	writeWait = 10 * time.Second

	// Time allowed to read the next pong message from the peer
	pongWait = 60 * time.Second

	// Send pings to peer with this period. Must be less than pongWait
	pingPeriod = (pongWait * 9) / 10

	// Maximum message size allowed from peer
	maxMessageSize = 512
)

var (
	newline = []byte{'\n'}
	space   = []byte{' '}
)

// Client is a middleman between the websocket connection and the hub
type Client struct {
	hub *Hub

	// The websocket connection
	conn *websocket.Conn

	// Buffered channel of outbound messages
	send chan []byte

	// Client ID
	id string

	// User ID (optional, for authenticated clients)
	userID string

	// Current website ID (for optimized hub compatibility)
	websiteID string

	// Subscribed website IDs
	subscribedWebsites []string

	// Connection time
	connectedAt time.Time

	// Reference to manager for triggering real-time updates
	manager *Manager
}

// ClientMessage represents a message received from the client
type ClientMessage struct {
	Type      string                 `json:"type"`
	WebsiteID string                 `json:"website_id,omitempty"`
	Data      map[string]interface{} `json:"data,omitempty"`
}

// NewClient creates a new WebSocket client
func NewClient(hub *Hub, conn *websocket.Conn, userID string, manager *Manager) *Client {
	return &Client{
		hub:         hub,
		conn:        conn,
		send:        make(chan []byte, 256),
		id:          uuid.New().String(),
		userID:      userID,
		connectedAt: time.Now(),
		manager:     manager,
	}
}

// readPump pumps messages from the websocket connection to the hub
func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("error: %v", err)
			}
			break
		}

		message = bytes.TrimSpace(bytes.Replace(message, newline, space, -1))

		// Handle incoming messages
		c.handleMessage(message)
	}
}

// writePump pumps messages from the hub to the websocket connection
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
				// The hub closed the channel
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			// Add queued chat messages to the current websocket message
			n := len(c.send)
			for i := 0; i < n; i++ {
				w.Write(newline)
				w.Write(<-c.send)
			}

			if err := w.Close(); err != nil {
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

// handleMessage processes incoming messages from the client
func (c *Client) handleMessage(message []byte) {
	var clientMsg ClientMessage
	if err := json.Unmarshal(message, &clientMsg); err != nil {
		log.Printf("Error unmarshaling client message: %v", err)
		return
	}

	switch clientMsg.Type {
	case "subscribe":
		if clientMsg.WebsiteID != "" {
			c.hub.SubscribeToWebsite(c, clientMsg.WebsiteID, c.manager)

			// Send acknowledgment
			response := WebSocketMessage{
				Type:      "subscribed",
				WebsiteID: clientMsg.WebsiteID,
				Data:      map[string]string{"status": "subscribed"},
				Timestamp: time.Now(),
			}

			if jsonResponse, err := json.Marshal(response); err == nil {
				select {
				case c.send <- jsonResponse:
				default:
					close(c.send)
				}
			}
		}
	case "ping":
		// Send pong response
		response := WebSocketMessage{
			Type:      "pong",
			Data:      map[string]string{"status": "alive"},
			Timestamp: time.Now(),
		}

		if jsonResponse, err := json.Marshal(response); err == nil {
			select {
			case c.send <- jsonResponse:
			default:
				close(c.send)
			}
		}
	default:
		log.Printf("Unknown message type: %s", clientMsg.Type)
	}
}

// ServeWS handles websocket requests from the peer
func ServeWS(hub *Hub, w http.ResponseWriter, r *http.Request, userID string, manager *Manager) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}

	client := NewClient(hub, conn, userID, manager)
	client.hub.register <- client

	// Allow collection of memory referenced by the caller by doing all work in
	// new goroutines
	go client.writePump()
	go client.readPump()
}
