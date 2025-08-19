package websocket

import (
	"encoding/json"
	"log"
	"sync"
	"time"
)

// OptimizedHub is an improved WebSocket hub with better performance characteristics
type OptimizedHub struct {
	// Registered clients grouped by website ID for efficient targeted broadcasting
	clients map[string]map[*Client]bool

	// Inbound messages from the clients
	broadcast chan OptimizedBroadcastMessage

	// Register requests from the clients
	register chan *Client

	// Unregister requests from clients
	unregister chan *Client

	// Mutex to protect clients map
	mu sync.RWMutex

	// Connection metrics
	totalConnections    int64
	totalDisconnections int64

	// Message queue for handling bursts
	messageQueue chan OptimizedBroadcastMessage
	queueSize    int

	// Rate limiting
	rateLimiter map[string]*OptimizedClientRateLimit
	rateMutex   sync.RWMutex

	// Cleanup ticker
	cleanupTicker *time.Ticker
	stopChan      chan bool
}

type OptimizedBroadcastMessage struct {
	WebsiteID string
	Data      []byte
	Type      OptimizedMessageType
}

type OptimizedMessageType string

const (
	OptimizedMessageTypeRealtimeStats OptimizedMessageType = "realtime_stats"
	OptimizedMessageTypePageView      OptimizedMessageType = "pageview"
	OptimizedMessageTypeEvent         OptimizedMessageType = "event"
	OptimizedMessageTypeAlert         OptimizedMessageType = "alert"
)

type OptimizedClientRateLimit struct {
	requests    int
	resetTime   time.Time
	maxRequests int
}

// Configuration constants for optimization
const (
	OptimizedDefaultQueueSize     = 10000
	OptimizedMaxMessagesPerSecond = 100
	OptimizedCleanupInterval      = 5 * time.Minute
	OptimizedClientTimeout        = 30 * time.Second
	OptimizedWriteBufferSize      = 1024
	OptimizedReadBufferSize       = 1024
	OptimizedMaxMessageSize       = 512 * 1024 // 512KB
	OptimizedHeartbeatInterval    = 30 * time.Second
	OptimizedConnectionLimit      = 10000
)

func NewOptimizedHub() *OptimizedHub {
	h := &OptimizedHub{
		broadcast:     make(chan OptimizedBroadcastMessage, 1000),
		register:      make(chan *Client, 100),
		unregister:    make(chan *Client, 100),
		clients:       make(map[string]map[*Client]bool),
		messageQueue:  make(chan OptimizedBroadcastMessage, OptimizedDefaultQueueSize),
		queueSize:     OptimizedDefaultQueueSize,
		rateLimiter:   make(map[string]*OptimizedClientRateLimit),
		cleanupTicker: time.NewTicker(OptimizedCleanupInterval),
		stopChan:      make(chan bool),
	}

	return h
}

func (h *OptimizedHub) Run() {
	// Start background workers
	go h.processMessageQueue()
	go h.cleanupRoutine()

	for {
		select {
		case client := <-h.register:
			h.registerClient(client)

		case client := <-h.unregister:
			h.unregisterClient(client)

		case message := <-h.broadcast:
			h.handleBroadcast(message)

		case <-h.stopChan:
			log.Println("Optimized WebSocket hub stopping...")
			h.cleanup()
			return
		}
	}
}

// Stop gracefully stops the hub
func (h *OptimizedHub) Stop() {
	h.cleanupTicker.Stop()
	close(h.stopChan)
}

func (h *OptimizedHub) registerClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	// Initialize website client map if it doesn't exist
	if h.clients[client.websiteID] == nil {
		h.clients[client.websiteID] = make(map[*Client]bool)
	}

	// Check connection limit
	totalClients := h.getTotalClients()
	if totalClients >= OptimizedConnectionLimit {
		log.Printf("Connection limit reached (%d), rejecting client", OptimizedConnectionLimit)
		close(client.send)
		return
	}

	h.clients[client.websiteID][client] = true
	h.totalConnections++

	log.Printf("Client connected to website %s. Website clients: %d, Total clients: %d",
		client.websiteID, len(h.clients[client.websiteID]), totalClients+1)

	// Send welcome message
	welcome := map[string]interface{}{
		"type":       "connection_established",
		"website_id": client.websiteID,
		"timestamp":  time.Now().Unix(),
	}

	if data, err := json.Marshal(welcome); err == nil {
		select {
		case client.send <- data:
		default:
			// Channel blocked, client will be removed
		}
	}
}

func (h *OptimizedHub) unregisterClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if websiteClients, exists := h.clients[client.websiteID]; exists {
		if _, clientExists := websiteClients[client]; clientExists {
			delete(websiteClients, client)
			close(client.send)
			h.totalDisconnections++

			// Clean up empty website maps
			if len(websiteClients) == 0 {
				delete(h.clients, client.websiteID)
			}

			log.Printf("Client disconnected from website %s. Website clients: %d, Total clients: %d",
				client.websiteID, len(websiteClients), h.getTotalClients())
		}
	}
}

func (h *OptimizedHub) handleBroadcast(message OptimizedBroadcastMessage) {
	// Add rate limiting check
	if !h.checkRateLimit(message.WebsiteID) {
		log.Printf("Rate limit exceeded for website %s, dropping message", message.WebsiteID)
		return
	}

	// Try to queue message for processing
	select {
	case h.messageQueue <- message:
		// Message queued successfully
	default:
		// Queue is full, log and drop message
		log.Printf("Message queue full, dropping message for website %s", message.WebsiteID)
	}
}

func (h *OptimizedHub) processMessageQueue() {
	for message := range h.messageQueue {
		h.deliverMessage(message)
	}
}

func (h *OptimizedHub) deliverMessage(message OptimizedBroadcastMessage) {
	h.mu.RLock()
	websiteClients, exists := h.clients[message.WebsiteID]
	if !exists || len(websiteClients) == 0 {
		h.mu.RUnlock()
		return
	}

	// Create a copy to avoid holding the lock during delivery
	clientsCopy := make([]*Client, 0, len(websiteClients))
	for client := range websiteClients {
		clientsCopy = append(clientsCopy, client)
	}
	h.mu.RUnlock()

	// Deliver to clients
	var disconnectedClients []*Client

	for _, client := range clientsCopy {
		select {
		case client.send <- message.Data:
			// Message sent successfully
		case <-time.After(100 * time.Millisecond): // Timeout for slow clients
			// Client is slow or disconnected, mark for removal
			disconnectedClients = append(disconnectedClients, client)
		}
	}

	// Remove disconnected clients
	if len(disconnectedClients) > 0 {
		h.mu.Lock()
		if websiteClients, exists := h.clients[message.WebsiteID]; exists {
			for _, client := range disconnectedClients {
				if _, clientExists := websiteClients[client]; clientExists {
					delete(websiteClients, client)
					close(client.send)
					log.Printf("Removed slow/disconnected client from website %s", message.WebsiteID)
				}
			}

			if len(websiteClients) == 0 {
				delete(h.clients, message.WebsiteID)
			}
		}
		h.mu.Unlock()
	}
}

// BroadcastToWebsite sends a message to all clients connected to a specific website
func (h *OptimizedHub) BroadcastToWebsite(websiteID string, messageType OptimizedMessageType, data interface{}) error {
	// Serialize message
	message := map[string]interface{}{
		"type":       messageType,
		"data":       data,
		"timestamp":  time.Now().Unix(),
		"website_id": websiteID,
	}

	jsonData, err := json.Marshal(message)
	if err != nil {
		return err
	}

	// Check message size
	if len(jsonData) > OptimizedMaxMessageSize {
		log.Printf("Message too large (%d bytes), dropping", len(jsonData))
		return nil
	}

	broadcastMsg := OptimizedBroadcastMessage{
		WebsiteID: websiteID,
		Data:      jsonData,
		Type:      messageType,
	}

	select {
	case h.broadcast <- broadcastMsg:
		return nil
	case <-time.After(1 * time.Second):
		log.Printf("Broadcast timeout for website %s", websiteID)
		return nil
	}
}

// BroadcastToAll sends a message to all connected clients
func (h *OptimizedHub) BroadcastToAll(messageType OptimizedMessageType, data interface{}) error {
	h.mu.RLock()
	websiteIDs := make([]string, 0, len(h.clients))
	for websiteID := range h.clients {
		websiteIDs = append(websiteIDs, websiteID)
	}
	h.mu.RUnlock()

	for _, websiteID := range websiteIDs {
		if err := h.BroadcastToWebsite(websiteID, messageType, data); err != nil {
			log.Printf("Error broadcasting to website %s: %v", websiteID, err)
		}
	}

	return nil
}

// Rate limiting functions
func (h *OptimizedHub) checkRateLimit(websiteID string) bool {
	h.rateMutex.Lock()
	defer h.rateMutex.Unlock()

	now := time.Now()
	rateLimiter, exists := h.rateLimiter[websiteID]

	if !exists {
		h.rateLimiter[websiteID] = &OptimizedClientRateLimit{
			requests:    1,
			resetTime:   now.Add(time.Second),
			maxRequests: OptimizedMaxMessagesPerSecond,
		}
		return true
	}

	// Reset counter if time window has passed
	if now.After(rateLimiter.resetTime) {
		rateLimiter.requests = 1
		rateLimiter.resetTime = now.Add(time.Second)
		return true
	}

	// Check if limit exceeded
	if rateLimiter.requests >= rateLimiter.maxRequests {
		return false
	}

	rateLimiter.requests++
	return true
}

// Cleanup and maintenance
func (h *OptimizedHub) cleanupRoutine() {
	for {
		select {
		case <-h.cleanupTicker.C:
			h.performCleanup()
		case <-h.stopChan:
			return
		}
	}
}

func (h *OptimizedHub) performCleanup() {
	// Clean up rate limiters
	h.rateMutex.Lock()
	now := time.Now()
	for websiteID, rateLimiter := range h.rateLimiter {
		if now.After(rateLimiter.resetTime.Add(time.Minute)) {
			delete(h.rateLimiter, websiteID)
		}
	}
	h.rateMutex.Unlock()

	// Log statistics
	totalClients := h.getTotalClients()
	websiteCount := len(h.clients)
	log.Printf("Optimized WebSocket Stats - Total clients: %d, Websites: %d, Total connections: %d, Disconnections: %d",
		totalClients, websiteCount, h.totalConnections, h.totalDisconnections)
}

func (h *OptimizedHub) cleanup() {
	h.mu.Lock()
	defer h.mu.Unlock()

	// Close all client connections
	for websiteID, websiteClients := range h.clients {
		for client := range websiteClients {
			close(client.send)
		}
		log.Printf("Closed %d clients for website %s", len(websiteClients), websiteID)
	}

	// Clear the clients map
	h.clients = make(map[string]map[*Client]bool)
}

// Utility functions
func (h *OptimizedHub) getTotalClients() int {
	total := 0
	for _, websiteClients := range h.clients {
		total += len(websiteClients)
	}
	return total
}

// GetConnectedClients returns the number of connected clients
func (h *OptimizedHub) GetConnectedClients() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.getTotalClients()
}

// GetWebsiteClients returns the number of clients connected to a specific website
func (h *OptimizedHub) GetWebsiteClients(websiteID string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if websiteClients, exists := h.clients[websiteID]; exists {
		return len(websiteClients)
	}
	return 0
}

// GetConnectionStats returns connection statistics
func (h *OptimizedHub) GetConnectionStats() map[string]interface{} {
	h.mu.RLock()
	defer h.mu.RUnlock()

	websiteStats := make(map[string]int)
	for websiteID, websiteClients := range h.clients {
		websiteStats[websiteID] = len(websiteClients)
	}

	return map[string]interface{}{
		"total_clients":        h.getTotalClients(),
		"total_websites":       len(h.clients),
		"total_connections":    h.totalConnections,
		"total_disconnections": h.totalDisconnections,
		"website_stats":        websiteStats,
		"queue_size":           len(h.messageQueue),
		"max_queue_size":       h.queueSize,
	}
}

// HealthCheck performs a health check on the WebSocket hub
func (h *OptimizedHub) HealthCheck() map[string]interface{} {
	h.mu.RLock()
	defer h.mu.RUnlock()

	return map[string]interface{}{
		"status":        "healthy",
		"total_clients": h.getTotalClients(),
		"queue_usage":   float64(len(h.messageQueue)) / float64(h.queueSize) * 100,
		"memory_usage":  "unknown",                       // Would need memory profiling
		"uptime":        time.Since(time.Now()).String(), // Placeholder
		"rate_limiters": len(h.rateLimiter),
	}
}
