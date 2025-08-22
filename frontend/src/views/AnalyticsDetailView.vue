<template>
  <div class="min-h-screen bg-gray-50">
    <!-- Header -->
    <header class="bg-white shadow-sm border-b border-gray-200">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="flex justify-between items-center h-16">
          <div class="flex items-center">
            <button
              @click="$router.push('/dashboard')"
              class="text-gray-400 hover:text-gray-600 mr-4"
            >
              <ArrowLeftIcon class="h-5 w-5" />
            </button>
            <div>
              <h1 class="text-xl font-semibold text-gray-900">
                {{ currentWebsite?.name || 'Analytics Dashboard' }}
              </h1>
              <p class="text-sm text-gray-500">{{ currentWebsite?.domain }}</p>
            </div>
          </div>
          
          <!-- Time Range Selector -->
          <div class="flex items-center space-x-4">
            <select
              v-model="analyticsStore.selectedPeriod"
              @change="handlePeriodChange"
              class="rounded-lg border border-gray-300 px-3 py-2 text-sm focus:border-blue-500 focus:ring-1 focus:ring-blue-500"
            >
              <option value="1d">Last 24 hours</option>
              <option value="7d">Last 7 days</option>
              <option value="30d">Last 30 days</option>
              <option value="90d">Last 90 days</option>
            </select>
            
            <button
              @click="refreshData"
              :disabled="analyticsStore.isLoading"
              class="bg-blue-600 text-white px-4 py-2 rounded-lg hover:bg-blue-700 transition-colors text-sm font-medium disabled:opacity-50"
            >
              <ArrowPathIcon class="h-4 w-4" :class="{ 'animate-spin': analyticsStore.isLoading }" />
            </button>
          </div>
        </div>
      </div>
    </header>

    <!-- Main Content -->
    <main class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <!-- Loading State -->
      <div v-if="analyticsStore.isLoading && !analyticsStore.hasData" class="text-center py-12">
        <div class="w-8 h-8 border-2 border-blue-600 border-t-transparent rounded-full animate-spin mx-auto mb-4"></div>
        <p class="text-gray-600">Loading analytics data...</p>
      </div>

      <!-- Error State -->
      <div v-else-if="analyticsStore.error" class="bg-red-50 border border-red-200 rounded-lg p-4 mb-6">
        <div class="flex items-center">
          <ExclamationTriangleIcon class="h-5 w-5 text-red-400 mr-2" />
          <p class="text-red-700 text-sm">{{ analyticsStore.error }}</p>
        </div>
      </div>

      <!-- Dashboard Content -->
      <div v-else-if="analyticsStore.hasData" class="space-y-8">
        <!-- Time Range Info -->
        <div class="bg-white rounded-lg shadow p-6">
          <div class="flex items-center justify-between">
            <h2 class="text-lg font-medium text-gray-900">Analytics Overview</h2>
            <div class="text-sm text-gray-500">
              {{ analyticsStore.timeRangeText }}
              <span v-if="analyticsStore.dashboardData?.last_updated" class="ml-2">
                • Updated {{ formatLastUpdated(analyticsStore.dashboardData.last_updated) }}
              </span>
            </div>
          </div>
        </div>

        <!-- Key Metrics -->
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
          <div class="bg-white rounded-lg shadow p-6">
            <div class="flex items-center">
              <div class="p-2 bg-blue-100 rounded-lg">
                <EyeIcon class="h-6 w-6 text-blue-600" />
              </div>
              <div class="ml-4">
                <h3 class="text-sm font-medium text-gray-900">Page Views</h3>
                <p class="text-2xl font-bold text-gray-900">
                  {{ formatNumber(analyticsStore.overview?.total_page_views || 0) }}
                </p>
                <p class="text-xs text-gray-500">Total page views</p>
              </div>
            </div>
          </div>

          <div class="bg-white rounded-lg shadow p-6">
            <div class="flex items-center">
              <div class="p-2 bg-green-100 rounded-lg">
                <UsersIcon class="h-6 w-6 text-green-600" />
              </div>
              <div class="ml-4">
                <h3 class="text-sm font-medium text-gray-900">Unique Visitors</h3>
                <p class="text-2xl font-bold text-gray-900">
                  {{ formatNumber(analyticsStore.overview?.unique_visitors || 0) }}
                </p>
                <p class="text-xs text-gray-500">Individual users</p>
              </div>
            </div>
          </div>

          <div class="bg-white rounded-lg shadow p-6">
            <div class="flex items-center">
              <div class="p-2 bg-purple-100 rounded-lg">
                <ClockIcon class="h-6 w-6 text-purple-600" />
              </div>
              <div class="ml-4">
                <h3 class="text-sm font-medium text-gray-900">Sessions</h3>
                <p class="text-2xl font-bold text-gray-900">
                  {{ formatNumber(analyticsStore.overview?.total_sessions || 0) }}
                </p>
                <p class="text-xs text-gray-500">User sessions</p>
              </div>
            </div>
          </div>

          <div class="bg-white rounded-lg shadow p-6">
            <div class="flex items-center">
              <div class="p-2 bg-yellow-100 rounded-lg">
                <ChartBarIcon class="h-6 w-6 text-yellow-600" />
              </div>
              <div class="ml-4">
                <h3 class="text-sm font-medium text-gray-900">Pages/Session</h3>
                <p class="text-2xl font-bold text-gray-900">
                  {{ formatDecimal(analyticsStore.overview?.pages_per_session || 0) }}
                </p>
                <p class="text-xs text-gray-500">Average per session</p>
              </div>
            </div>
          </div>
        </div>

        <!-- Charts Row 1: Time-based Analytics -->
        <div class="grid grid-cols-1 lg:grid-cols-2 gap-8">
          <!-- Hourly Traffic -->
          <div class="bg-white rounded-lg shadow p-6">
            <h3 class="text-lg font-medium text-gray-900 mb-4">Hourly Traffic</h3>
            <LineChart
              v-if="hourlyChartData"
              :data="hourlyChartData"
              :height="300"
              :options="{ plugins: { legend: { display: true } } }"
            />
            <div v-else class="flex items-center justify-center h-72 text-gray-500">
              <p>No hourly data available</p>
            </div>
          </div>

          <!-- Daily Traffic -->
          <div class="bg-white rounded-lg shadow p-6">
            <h3 class="text-lg font-medium text-gray-900 mb-4">Daily Traffic</h3>
            <LineChart
              v-if="dailyChartData"
              :data="dailyChartData"
              :height="300"
              :options="{ plugins: { legend: { display: true } } }"
            />
            <div v-else class="flex items-center justify-center h-72 text-gray-500">
              <p>No daily data available</p>
            </div>
          </div>
        </div>

        <!-- Charts Row 2: Top Content and Traffic Sources -->
        <div class="grid grid-cols-1 lg:grid-cols-2 gap-8">
          <!-- Top Pages -->
          <div class="bg-white rounded-lg shadow p-6">
            <h3 class="text-lg font-medium text-gray-900 mb-4">Top Pages</h3>
            <BarChart
              v-if="topPagesChartData"
              :data="topPagesChartData"
              :height="300"
              :horizontal="true"
            />
            <div v-else class="flex items-center justify-center h-72 text-gray-500">
              <p>No page data available</p>
            </div>
          </div>

          <!-- Top Countries -->
          <div class="bg-white rounded-lg shadow p-6">
            <h3 class="text-lg font-medium text-gray-900 mb-4">Top Countries</h3>
            <BarChart
              v-if="topCountriesChartData"
              :data="topCountriesChartData"
              :height="300"
              :horizontal="true"
            />
            <div v-else class="flex items-center justify-center h-72 text-gray-500">
              <p>No country data available</p>
            </div>
          </div>
        </div>

        <!-- Charts Row 3: Device and Browser Analytics -->
        <div class="grid grid-cols-1 lg:grid-cols-2 gap-8">
          <!-- Device Breakdown -->
          <div class="bg-white rounded-lg shadow p-6">
            <h3 class="text-lg font-medium text-gray-900 mb-4">Device Types</h3>
            <DoughnutChart
              v-if="deviceChartData"
              :data="deviceChartData"
              :height="300"
            />
            <div v-else class="flex items-center justify-center h-72 text-gray-500">
              <p>No device data available</p>
            </div>
          </div>

          <!-- Browser Breakdown -->
          <div class="bg-white rounded-lg shadow p-6">
            <h3 class="text-lg font-medium text-gray-900 mb-4">Top Browsers</h3>
            <DoughnutChart
              v-if="browserChartData"
              :data="browserChartData"
              :height="300"
            />
            <div v-else class="flex items-center justify-center h-72 text-gray-500">
              <p>No browser data available</p>
            </div>
          </div>
        </div>

        <!-- Detailed Tables -->
        <div class="grid grid-cols-1 lg:grid-cols-2 gap-8">
          <!-- Top Referrers Table -->
          <div class="bg-white rounded-lg shadow">
            <div class="px-6 py-4 border-b border-gray-200">
              <h3 class="text-lg font-medium text-gray-900">Top Referrers</h3>
            </div>
            <div class="p-6">
              <div v-if="analyticsStore.charts?.top_referrers?.length" class="space-y-3">
                <div
                  v-for="referrer in analyticsStore.charts.top_referrers.slice(0, 10)"
                  :key="referrer.referrer"
                  class="flex items-center justify-between py-2 border-b border-gray-100"
                >
                  <div class="flex-1 min-w-0">
                    <p class="text-sm font-medium text-gray-900 truncate">
                      {{ getReferrerDisplay(referrer.referrer) }}
                    </p>
                    <p class="text-xs text-gray-500">{{ referrer.referrer }}</p>
                  </div>
                  <div class="text-right">
                    <p class="text-sm font-medium text-gray-900">{{ formatNumber(referrer.visitors) }}</p>
                    <p class="text-xs text-gray-500">visitors</p>
                  </div>
                </div>
              </div>
              <div v-else class="text-center py-8 text-gray-500">
                <p>No referrer data available</p>
              </div>
            </div>
          </div>

          <!-- Page Details Table -->
          <div class="bg-white rounded-lg shadow">
            <div class="px-6 py-4 border-b border-gray-200">
              <h3 class="text-lg font-medium text-gray-900">Page Performance</h3>
            </div>
            <div class="p-6">
              <div v-if="analyticsStore.charts?.top_pages?.length" class="space-y-3">
                <div
                  v-for="page in analyticsStore.charts.top_pages.slice(0, 10)"
                  :key="page.url"
                  class="flex items-center justify-between py-2 border-b border-gray-100"
                >
                  <div class="flex-1 min-w-0">
                    <p class="text-sm font-medium text-gray-900 truncate">{{ getPageDisplay(page.url) }}</p>
                    <p class="text-xs text-gray-500">{{ page.url }}</p>
                  </div>
                  <div class="text-right">
                    <p class="text-sm font-medium text-gray-900">{{ formatNumber(page.page_views) }}</p>
                    <p class="text-xs text-gray-500">views</p>
                  </div>
                </div>
              </div>
              <div v-else class="text-center py-8 text-gray-500">
                <p>No page data available</p>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Empty State -->
      <div v-else class="text-center py-12">
        <ChartBarIcon class="h-12 w-12 text-gray-400 mx-auto mb-4" />
        <h3 class="text-lg font-medium text-gray-900 mb-2">No Analytics Data</h3>
        <p class="text-gray-600 mb-4">Start collecting data by adding the tracking script to your website.</p>
        <button
          @click="refreshData"
          class="bg-blue-600 text-white px-4 py-2 rounded-lg hover:bg-blue-700 transition-colors"
        >
          Refresh Data
        </button>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useWebsiteStore } from '../stores/website'
import { useAnalyticsStore } from '../stores/analytics'

import LineChart from '../components/charts/LineChart.vue'
import BarChart from '../components/charts/BarChart.vue'
import DoughnutChart from '../components/charts/DoughnutChart.vue'

import {
  ArrowLeftIcon,
  ArrowPathIcon,
  EyeIcon,
  UsersIcon,
  ClockIcon,
  ChartBarIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'

const route = useRoute()
const router = useRouter()
const websiteStore = useWebsiteStore()
const analyticsStore = useAnalyticsStore()

const websiteId = computed(() => route.params.websiteId as string)

const currentWebsite = computed(() => {
  return websiteStore.websites.find(w => w.tracking_id === websiteId.value)
})

// Chart Data Computed Properties
const hourlyChartData = computed(() => {
  const hourlyData = analyticsStore.charts?.hourly_data
  console.log('Hourly data:', hourlyData)
  if (!hourlyData?.length) {
    console.log('No hourly data available')
    return null
  }

  const chartData = {
    labels: hourlyData.map(item => {
      const date = new Date(item.hour)
      return date.toLocaleTimeString('en-US', { hour: 'numeric', hour12: true })
    }),
    datasets: [
      {
        label: 'Page Views',
        data: hourlyData.map(item => item.page_views),
        borderColor: '#3b82f6',
        backgroundColor: 'rgba(59, 130, 246, 0.1)',
        fill: true
      },
      {
        label: 'Unique Visitors',
        data: hourlyData.map(item => item.unique_visitors),
        borderColor: '#10b981',
        backgroundColor: 'rgba(16, 185, 129, 0.1)',
        fill: true
      }
    ]
  }
  console.log('Hourly chart data:', chartData)
  return chartData
})

const dailyChartData = computed(() => {
  const dailyData = analyticsStore.charts?.daily_data
  console.log('Daily data:', dailyData)
  if (!dailyData?.length) {
    console.log('No daily data available')
    return null
  }

  const chartData = {
    labels: dailyData.map(item => {
      const date = new Date(item.date)
      return date.toLocaleDateString('en-US', { month: 'short', day: 'numeric' })
    }),
    datasets: [
      {
        label: 'Page Views',
        data: dailyData.map(item => item.page_views),
        borderColor: '#3b82f6',
        backgroundColor: 'rgba(59, 130, 246, 0.1)',
        fill: true
      },
      {
        label: 'Unique Visitors',
        data: dailyData.map(item => item.unique_visitors),
        borderColor: '#10b981',
        backgroundColor: 'rgba(16, 185, 129, 0.1)',
        fill: true
      }
    ]
  }
  console.log('Daily chart data:', chartData)
  return chartData
})

const topPagesChartData = computed(() => {
  const topPages = analyticsStore.charts?.top_pages?.slice(0, 8)
  console.log('Top pages data:', topPages)
  if (!topPages?.length) {
    console.log('No pages data available')
    return null
  }

  const chartData = {
    labels: topPages.map(page => getPageDisplay(page.url)),
    datasets: [
      {
        label: 'Page Views',
        data: topPages.map(page => page.page_views),
        backgroundColor: [
          '#3b82f6', '#10b981', '#f59e0b', '#ef4444',
          '#8b5cf6', '#06b6d4', '#84cc16', '#f97316'
        ]
      }
    ]
  }
  console.log('Top pages chart data:', chartData)
  return chartData
})

const topCountriesChartData = computed(() => {
  const topCountries = analyticsStore.charts?.top_countries?.slice(0, 8)
  if (!topCountries?.length) return null

  return {
    labels: topCountries.map(country => country.country),
    datasets: [
      {
        label: 'Visitors',
        data: topCountries.map(country => country.visitors),
        backgroundColor: [
          '#3b82f6', '#10b981', '#f59e0b', '#ef4444',
          '#8b5cf6', '#06b6d4', '#84cc16', '#f97316'
        ]
      }
    ]
  }
})

const deviceChartData = computed(() => {
  const devices = analyticsStore.charts?.device_breakdown
  if (!devices?.length) return null

  return {
    labels: devices.map(device => device.device_type.charAt(0).toUpperCase() + device.device_type.slice(1)),
    datasets: [
      {
        label: 'Visitors',
        data: devices.map(device => device.visitors),
        backgroundColor: ['#3b82f6', '#10b981', '#f59e0b', '#ef4444', '#8b5cf6'],
        borderWidth: 2,
        borderColor: ['#fff', '#fff', '#fff', '#fff', '#fff']
      }
    ]
  }
})

const browserChartData = computed(() => {
  const browsers = analyticsStore.charts?.browser_breakdown?.slice(0, 6)
  if (!browsers?.length) return null

  return {
    labels: browsers.map(browser => browser.browser),
    datasets: [
      {
        label: 'Visitors',
        data: browsers.map(browser => browser.visitors),
        backgroundColor: ['#3b82f6', '#10b981', '#f59e0b', '#ef4444', '#8b5cf6', '#06b6d4'],
        borderWidth: 2,
        borderColor: ['#fff', '#fff', '#fff', '#fff', '#fff', '#fff']
      }
    ]
  }
})

// Helper Functions
const formatNumber = (num: number): string => {
  if (num >= 1000000) {
    return (num / 1000000).toFixed(1) + 'M'
  } else if (num >= 1000) {
    return (num / 1000).toFixed(1) + 'K'
  }
  return num.toLocaleString()
}

const formatDecimal = (num: number): string => {
  return num.toFixed(1)
}

const formatLastUpdated = (timestamp: string): string => {
  const date = new Date(timestamp)
  return date.toLocaleTimeString('en-US', { 
    hour: 'numeric', 
    minute: '2-digit',
    hour12: true 
  })
}

const getReferrerDisplay = (referrer: string): string => {
  try {
    const url = new URL(referrer)
    return url.hostname.replace('www.', '')
  } catch {
    return referrer || 'Direct'
  }
}

const getPageDisplay = (url: string): string => {
  try {
    const urlObj = new URL(url)
    return urlObj.pathname || '/'
  } catch {
    return url
  }
}

const refreshData = async () => {
  if (websiteId.value) {
    await analyticsStore.fetchDashboardData(websiteId.value)
  }
}

const handlePeriodChange = async () => {
  await refreshData()
}

// Initialize
onMounted(async () => {
  // Ensure websites are loaded
  if (websiteStore.websites.length === 0) {
    await websiteStore.fetchWebsites()
  }
  
  // Load analytics data
  if (websiteId.value) {
    analyticsStore.setWebsiteId(websiteId.value)
    await analyticsStore.fetchDashboardData(websiteId.value)
  }
})

// Watch for route changes
watch(() => route.params.websiteId, async (newWebsiteId) => {
  if (newWebsiteId) {
    analyticsStore.setWebsiteId(newWebsiteId as string)
    await analyticsStore.fetchDashboardData(newWebsiteId as string)
  }
})
</script>
