// API Configuration
export const apiConfig = {
  // Get API base URL from environment or fallback to localhost
  baseURL: import.meta.env.VITE_API_URL || 'http://localhost:8000',
  
  // WebSocket URL (fallback to HTTP->WS conversion if not specified)
  wsURL: import.meta.env.VITE_WS_URL || 
         (import.meta.env.VITE_API_URL || 'http://localhost:8000').replace(/^http/, 'ws'),
  
  // API version
  version: '/api/v1',
  
  // Request timeout
  timeout: 10000,
  
  // Default headers
  headers: {
    'Accept': 'application/json',
    'Content-Type': 'application/json',
  }
}

// Helper function to get full API URL
export const getApiUrl = (path: string): string => {
  const cleanPath = path.startsWith('/') ? path : `/${path}`
  return `${apiConfig.baseURL}${apiConfig.version}${cleanPath}`
}

// Helper function to get WebSocket URL
export const getWsUrl = (path: string): string => {
  const cleanPath = path.startsWith('/') ? path : `/${path}`
  return `${apiConfig.wsURL}${cleanPath}`
}

// Environment info
export const isDevelopment = import.meta.env.DEV
export const isProduction = import.meta.env.PROD
export const appTitle = import.meta.env.VITE_APP_TITLE || 'Clickalytic Analytics'
