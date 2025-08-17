package websocket

import (
	"context"
	"log"
	"net/http"
	"sync"
	"time"

	"ghostscript-analytics/internal/models"
	"ghostscript-analytics/internal/services"

	"github.com/gin-gonic/gin"
)

// Manager manages WebSocket connections and real-time updates
type Manager struct {
	hub             *Hub
	realtimeService *services.RealtimeService

	// Active real-time updaters per website
	activeUpdaters map[string]context.CancelFunc
	updatersMutex  sync.RWMutex
}

// NewManager creates a new WebSocket manager
func NewManager() *Manager {
	hub := NewHub()
	go hub.Run()

	return &Manager{
		hub:             hub,
		realtimeService: services.NewRealtimeService(),
		activeUpdaters:  make(map[string]context.CancelFunc),
	}
}

// HandleWebSocket handles WebSocket connections
func (m *Manager) HandleWebSocket(c *gin.Context) {
	// Extract user ID from context (set by auth middleware)
	userID := ""
	if uid, exists := c.Get("user_id"); exists {
		if userIDStr, ok := uid.(string); ok {
			userID = userIDStr
		}
	}

	// Serve WebSocket connection
	ServeWS(m.hub, c.Writer, c.Request, userID, m)
}

// HandleRealtimeAPI handles HTTP API requests for real-time data
func (m *Manager) HandleRealtimeAPI(c *gin.Context) {
	websiteID := c.Param("websiteId")
	if websiteID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "website_id is required"})
		return
	}

	// Get real-time stats
	ctx := c.Request.Context()
	stats, err := m.realtimeService.GetRealtimeStats(ctx, websiteID)
	if err != nil {
		log.Printf("Error getting real-time stats: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get real-time stats"})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// HandleHourlyStats handles HTTP API requests for hourly statistics
func (m *Manager) HandleHourlyStats(c *gin.Context) {
	websiteID := c.Param("websiteId")
	if websiteID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "website_id is required"})
		return
	}

	// Get hourly stats
	ctx := c.Request.Context()
	stats, err := m.realtimeService.GetHourlyStats(ctx, websiteID)
	if err != nil {
		log.Printf("Error getting hourly stats: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get hourly stats"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"website_id": websiteID,
		"data":       stats,
		"timestamp":  time.Now(),
	})
}

// StartRealtimeUpdates starts real-time updates for a website
func (m *Manager) StartRealtimeUpdates(websiteID string) {
	m.updatersMutex.Lock()
	defer m.updatersMutex.Unlock()

	// Check if updater is already running
	if _, exists := m.activeUpdaters[websiteID]; exists {
		return
	}

	// Create context for this updater
	ctx, cancel := context.WithCancel(context.Background())
	m.activeUpdaters[websiteID] = cancel

	// Start real-time updater
	go func() {
		defer func() {
			m.updatersMutex.Lock()
			delete(m.activeUpdaters, websiteID)
			m.updatersMutex.Unlock()
		}()

		m.realtimeService.StartRealtimeUpdater(ctx, websiteID, 10*time.Second, func(stats *models.RealtimeStats) {
			// Broadcast to WebSocket clients
			m.hub.BroadcastRealtimeStats(websiteID, stats)
		})
	}()

	log.Printf("Started real-time updates for website %s", websiteID)
}

// StopRealtimeUpdates stops real-time updates for a website
func (m *Manager) StopRealtimeUpdates(websiteID string) {
	m.updatersMutex.Lock()
	defer m.updatersMutex.Unlock()

	if cancel, exists := m.activeUpdaters[websiteID]; exists {
		cancel()
		delete(m.activeUpdaters, websiteID)
		log.Printf("Stopped real-time updates for website %s", websiteID)
	}
}

// GetHubStats returns hub statistics
func (m *Manager) GetHubStats() gin.H {
	return gin.H{
		"active_connections": m.hub.GetActiveClients(),
		"active_updaters":    len(m.activeUpdaters),
	}
}

// SubscribeToWebsite subscribes WebSocket clients to a website and starts updates
func (m *Manager) SubscribeToWebsite(websiteID string) {
	// Check if there are any subscribers for this website
	subscribers := m.hub.GetWebsiteSubscribers(websiteID)

	// Start real-time updates if this is the first subscriber
	if subscribers == 0 {
		m.StartRealtimeUpdates(websiteID)
	}
}

// CheckAndStopUpdates checks if there are still subscribers and stops updates if none
func (m *Manager) CheckAndStopUpdates(websiteID string) {
	subscribers := m.hub.GetWebsiteSubscribers(websiteID)

	// Stop real-time updates if no subscribers
	if subscribers == 0 {
		m.StopRealtimeUpdates(websiteID)
	}
}

// Shutdown gracefully shuts down the manager
func (m *Manager) Shutdown() {
	m.updatersMutex.Lock()
	defer m.updatersMutex.Unlock()

	// Stop all active updaters
	for websiteID, cancel := range m.activeUpdaters {
		cancel()
		log.Printf("Stopped real-time updates for website %s during shutdown", websiteID)
	}

	// Clear the map
	m.activeUpdaters = make(map[string]context.CancelFunc)
}
