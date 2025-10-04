package websocket

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"clickalytic-analytics/internal/models"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		// In production, you should check the origin
		return true
	},
}

// Hub maintains the set of active clients and broadcasts messages to the clients
type Hub struct {
	// Registered clients
	clients map[*Client]bool

	// Inbound messages from the clients
	broadcast chan []byte

	// Register requests from the clients
	register chan *Client

	// Unregister requests from clients
	unregister chan *Client

	// Website-based subscriptions
	websiteSubscriptions map[string]map[*Client]bool

	// Mutex for thread-safe operations
	mu sync.RWMutex
}

// NewHub creates a new WebSocket hub
func NewHub() *Hub {
	return &Hub{
		broadcast:            make(chan []byte),
		register:             make(chan *Client),
		unregister:           make(chan *Client),
		clients:              make(map[*Client]bool),
		websiteSubscriptions: make(map[string]map[*Client]bool),
	}
}

// Run starts the hub
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()
			log.Printf("Client %s registered", client.id)

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)

				// Remove from website subscriptions
				for websiteID, clients := range h.websiteSubscriptions {
					if _, exists := clients[client]; exists {
						delete(clients, client)
						if len(clients) == 0 {
							delete(h.websiteSubscriptions, websiteID)
						}
					}
				}
				log.Printf("Client %s unregistered", client.id)
			}
			h.mu.Unlock()

		case message := <-h.broadcast:
			h.mu.RLock()
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					close(client.send)
					delete(h.clients, client)
				}
			}
			h.mu.RUnlock()
		}
	}
}

// SubscribeToWebsite subscribes a client to real-time updates for a specific website
func (h *Hub) SubscribeToWebsite(client *Client, websiteID string, manager *Manager) {
	h.mu.Lock()
	defer h.mu.Unlock()

	// Check if this is the first subscriber for this website
	isFirstSubscriber := len(h.websiteSubscriptions[websiteID]) == 0

	if h.websiteSubscriptions[websiteID] == nil {
		h.websiteSubscriptions[websiteID] = make(map[*Client]bool)
	}
	h.websiteSubscriptions[websiteID][client] = true
	client.subscribedWebsites = append(client.subscribedWebsites, websiteID)

	log.Printf("Client %s subscribed to website %s", client.id, websiteID)

	// Start real-time updates if this is the first subscriber
	if isFirstSubscriber && manager != nil {
		manager.StartRealtimeUpdates(websiteID)
		log.Printf("Started real-time updates for website %s (first subscriber)", websiteID)
	}
}

// BroadcastToWebsite sends real-time data to all clients subscribed to a website
func (h *Hub) BroadcastToWebsite(websiteID string, data interface{}) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	clients, exists := h.websiteSubscriptions[websiteID]
	if !exists {
		return
	}

	message := WebSocketMessage{
		Type:      "realtime_data",
		WebsiteID: websiteID,
		Data:      data,
		Timestamp: time.Now(),
	}

	jsonMessage, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marshaling message: %v", err)
		return
	}

	for client := range clients {
		select {
		case client.send <- jsonMessage:
		default:
			close(client.send)
			delete(h.clients, client)
			delete(clients, client)
		}
	}
}

// BroadcastRealtimeStats broadcasts real-time statistics to subscribed clients
func (h *Hub) BroadcastRealtimeStats(websiteID string, stats *models.RealtimeStats) {
	h.BroadcastToWebsite(websiteID, stats)
}

// GetActiveClients returns the number of active clients
func (h *Hub) GetActiveClients() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

// GetWebsiteSubscribers returns the number of clients subscribed to a website
func (h *Hub) GetWebsiteSubscribers(websiteID string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if clients, exists := h.websiteSubscriptions[websiteID]; exists {
		return len(clients)
	}
	return 0
}

// WebSocketMessage represents a message sent through WebSocket
type WebSocketMessage struct {
	Type      string      `json:"type"`
	WebsiteID string      `json:"website_id,omitempty"`
	Data      interface{} `json:"data"`
	Timestamp time.Time   `json:"timestamp"`
}
