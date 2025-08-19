package api

import (
	"log"
	"net/http"
	"strings"

	"ghostscript-analytics/internal/models"
	"ghostscript-analytics/internal/services"

	"github.com/gin-gonic/gin"
)

// TrackingHandlers contains all tracking-related HTTP handlers
type TrackingHandlers struct {
	trackingService *services.TrackingService
}

// NewTrackingHandlers creates a new instance of tracking handlers
func NewTrackingHandlers() *TrackingHandlers {
	return &TrackingHandlers{
		trackingService: services.NewTrackingService(),
	}
}

// TrackPageView handles page view tracking requests
func (h *TrackingHandlers) TrackPageView(c *gin.Context) {
	var req models.PageViewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.TrackingResponse{
			Success: false,
			Message: "Invalid request data",
		})
		return
	}

	// Check Do Not Track header
	if h.trackingService.IsDoNotTrack(c.GetHeader("DNT")) {
		c.JSON(http.StatusOK, models.TrackingResponse{
			Success: false,
			Message: "Do Not Track enabled",
		})
		return
	}

	// Skip origin validation for development
	origin := c.GetHeader("Origin")
	log.Printf("TrackPageView: Origin=%s, TrackingID=%s", origin, req.TrackingID)
	// Development: Allow all origins
	// if origin != "" && !h.trackingService.ValidateOrigin(req.TrackingID, origin) {
	// 	c.JSON(http.StatusForbidden, models.TrackingResponse{
	// 		Success: false,
	// 		Message: "Origin not allowed",
	// 	})
	// 	return
	// }

	// Get client IP (consider proxy headers)
	clientIP := h.getClientIP(c)

	// Process the page view
	response, err := h.trackingService.ProcessPageView(&req, clientIP)
	if err != nil {
		c.JSON(http.StatusBadRequest, response)
		return
	}

	c.JSON(http.StatusOK, response)
}

// TrackEvent handles custom event tracking requests
func (h *TrackingHandlers) TrackEvent(c *gin.Context) {
	var req models.EventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.TrackingResponse{
			Success: false,
			Message: "Invalid request data",
		})
		return
	}

	// Check Do Not Track header
	if h.trackingService.IsDoNotTrack(c.GetHeader("DNT")) {
		c.JSON(http.StatusOK, models.TrackingResponse{
			Success: false,
			Message: "Do Not Track enabled",
		})
		return
	}

	// Skip origin validation for development
	origin := c.GetHeader("Origin")
	log.Printf("TrackEvent: Origin=%s, TrackingID=%s", origin, req.TrackingID)
	// Development: Allow all origins
	// if origin != "" && !h.trackingService.ValidateOrigin(req.TrackingID, origin) {
	// 	c.JSON(http.StatusForbidden, models.TrackingResponse{
	// 		Success: false,
	// 		Message: "Origin not allowed",
	// 	})
	// 	return
	// }

	// Get client IP
	clientIP := h.getClientIP(c)

	// Process the event
	response, err := h.trackingService.ProcessEvent(&req, clientIP)
	if err != nil {
		c.JSON(http.StatusBadRequest, response)
		return
	}

	c.JSON(http.StatusOK, response)
}

// ServeTrackingScript serves the JavaScript tracking script
func (h *TrackingHandlers) ServeTrackingScript(c *gin.Context) {
	// Set proper headers for JavaScript
	c.Header("Content-Type", "application/javascript; charset=utf-8")
	c.Header("Cache-Control", "public, max-age=3600") // Cache for 1 hour
	c.Header("Access-Control-Allow-Origin", "*")
	c.Header("Access-Control-Allow-Methods", "GET")

	// Get the tracking script content
	script := h.getTrackingScript()
	c.String(http.StatusOK, script)
}

// TrackingPixel serves a 1x1 transparent pixel for basic tracking
func (h *TrackingHandlers) TrackingPixel(c *gin.Context) {
	// Accept multiple possible tracking ID parameter names
	trackingID := c.Query("id")
	if trackingID == "" {
		trackingID = c.Query("t") // Common parameter name for tracking
	}
	if trackingID == "" {
		trackingID = "anonymous" // Default for graceful degradation
	}

	// Create a minimal page view request
	req := models.PageViewRequest{
		TrackingID: trackingID,
		URL:        c.GetHeader("Referer"),
		UserAgent:  c.GetHeader("User-Agent"),
		Timestamp:  0, // Will be set by service
	}

	// Process the page view
	clientIP := h.getClientIP(c)
	_, _ = h.trackingService.ProcessPageView(&req, clientIP)

	// Serve 1x1 transparent pixel
	c.Header("Content-Type", "image/gif")
	c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
	c.Header("Pragma", "no-cache")
	c.Header("Expires", "0")

	// 1x1 transparent GIF
	pixel := []byte{
		0x47, 0x49, 0x46, 0x38, 0x39, 0x61, 0x01, 0x00, 0x01, 0x00, 0x80, 0x00, 0x00,
		0xff, 0xff, 0xff, 0x00, 0x00, 0x00, 0x21, 0xf9, 0x04, 0x01, 0x00, 0x00, 0x00,
		0x00, 0x2c, 0x00, 0x00, 0x00, 0x00, 0x01, 0x00, 0x01, 0x00, 0x00, 0x02, 0x02,
		0x0c, 0x0a, 0x00, 0x3b,
	}

	c.Data(http.StatusOK, "image/gif", pixel)
}

// Helper function to get client IP considering proxy headers
func (h *TrackingHandlers) getClientIP(c *gin.Context) string {
	// Check X-Forwarded-For header
	xForwardedFor := c.GetHeader("X-Forwarded-For")
	if xForwardedFor != "" {
		ips := strings.Split(xForwardedFor, ",")
		if len(ips) > 0 {
			return strings.TrimSpace(ips[0])
		}
	}

	// Check X-Real-IP header
	xRealIP := c.GetHeader("X-Real-IP")
	if xRealIP != "" {
		return xRealIP
	}

	// Fall back to RemoteAddr
	ip := c.ClientIP()

	// Remove port if present
	if colonIndex := strings.LastIndex(ip, ":"); colonIndex != -1 {
		return ip[:colonIndex]
	}

	return ip
}

// getTrackingScript returns the JavaScript tracking script content
func (h *TrackingHandlers) getTrackingScript() string {
	// This will be replaced with the actual tracking script
	return `
(function() {
    'use strict';
    
    // Ghostscript Analytics Tracking Script v1.0.0
    // https://ghostscript-analytics.com
    
    window.gs = window.gs || {};
    
    // Configuration
    var config = {
        endpoint: window.location.protocol + '//' + window.location.hostname + ':8000/api/v1/track',
        trackingId: null,
        sessionId: null,
        visitorId: null,
        doNotTrack: navigator.doNotTrack === '1' || navigator.doNotTrack === 'yes' || navigator.msDoNotTrack === '1',
        debug: false
    };
    
    // Utility functions
    function log() {
        if (config.debug && console && console.log) {
            console.log('[GS Analytics]', arguments);
        }
    }
    
    function generateId() {
        return 'xxxx-xxxx-4xxx-yxxx'.replace(/[xy]/g, function(c) {
            var r = Math.random() * 16 | 0;
            var v = c === 'x' ? r : (r & 0x3 | 0x8);
            return v.toString(16);
        });
    }
    
    function getSessionId() {
        if (!config.sessionId) {
            config.sessionId = 'sess_' + generateId().replace(/-/g, '').substring(0, 16);
        }
        return config.sessionId;
    }
    
    function getVisitorId() {
        if (!config.visitorId) {
            // Try to get from localStorage for persistence
            try {
                var stored = localStorage.getItem('gs_visitor_id');
                if (stored) {
                    config.visitorId = stored;
                } else {
                    config.visitorId = 'vis_' + generateId().replace(/-/g, '').substring(0, 16);
                    localStorage.setItem('gs_visitor_id', config.visitorId);
                }
            } catch (e) {
                config.visitorId = 'vis_' + generateId().replace(/-/g, '').substring(0, 16);
            }
        }
        return config.visitorId;
    }
    
    function getCurrentUrl() {
        return window.location.href;
    }
    
    function getPageTitle() {
        return document.title || '';
    }
    
    function getReferrer() {
        return document.referrer || '';
    }
    
    function getUserAgent() {
        return navigator.userAgent || '';
    }
    
    function getLanguage() {
        return navigator.language || navigator.userLanguage || '';
    }
    
    function getScreenSize() {
        return {
            width: screen.width || 0,
            height: screen.height || 0
        };
    }
    
    function sendRequest(endpoint, data, callback) {
        if (config.doNotTrack) {
            log('Do Not Track is enabled, skipping request');
            return;
        }
        
        try {
            var xhr = new XMLHttpRequest();
            xhr.open('POST', endpoint, true);
            xhr.setRequestHeader('Content-Type', 'application/json');
            
            xhr.onreadystatechange = function() {
                if (xhr.readyState === 4) {
                    if (xhr.status === 200) {
                        try {
                            var response = JSON.parse(xhr.responseText);
                            log('Tracking successful:', response);
                            if (callback) callback(null, response);
                        } catch (e) {
                            log('Error parsing response:', e);
                            if (callback) callback(e);
                        }
                    } else {
                        log('Tracking failed:', xhr.status, xhr.statusText);
                        if (callback) callback(new Error('Request failed'));
                    }
                }
            };
            
            xhr.send(JSON.stringify(data));
        } catch (e) {
            log('Error sending request:', e);
            if (callback) callback(e);
        }
    }
    
    // Main tracking functions
    function trackPageView(customData) {
        if (!config.trackingId) {
            log('No tracking ID configured');
            return;
        }
        
        var screenSize = getScreenSize();
        var data = {
            tracking_id: config.trackingId,
            url: getCurrentUrl(),
            title: getPageTitle(),
            referrer: getReferrer(),
            user_agent: getUserAgent(),
            language: getLanguage(),
            screen_width: screenSize.width,
            screen_height: screenSize.height,
            session_id: getSessionId(),
            visitor_id: getVisitorId(),
            timestamp: Date.now(),
            custom_data: customData || {}
        };
        
        sendRequest(config.endpoint + '/pageview', data, function(err, response) {
            if (!err && response) {
                // Update session/visitor IDs from server response
                if (response.session_id) config.sessionId = response.session_id;
                if (response.visitor_id) config.visitorId = response.visitor_id;
            }
        });
    }
    
    function trackEvent(eventName, eventValue, customData) {
        if (!config.trackingId) {
            log('No tracking ID configured');
            return;
        }
        
        var data = {
            tracking_id: config.trackingId,
            event_name: eventName,
            event_value: eventValue || '',
            url: getCurrentUrl(),
            user_agent: getUserAgent(),
            session_id: getSessionId(),
            visitor_id: getVisitorId(),
            timestamp: Date.now(),
            custom_data: customData || {}
        };
        
        sendRequest(config.endpoint + '/event', data);
    }
    
    // Public API
    window.gs = {
        init: function(trackingId, options) {
            config.trackingId = trackingId;
            if (options) {
                if (options.endpoint) config.endpoint = options.endpoint;
                if (options.debug) config.debug = options.debug;
            }
            log('Initialized with tracking ID:', trackingId);
            
            // Track initial page view
            trackPageView();
        },
        
        track: trackEvent,
        
        pageview: trackPageView,
        
        setEndpoint: function(endpoint) {
            config.endpoint = endpoint;
        },
        
        setDebug: function(debug) {
            config.debug = debug;
        }
    };
    
    log('Ghostscript Analytics loaded');
})();`
}
