import { ref, computed, shallowRef } from 'vue'
import { defineStore } from 'pinia'
import axios, { AxiosError } from 'axios'

// Create axios instance with optimization
const apiClient = axios.create({
  timeout: 10000,
  headers: {
    'Accept': 'application/json',
    'Content-Type': 'application/json',
  }
})

export interface OverviewStats {
  total_page_views: number
  unique_visitors: number
  total_sessions: number
  bounce_rate: number
  pages_per_session: number
  average_session_time: number
}

export interface TimeRange {
  start: Date
  end: Date
}

export interface PageStats {
  url: string
  title: string
  page_views: number
  unique_visitors: number
  average_time: number
  bounce_rate: number
  exit_rate: number
}

export interface CountryStats {
  country: string
  country_code: string
  visitors: number
  page_views: number
  sessions: number
  bounce_rate: number
  percentage: number
}

export interface ReferrerStats {
  referrer: string
  domain: string
  visitors: number
  page_views: number
  sessions: number
  percentage: number
}

export interface DeviceStats {
  device_type: string
  visitors: number
  page_views: number
  sessions: number
  bounce_rate: number
  percentage: number
}

export interface BrowserStats {
  browser: string
  version: string
  visitors: number
  page_views: number
  sessions: number
  percentage: number
}

export interface HourlyStats {
  hour: string
  page_views: number
  unique_visitors: number
  sessions: number
}

export interface DailyStats {
  date: string
  page_views: number
  unique_visitors: number
  sessions: number
  bounce_rate: number
}

export interface DashboardData {
  overview: OverviewStats
  time_range: TimeRange
  charts: {
    hourly_data: HourlyStats[]
    daily_data: DailyStats[]
    top_pages: PageStats[]
    top_countries: CountryStats[]
    top_referrers: ReferrerStats[]
    device_breakdown: DeviceStats[]
    browser_breakdown: BrowserStats[]
  }
  last_updated: string
}

export const useAnalyticsStore = defineStore('analytics', () => {
  const dashboardData = shallowRef<DashboardData | null>(null)
  const currentWebsiteId = ref<string>('')
  const selectedPeriod = ref<string>('30d')
  const customDateRange = ref<TimeRange | null>(null)
  const isLoading = ref(false)
  const error = ref<string | null>(null)
  
  // Performance optimization: Track fetch states
  const fetchStates = ref<Record<string, boolean>>({})
  const lastFetchTime = ref<Record<string, number>>({})

  // Computed
  const hasData = computed(() => !!dashboardData.value)
  const overview = computed(() => dashboardData.value?.overview || null)
  const charts = computed(() => dashboardData.value?.charts || null)
  
  const timeRangeText = computed(() => {
    if (customDateRange.value) {
      const start = new Date(customDateRange.value.start).toLocaleDateString()
      const end = new Date(customDateRange.value.end).toLocaleDateString()
      return `${start} - ${end}`
    }
    
    switch (selectedPeriod.value) {
      case '1d': return 'Last 24 hours'
      case '7d': return 'Last 7 days'
      case '30d': return 'Last 30 days'
      case '90d': return 'Last 90 days'
      default: return 'Last 30 days'
    }
  })

  // Actions
  const setError = (message: string) => {
    error.value = message
    setTimeout(() => {
      error.value = null
    }, 5000)
  }
  
  // Performance optimization: Debounced error setter
  let errorTimeout: number | null = null
  const setErrorDebounced = (message: string) => {
    if (errorTimeout) {
      clearTimeout(errorTimeout)
    }
    error.value = message
    errorTimeout = setTimeout(() => {
      error.value = null
    }, 5000)
  }
  
  // Cache management
  const shouldRefetch = (cacheKey: string, maxAge: number = 60000): boolean => {
    const lastFetch = lastFetchTime.value[cacheKey]
    if (!lastFetch) return true
    return Date.now() - lastFetch > maxAge
  }
  
  const updateFetchTime = (cacheKey: string) => {
    lastFetchTime.value[cacheKey] = Date.now()
  }

  const setWebsiteId = (websiteId: string) => {
    currentWebsiteId.value = websiteId
  }

  const setPeriod = (period: string) => {
    selectedPeriod.value = period
    customDateRange.value = null
  }

  const setCustomDateRange = (range: TimeRange) => {
    customDateRange.value = range
    selectedPeriod.value = 'custom'
  }

  const fetchDashboardData = async (websiteId?: string, period?: string, force = false): Promise<void> => {
    const targetWebsiteId = websiteId || currentWebsiteId.value
    const targetPeriod = period || selectedPeriod.value
    
    if (!targetWebsiteId) {
      setError('Website ID is required')
      return
    }
    
    const cacheKey = `dashboard_${targetWebsiteId}_${targetPeriod}`
    
    // Check if we should skip fetching based on cache
    if (!force && fetchStates.value[cacheKey] && !shouldRefetch(cacheKey)) {
      return
    }

    // Prevent duplicate requests
    if (fetchStates.value[cacheKey]) {
      return
    }

    try {
      fetchStates.value[cacheKey] = true
      isLoading.value = true
      error.value = null

      let url = `http://localhost:8000/api/v1/analytics/${targetWebsiteId}/dashboard`
      const params = new URLSearchParams()

      if (customDateRange.value) {
        params.append('start', customDateRange.value.start.toISOString().split('T')[0])
        params.append('end', customDateRange.value.end.toISOString().split('T')[0])
      } else {
        params.append('period', targetPeriod)
      }

      if (params.toString()) {
        url += `?${params.toString()}`
      }

      const response = await apiClient.get<DashboardData>(url)
      dashboardData.value = response.data

      // Update store state
      currentWebsiteId.value = targetWebsiteId
      if (period) selectedPeriod.value = period
      
      updateFetchTime(cacheKey)

    } catch (err: unknown) {
      const axiosError = err as AxiosError
      const message = (axiosError.response?.data as any)?.error || 
                     axiosError.message || 
                     'Failed to fetch dashboard data'
      setErrorDebounced(message)
    } finally {
      fetchStates.value[cacheKey] = false
      isLoading.value = false
    }
  }

  const fetchPageAnalytics = async (websiteId?: string): Promise<PageStats[]> => {
    try {
      isLoading.value = true
      error.value = null

      const targetWebsiteId = websiteId || currentWebsiteId.value
      if (!targetWebsiteId) {
        throw new Error('Website ID is required')
      }

      let url = `http://localhost:8000/api/v1/analytics/${targetWebsiteId}/pages`
      const params = new URLSearchParams()

      if (customDateRange.value) {
        params.append('start', customDateRange.value.start.toISOString().split('T')[0])
        params.append('end', customDateRange.value.end.toISOString().split('T')[0])
      } else {
        params.append('period', selectedPeriod.value)
      }

      if (params.toString()) {
        url += `?${params.toString()}`
      }

      const response = await axios.get(url)
      return response.data.top_pages || []

    } catch (err: any) {
      const message = err.response?.data?.error || 'Failed to fetch page analytics'
      setError(message)
      return []
    } finally {
      isLoading.value = false
    }
  }

  const fetchTrafficSources = async (websiteId?: string): Promise<{referrers: ReferrerStats[], countries: CountryStats[]}> => {
    try {
      isLoading.value = true
      error.value = null

      const targetWebsiteId = websiteId || currentWebsiteId.value
      if (!targetWebsiteId) {
        throw new Error('Website ID is required')
      }

      let url = `http://localhost:8000/api/v1/analytics/${targetWebsiteId}/traffic-sources`
      const params = new URLSearchParams()

      if (customDateRange.value) {
        params.append('start', customDateRange.value.start.toISOString().split('T')[0])
        params.append('end', customDateRange.value.end.toISOString().split('T')[0])
      } else {
        params.append('period', selectedPeriod.value)
      }

      if (params.toString()) {
        url += `?${params.toString()}`
      }

      const response = await axios.get(url)
      return {
        referrers: response.data.top_referrers || [],
        countries: response.data.top_countries || []
      }

    } catch (err: any) {
      const message = err.response?.data?.error || 'Failed to fetch traffic sources'
      setError(message)
      return { referrers: [], countries: [] }
    } finally {
      isLoading.value = false
    }
  }

  const fetchDeviceAnalytics = async (websiteId?: string): Promise<{devices: DeviceStats[], browsers: BrowserStats[]}> => {
    try {
      isLoading.value = true
      error.value = null

      const targetWebsiteId = websiteId || currentWebsiteId.value
      if (!targetWebsiteId) {
        throw new Error('Website ID is required')
      }

      let url = `http://localhost:8000/api/v1/analytics/${targetWebsiteId}/devices`
      const params = new URLSearchParams()

      if (customDateRange.value) {
        params.append('start', customDateRange.value.start.toISOString().split('T')[0])
        params.append('end', customDateRange.value.end.toISOString().split('T')[0])
      } else {
        params.append('period', selectedPeriod.value)
      }

      if (params.toString()) {
        url += `?${params.toString()}`
      }

      const response = await axios.get(url)
      return {
        devices: response.data.device_breakdown || [],
        browsers: response.data.browser_breakdown || []
      }

    } catch (err: any) {
      const message = err.response?.data?.error || 'Failed to fetch device analytics'
      setError(message)
      return { devices: [], browsers: [] }
    } finally {
      isLoading.value = false
    }
  }

  const refreshData = async (): Promise<void> => {
    if (currentWebsiteId.value) {
      await fetchDashboardData()
    }
  }

  return {
    // State
    dashboardData,
    currentWebsiteId,
    selectedPeriod,
    customDateRange,
    isLoading,
    error,
    
    // Computed
    hasData,
    overview,
    charts,
    timeRangeText,
    
    // Actions
    setWebsiteId,
    setPeriod,
    setCustomDateRange,
    fetchDashboardData,
    fetchPageAnalytics,
    fetchTrafficSources,
    fetchDeviceAnalytics,
    refreshData,
    setError
  }
})
