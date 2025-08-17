import { ref, reactive, onMounted, onUnmounted, watch, computed } from 'vue'
import type { Ref } from 'vue'

export interface RealtimeStats {
  website_id: string
  active_visitors: number
  page_views_last_24h: number
  top_pages: Array<{
    url: string
    page_views: number
  }>
  top_countries: Array<{
    country: string
    visitors: number
  }>
  top_referrers: Array<{
    referrer: string
    visitors: number
  }>
  last_updated: string
}

export interface WebSocketMessage {
  type: string
  website_id?: string
  data: any
  timestamp: string
}

export interface WebSocketOptions {
  autoReconnect?: boolean
  reconnectInterval?: number
  maxReconnectAttempts?: number
}

export function useWebSocket(url: string, options: WebSocketOptions = {}) {
  const {
    autoReconnect = true,
    reconnectInterval = 5000,
    maxReconnectAttempts = 10
  } = options

  const socket: Ref<WebSocket | null> = ref(null)
  const isConnected = ref(false)
  const isConnecting = ref(false)
  const connectionError = ref<string | null>(null)
  const reconnectAttempts = ref(0)

  // Real-time data state
  const realtimeStats = reactive<Map<string, RealtimeStats>>(new Map())
  
  // Message handlers
  const messageHandlers = new Map<string, Array<(data: any) => void>>()

  const connect = () => {
    if (socket.value?.readyState === WebSocket.CONNECTING || isConnected.value) {
      return
    }

    isConnecting.value = true
    connectionError.value = null

    try {
      socket.value = new WebSocket(url)

      socket.value.onopen = () => {
        console.log('WebSocket connected')
        isConnected.value = true
        isConnecting.value = false
        reconnectAttempts.value = 0
        connectionError.value = null
      }

      socket.value.onclose = (event) => {
        console.log('WebSocket closed:', event.code, event.reason)
        isConnected.value = false
        isConnecting.value = false
        
        if (autoReconnect && reconnectAttempts.value < maxReconnectAttempts) {
          reconnectAttempts.value++
          console.log(`Attempting to reconnect... (${reconnectAttempts.value}/${maxReconnectAttempts})`)
          setTimeout(connect, reconnectInterval)
        }
      }

      socket.value.onerror = (error) => {
        console.error('WebSocket error:', error)
        connectionError.value = 'Connection error occurred'
        isConnecting.value = false
      }

      socket.value.onmessage = (event) => {
        try {
          const message: WebSocketMessage = JSON.parse(event.data)
          handleMessage(message)
        } catch (error) {
          console.error('Error parsing WebSocket message:', error)
        }
      }
    } catch (error) {
      console.error('Failed to create WebSocket connection:', error)
      connectionError.value = 'Failed to create connection'
      isConnecting.value = false
    }
  }

  const disconnect = () => {
    if (socket.value) {
      socket.value.close(1000, 'Manual disconnect')
      socket.value = null
    }
  }

  const send = (message: any) => {
    if (socket.value?.readyState === WebSocket.OPEN) {
      socket.value.send(JSON.stringify(message))
      return true
    }
    console.warn('WebSocket is not connected')
    return false
  }

  const subscribe = (websiteId: string) => {
    send({
      type: 'subscribe',
      website_id: websiteId
    })
  }

  const ping = () => {
    send({
      type: 'ping'
    })
  }

  const handleMessage = (message: WebSocketMessage) => {
    // Handle built-in message types
    switch (message.type) {
      case 'realtime_data':
        if (message.website_id && message.data) {
          realtimeStats.set(message.website_id, message.data)
        }
        break
      
      case 'subscribed':
        console.log('Successfully subscribed to website:', message.website_id)
        break
      
      case 'pong':
        console.log('Received pong from server')
        break
    }

    // Call registered message handlers
    const handlers = messageHandlers.get(message.type) || []
    handlers.forEach(handler => {
      try {
        handler(message.data)
      } catch (error) {
        console.error('Error in message handler:', error)
      }
    })
  }

  const onMessage = (type: string, handler: (data: any) => void) => {
    if (!messageHandlers.has(type)) {
      messageHandlers.set(type, [])
    }
    messageHandlers.get(type)!.push(handler)
  }

  const offMessage = (type: string, handler: (data: any) => void) => {
    const handlers = messageHandlers.get(type)
    if (handlers) {
      const index = handlers.indexOf(handler)
      if (index > -1) {
        handlers.splice(index, 1)
      }
    }
  }

  // Auto-connect on mount
  onMounted(() => {
    connect()
  })

  // Cleanup on unmount
  onUnmounted(() => {
    disconnect()
  })

  // Heartbeat to keep connection alive
  let heartbeatInterval: number | null = null
  
  watch(isConnected, (connected) => {
    if (connected) {
      heartbeatInterval = window.setInterval(ping, 30000) // Ping every 30 seconds
    } else {
      if (heartbeatInterval) {
        clearInterval(heartbeatInterval)
        heartbeatInterval = null
      }
    }
  })

  return {
    // Connection state
    isConnected,
    isConnecting,
    connectionError,
    reconnectAttempts,
    
    // Real-time data
    realtimeStats,
    
    // Methods
    connect,
    disconnect,
    send,
    subscribe,
    ping,
    onMessage,
    offMessage,
    
    // Helpers
    getRealtimeStats: (websiteId: string) => realtimeStats.get(websiteId)
  }
}

// Composable for real-time analytics specifically
export function useRealtimeAnalytics(websiteId: string) {
  // Connect to the backend server on port 8000, not the Vite dev server
  const wsUrl = `${window.location.protocol === 'https:' ? 'wss:' : 'ws:'}//localhost:8000/ws`
  const ws = useWebSocket(wsUrl)

  // Subscribe to website updates when connected
  watch(ws.isConnected, (connected) => {
    if (connected && websiteId) {
      ws.subscribe(websiteId)
    }
  })

  return {
    ...ws,
    stats: computed(() => ws.getRealtimeStats(websiteId))
  }
}
