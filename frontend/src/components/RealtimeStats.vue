<template>
  <div class="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
    <div class="flex items-center justify-between mb-4">
      <h3 class="text-lg font-semibold text-gray-900">Real-time Activity</h3>
      <div class="flex items-center space-x-2">
        <!-- Connection Status -->
        <div class="flex items-center">
          <div 
            class="w-2 h-2 rounded-full mr-2"
            :class="{
              'bg-green-500 animate-pulse': isConnected,
              'bg-yellow-500': isConnecting,
              'bg-red-500': connectionError
            }"
          ></div>
          <span class="text-sm text-gray-500">
            {{ connectionStatus }}
          </span>
        </div>
        
        <!-- Last Updated -->
        <span v-if="stats?.last_updated" class="text-xs text-gray-400">
          Updated {{ formatTime(stats.last_updated) }}
        </span>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="!stats && isConnected" class="flex items-center justify-center py-8">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-500"></div>
      <span class="ml-3 text-gray-600">Loading real-time data...</span>
    </div>

    <!-- Connection Error -->
    <div v-else-if="connectionError" class="text-center py-8">
      <div class="text-red-500 mb-2">
        <svg class="h-12 w-12 mx-auto" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" 
                d="M12 8v4m0 4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
        </svg>
      </div>
      <p class="text-gray-600">{{ connectionError }}</p>
      <button 
        @click="connect" 
        class="mt-3 px-4 py-2 bg-blue-600 text-white rounded-md hover:bg-blue-700 transition-colors"
      >
        Retry Connection
      </button>
    </div>

    <!-- Real-time Stats -->
    <div v-else-if="stats" class="space-y-6">
      <!-- Key Metrics -->
      <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
        <!-- Active Visitors -->
        <div class="bg-gradient-to-r from-green-500 to-green-600 rounded-lg p-4 text-white">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-green-100 text-sm">Active Visitors</p>
              <p class="text-2xl font-bold">{{ formatNumber(stats.active_visitors) }}</p>
            </div>
            <div class="text-green-200">
              <svg class="h-8 w-8" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" 
                      d="M12 4.354a4 4 0 110 5.292M15 21H3v-1a6 6 0 0112 0v1zm0 0h6v-1a6 6 0 00-9-5.197m13.5-9a2.5 2.5 0 11-5 0 2.5 2.5 0 015 0z" />
              </svg>
            </div>
          </div>
        </div>

        <!-- 24h Page Views -->
        <div class="bg-gradient-to-r from-blue-500 to-blue-600 rounded-lg p-4 text-white">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-blue-100 text-sm">24h Page Views</p>
              <p class="text-2xl font-bold">{{ formatNumber(stats.page_views_last_24h) }}</p>
            </div>
            <div class="text-blue-200">
              <svg class="h-8 w-8" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" 
                      d="M9 19v-6a2 2 0 00-2-2H5a2 2 0 00-2 2v6a2 2 0 002 2h2a2 2 0 002-2zm0 0V9a2 2 0 012-2h2a2 2 0 012 2v10m-6 0a2 2 0 002 2h2a2 2 0 002-2m0 0V5a2 2 0 012-2h2a2 2 0 012 2v14a2 2 0 01-2 2h-2a2 2 0 01-2-2z" />
              </svg>
            </div>
          </div>
        </div>
      </div>

      <!-- Top Pages -->
      <div v-if="stats.top_pages?.length" class="bg-gray-50 rounded-lg p-4">
        <h4 class="text-md font-medium text-gray-900 mb-3">Top Pages (Last 30 minutes)</h4>
        <div class="space-y-2">
          <div 
            v-for="page in stats.top_pages.slice(0, 5)" 
            :key="page.url"
            class="flex items-center justify-between py-2"
          >
            <div class="flex-1 min-w-0">
              <p class="text-sm font-medium text-gray-900 truncate">
                {{ formatURL(page.url) }}
              </p>
            </div>
            <div class="ml-4 flex items-center">
              <span class="text-sm text-gray-500">{{ formatNumber(page.page_views) }} views</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Top Countries and Referrers -->
      <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
        <!-- Top Countries -->
        <div v-if="stats.top_countries?.length" class="bg-gray-50 rounded-lg p-4">
          <h4 class="text-md font-medium text-gray-900 mb-3">Top Countries</h4>
          <div class="space-y-2">
            <div 
              v-for="country in stats.top_countries.slice(0, 5)" 
              :key="country.country"
              class="flex items-center justify-between"
            >
              <span class="text-sm text-gray-700">{{ country.country || 'Unknown' }}</span>
              <span class="text-sm text-gray-500">{{ formatNumber(country.visitors) }}</span>
            </div>
          </div>
        </div>

        <!-- Top Referrers -->
        <div v-if="stats.top_referrers?.length" class="bg-gray-50 rounded-lg p-4">
          <h4 class="text-md font-medium text-gray-900 mb-3">Top Referrers</h4>
          <div class="space-y-2">
            <div 
              v-for="referrer in stats.top_referrers.slice(0, 5)" 
              :key="referrer.referrer"
              class="flex items-center justify-between"
            >
              <span class="text-sm text-gray-700 truncate">
                {{ formatReferrer(referrer.referrer) }}
              </span>
              <span class="text-sm text-gray-500">{{ formatNumber(referrer.visitors) }}</span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- No Data State -->
    <div v-else class="text-center py-8">
      <div class="text-gray-400 mb-2">
        <svg class="h-12 w-12 mx-auto" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" 
                d="M9 19v-6a2 2 0 00-2-2H5a2 2 0 00-2 2v6a2 2 0 002 2h2a2 2 0 002-2zm0 0V9a2 2 0 012-2h2a2 2 0 012 2v10m-6 0a2 2 0 002 2h2a2 2 0 002-2m0 0V5a2 2 0 012-2h2a2 2 0 012 2v14a2 2 0 01-2 2h-2a2 2 0 01-2-2z" />
        </svg>
      </div>
      <p class="text-gray-600">No real-time data available</p>
      <p class="text-sm text-gray-500 mt-1">Make sure the tracking script is installed</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRealtimeAnalytics } from '@/composables/useWebSocket'

interface Props {
  websiteId: string
}

const props = defineProps<Props>()

const { stats, isConnected, isConnecting, connectionError, connect } = useRealtimeAnalytics(props.websiteId)

const connectionStatus = computed(() => {
  if (connectionError.value) return 'Disconnected'
  if (isConnecting.value) return 'Connecting...'
  if (isConnected.value) return 'Live'
  return 'Disconnected'
})

// Helper functions
const formatNumber = (num: number): string => {
  if (num >= 1000000) {
    return (num / 1000000).toFixed(1) + 'M'
  }
  if (num >= 1000) {
    return (num / 1000).toFixed(1) + 'K'
  }
  return num.toString()
}

const formatTime = (timestamp: string): string => {
  const now = new Date()
  const time = new Date(timestamp)
  const diff = Math.floor((now.getTime() - time.getTime()) / 1000)
  
  if (diff < 60) return `${diff}s ago`
  if (diff < 3600) return `${Math.floor(diff / 60)}m ago`
  if (diff < 86400) return `${Math.floor(diff / 3600)}h ago`
  return `${Math.floor(diff / 86400)}d ago`
}

const formatURL = (url: string): string => {
  try {
    const urlObj = new URL(url)
    return urlObj.pathname + urlObj.search
  } catch {
    return url
  }
}

const formatReferrer = (referrer: string): string => {
  if (!referrer) return 'Direct'
  
  try {
    const urlObj = new URL(referrer)
    return urlObj.hostname
  } catch {
    return referrer
  }
}
</script>
