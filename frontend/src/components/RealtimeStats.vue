<template>
  <div class="glass dark:glass-dark rounded-2xl shadow-large border border-white/20 dark:border-white/10">
    <div class="px-8 py-6 bg-gradient-to-r from-slate-50/50 to-blue-50/50 dark:from-slate-800/50 dark:to-slate-700/50 border-b border-slate-200/50 dark:border-slate-700/50">
      <div class="flex items-center justify-between">
        <div>
          <h3 class="text-2xl font-bold text-slate-900 dark:text-white mb-2">Real-time Activity</h3>
          <p class="text-slate-600 dark:text-slate-400">Live monitoring of your website traffic</p>
        </div>
        <div class="flex items-center space-x-4">
          <!-- Connection Status -->
          <div class="flex items-center px-4 py-2 bg-white/50 dark:bg-slate-800/50 rounded-xl border border-slate-200/50 dark:border-slate-700/50">
            <div
              class="w-3 h-3 rounded-full mr-3"
              :class="{
                'bg-green-500 animate-pulse': isConnected,
                'bg-yellow-500': isConnecting,
                'bg-red-500': connectionError
              }"
            ></div>
            <span class="text-sm font-medium text-slate-700 dark:text-slate-300">
              {{ connectionStatus }}
            </span>
          </div>

          <!-- Last Updated -->
          <span v-if="stats?.last_updated" class="text-sm text-slate-500 dark:text-slate-400 px-4 py-2 bg-white/50 dark:bg-slate-800/50 rounded-xl border border-slate-200/50 dark:border-slate-700/50">
            Updated {{ formatTime(stats.last_updated) }}
          </span>
        </div>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="!stats && isConnected" class="p-16 text-center">
      <div class="relative mb-6">
        <div class="w-16 h-16 border-4 border-blue-200 dark:border-blue-800 border-t-blue-600 dark:border-t-blue-400 rounded-full animate-spin mx-auto"></div>
        <div class="absolute inset-0 w-16 h-16 border-4 border-transparent border-t-purple-400 rounded-full animate-spin mx-auto" style="animation-direction: reverse; animation-duration: 1.5s;"></div>
      </div>
      <h4 class="text-lg font-semibold text-slate-900 dark:text-white mb-2">Loading real-time data...</h4>
      <p class="text-slate-600 dark:text-slate-400">Please wait while we connect to your analytics</p>
    </div>

    <!-- Connection Error -->
    <div v-else-if="connectionError" class="p-16 text-center">
      <div class="relative mb-6">
        <div class="w-24 h-24 gradient-danger rounded-full flex items-center justify-center mx-auto">
          <ExclamationTriangleIcon class="h-12 w-12 text-white" />
        </div>
        <div class="absolute inset-0 w-24 h-24 gradient-danger rounded-full opacity-20 blur-xl mx-auto"></div>
      </div>
      <h4 class="text-xl font-bold text-slate-900 dark:text-white mb-4">Connection Error</h4>
      <p class="text-slate-600 dark:text-slate-400 mb-6">{{ connectionError }}</p>
      <button
        @click="connect"
        class="btn-modern px-6 py-3 gradient-primary text-white rounded-xl hover:shadow-glow transition-all duration-300 font-semibold hover-lift"
      >
        Retry Connection
      </button>
    </div>

    <!-- Real-time Stats -->
    <div v-else-if="stats" class="p-8 space-y-8">
      <!-- Key Metrics -->
      <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
        <!-- Active Visitors -->
        <div class="glass dark:glass-dark rounded-xl p-6 hover-lift interactive-card group overflow-hidden relative">
          <div class="absolute inset-0 gradient-success opacity-0 group-hover:opacity-5 transition-opacity duration-300"></div>
          <div class="relative z-10">
            <div class="flex items-center justify-between mb-4">
              <div class="p-3 bg-green-500/10 dark:bg-green-400/10 rounded-xl group-hover:shadow-glow-green transition-all duration-300">
                <UsersIcon class="h-8 w-8 text-green-600 dark:text-green-400 group-hover:scale-110 transition-transform duration-200" />
              </div>
              <div class="text-right">
                <div class="text-3xl font-bold text-slate-900 dark:text-white mb-1 group-hover:scale-105 transition-transform duration-200">
                  {{ formatNumber(stats.active_visitors) }}
                </div>
                <div class="text-sm text-green-600 dark:text-green-400 font-medium">Live now</div>
              </div>
            </div>
            <h3 class="text-lg font-semibold text-slate-700 dark:text-slate-300 mb-2">Active Visitors</h3>
            <p class="text-sm text-slate-600 dark:text-slate-400">Currently browsing your site</p>
          </div>
        </div>

        <!-- 24h Page Views -->
        <div class="glass dark:glass-dark rounded-xl p-6 hover-lift interactive-card group overflow-hidden relative">
          <div class="absolute inset-0 gradient-primary opacity-0 group-hover:opacity-5 transition-opacity duration-300"></div>
          <div class="relative z-10">
            <div class="flex items-center justify-between mb-4">
              <div class="p-3 bg-blue-500/10 dark:bg-blue-400/10 rounded-xl group-hover:shadow-glow-blue transition-all duration-300">
                <EyeIcon class="h-8 w-8 text-blue-600 dark:text-blue-400 group-hover:scale-110 transition-transform duration-200" />
              </div>
              <div class="text-right">
                <div class="text-3xl font-bold text-slate-900 dark:text-white mb-1 group-hover:scale-105 transition-transform duration-200">
                  {{ formatNumber(stats.page_views_last_24h) }}
                </div>
                <div class="text-sm text-blue-600 dark:text-blue-400 font-medium">Last 24 hours</div>
              </div>
            </div>
            <h3 class="text-lg font-semibold text-slate-700 dark:text-slate-300 mb-2">Page Views</h3>
            <p class="text-sm text-slate-600 dark:text-slate-400">Total page views today</p>
          </div>
        </div>
      </div>

      <!-- Top Pages -->
      <div v-if="stats.top_pages?.length" class="glass dark:glass-dark rounded-xl p-6">
        <h4 class="text-lg font-semibold text-slate-900 dark:text-white mb-4">Top Pages (Last 30 minutes)</h4>
        <div class="space-y-3">
          <div
            v-for="page in stats.top_pages.slice(0, 5)"
            :key="page.url"
            class="flex items-center justify-between py-3 px-4 bg-white/50 dark:bg-slate-800/50 rounded-lg hover:bg-white/70 dark:hover:bg-slate-700/50 transition-all duration-200 hover-lift"
          >
            <div class="flex-1 min-w-0">
              <p class="text-sm font-medium text-slate-900 dark:text-white truncate">
                {{ formatURL(page.url) }}
              </p>
            </div>
            <div class="ml-4 flex items-center">
              <span class="text-sm font-semibold text-slate-700 dark:text-slate-300">{{ formatNumber(page.page_views) }} views</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Top Countries and Referrers -->
      <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
        <!-- Top Countries -->
        <div v-if="stats.top_countries?.length" class="glass dark:glass-dark rounded-xl p-6">
          <h4 class="text-lg font-semibold text-slate-900 dark:text-white mb-4">Top Countries</h4>
          <div class="space-y-3">
            <div
              v-for="country in stats.top_countries.slice(0, 5)"
              :key="country.country"
              class="flex items-center justify-between py-3 px-4 bg-white/50 dark:bg-slate-800/50 rounded-lg hover:bg-white/70 dark:hover:bg-slate-700/50 transition-all duration-200 hover-lift"
            >
              <span class="text-sm font-medium text-slate-700 dark:text-slate-300">{{ country.country || 'Unknown' }}</span>
              <span class="text-sm font-semibold text-slate-600 dark:text-slate-400">{{ formatNumber(country.visitors) }}</span>
            </div>
          </div>
        </div>

        <!-- Top Referrers -->
        <div v-if="stats.top_referrers?.length" class="glass dark:glass-dark rounded-xl p-6">
          <h4 class="text-lg font-semibold text-slate-900 dark:text-white mb-4">Top Referrers</h4>
          <div class="space-y-3">
            <div
              v-for="referrer in stats.top_referrers.slice(0, 5)"
              :key="referrer.referrer"
              class="flex items-center justify-between py-3 px-4 bg-white/50 dark:bg-slate-800/50 rounded-lg hover:bg-white/70 dark:hover:bg-slate-700/50 transition-all duration-200 hover-lift"
            >
              <span class="text-sm font-medium text-slate-700 dark:text-slate-300 truncate">
                {{ formatReferrer(referrer.referrer) }}
              </span>
              <span class="text-sm font-semibold text-slate-600 dark:text-slate-400">{{ formatNumber(referrer.visitors) }}</span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- No Data State -->
    <div v-else class="p-16 text-center">
      <div class="relative mb-8">
        <div class="w-24 h-24 gradient-secondary rounded-full flex items-center justify-center mx-auto mb-6 animate-pulse">
          <ChartBarIcon class="h-12 w-12 text-white" />
        </div>
        <div class="absolute inset-0 w-24 h-24 gradient-secondary rounded-full opacity-20 blur-xl mx-auto"></div>
      </div>
      <h4 class="text-2xl font-bold text-slate-900 dark:text-white mb-4">No real-time data available</h4>
      <p class="text-lg text-slate-600 dark:text-slate-400 mb-6">Make sure the tracking script is installed on your website</p>
      <p class="text-sm text-slate-500 dark:text-slate-500">The data will appear here once visitors start browsing your site</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRealtimeAnalytics } from '@/composables/useWebSocket'
import { UsersIcon, EyeIcon, ChartBarIcon, ExclamationTriangleIcon } from '@heroicons/vue/24/outline'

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
