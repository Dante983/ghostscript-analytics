<template>
  <div class="min-h-screen">
    <!-- Animated Background Elements -->
    <!-- <div class="absolute inset-0 overflow-hidden pointer-events-none"> -->
    <!--   <div class="absolute -top-40 -right-40 w-96 h-96 gradient-secondary rounded-full opacity-10 blur-3xl animate-pulse"></div> -->
    <!-- </div> -->

    <!-- Header -->
    <header class="relative z-10 glass dark:glass-dark shadow-large border-b border-white/20 dark:border-white/10">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="flex justify-between items-center h-20">
          <div class="flex items-center">
            <button
              @click="$router.push('/dashboard')"
              class="p-3 text-slate-400 hover:text-slate-600 dark:hover:text-slate-300 mr-4 rounded-xl hover:bg-white/50 dark:hover:bg-slate-800/50 transition-all duration-200 hover-lift"
            >
              <ArrowLeftIcon class="h-6 w-6" />
            </button>
            <div>
              <h1 class="text-2xl font-bold text-slate-900 dark:text-white">
                {{ currentWebsite?.name || 'Analytics Dashboard' }}
              </h1>
              <p class="text-slate-600 dark:text-slate-400">{{ currentWebsite?.domain }}</p>
            </div>
          </div>
          
          <!-- Time Range Selector -->
          <div class="flex items-center space-x-4">
            <select
              v-model="analyticsStore.selectedPeriod"
              @change="handlePeriodChange"
              class="px-4 py-3 bg-white/50 dark:bg-slate-800/50 border border-slate-300 dark:border-slate-600 rounded-xl text-sm focus:ring-2 focus:ring-purple-500 focus:border-purple-500 dark:focus:border-purple-400 transition-all duration-200 text-slate-900 dark:text-white"
            >
              <option value="1d">Last 24 hours</option>
              <option value="7d">Last 7 days</option>
              <option value="30d">Last 30 days</option>
              <option value="90d">Last 90 days</option>
            </select>
            
            <button
              v-if="currentWebsite"
              @click="showTrackingScript = true"
              class="btn-modern px-4 py-3 bg-green-500 hover:bg-green-600 text-white rounded-xl hover:shadow-glow-green transition-all duration-300 text-sm font-semibold hover-lift flex items-center space-x-2"
            >
              <CodeBracketIcon class="h-5 w-5" />
              <span>Get Script</span>
            </button>
            
            <button
              @click="refreshData"
              :disabled="analyticsStore.isLoading"
              class="btn-modern px-4 py-3 gradient-secondary text-white rounded-xl hover:shadow-glow-purple transition-all duration-300 text-sm font-semibold disabled:opacity-50 disabled:cursor-not-allowed hover-lift flex items-center space-x-2"
            >
              <ArrowPathIcon class="h-5 w-5" :class="{ 'animate-spin': analyticsStore.isLoading }" />
              <span>Refresh</span>
            </button>
          </div>
        </div>
      </div>
    </header>

    <!-- Main Content -->
    <main class="relative z-10 max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8 space-y-8">
      <!-- Loading State -->
      <div v-if="analyticsStore.isLoading && !analyticsStore.hasData" class="glass dark:glass-dark rounded-2xl p-16 text-center shadow-large fade-in-up">
        <div class="relative mb-6">
          <div class="w-16 h-16 border-4 border-blue-200 dark:border-blue-800 border-t-blue-600 dark:border-t-blue-400 rounded-full animate-spin mx-auto"></div>
          <div class="absolute inset-0 w-16 h-16 border-4 border-transparent border-t-purple-400 rounded-full animate-spin mx-auto" style="animation-direction: reverse; animation-duration: 1.5s;"></div>
        </div>
        <h4 class="text-lg font-semibold text-slate-900 dark:text-white mb-2">Loading analytics data...</h4>
        <p class="text-slate-600 dark:text-slate-400">Please wait while we fetch your data</p>
      </div>

      <!-- Error State -->
      <div v-else-if="analyticsStore.error" class="glass dark:glass-dark rounded-xl border-l-4 border-red-500 p-6 shadow-large fade-in-up">
        <div class="flex items-center">
          <div class="p-2 bg-red-100 dark:bg-red-900/30 rounded-lg mr-4">
            <ExclamationTriangleIcon class="h-6 w-6 text-red-600 dark:text-red-400" />
          </div>
          <div>
            <h4 class="text-lg font-semibold text-red-800 dark:text-red-300 mb-1">Error</h4>
            <p class="text-red-700 dark:text-red-400">{{ analyticsStore.error }}</p>
          </div>
        </div>
      </div>

      <!-- Dashboard Content -->
      <div v-else-if="analyticsStore.hasData" class="space-y-8">
        <!-- Time Range Info -->
        <div class="glass dark:glass-dark rounded-2xl p-6 shadow-large fade-in-up">
          <div class="flex items-center justify-between">
            <h2 class="text-xl font-bold text-slate-900 dark:text-white">Analytics Overview</h2>
            <div class="text-sm text-slate-600 dark:text-slate-400 px-4 py-2 bg-white/50 dark:bg-slate-800/50 rounded-xl border border-slate-200/50 dark:border-slate-700/50">
              {{ analyticsStore.timeRangeText }}
              <span v-if="analyticsStore.dashboardData?.last_updated" class="ml-2">
                • Updated {{ formatLastUpdated(analyticsStore.dashboardData.last_updated) }}
              </span>
            </div>
          </div>
        </div>

        <!-- Key Metrics -->
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 slide-in-right">
          <div class="glass dark:glass-dark rounded-xl p-6 hover-lift interactive-card group overflow-hidden relative">
            <div class="absolute inset-0 gradient-primary opacity-0 group-hover:opacity-5 transition-opacity duration-300"></div>
            <div class="relative z-10">
              <div class="flex items-center mb-4">
                <div class="p-3 bg-blue-500/10 dark:bg-blue-400/10 rounded-xl group-hover:shadow-glow-blue transition-all duration-300">
                  <EyeIcon class="h-6 w-6 text-blue-600 dark:text-blue-400 group-hover:scale-110 transition-transform duration-200" />
                </div>
                <div class="ml-4">
                  <h3 class="text-sm font-medium text-slate-700 dark:text-slate-300">Page Views</h3>
                  <p class="text-2xl font-bold text-slate-900 dark:text-white group-hover:scale-105 transition-transform duration-200">
                    {{ formatNumber(analyticsStore.overview?.total_page_views || 0) }}
                  </p>
                  <p class="text-xs text-slate-500 dark:text-slate-500">Total page views</p>
                </div>
              </div>
            </div>
          </div>

          <div class="glass dark:glass-dark rounded-xl p-6 hover-lift interactive-card group overflow-hidden relative">
            <div class="absolute inset-0 gradient-success opacity-0 group-hover:opacity-5 transition-opacity duration-300"></div>
            <div class="relative z-10">
              <div class="flex items-center mb-4">
                <div class="p-3 bg-green-500/10 dark:bg-green-400/10 rounded-xl group-hover:shadow-glow-green transition-all duration-300">
                  <UsersIcon class="h-6 w-6 text-green-600 dark:text-green-400 group-hover:scale-110 transition-transform duration-200" />
                </div>
                <div class="ml-4">
                  <h3 class="text-sm font-medium text-slate-700 dark:text-slate-300">Unique Visitors</h3>
                  <p class="text-2xl font-bold text-slate-900 dark:text-white group-hover:scale-105 transition-transform duration-200">
                    {{ formatNumber(analyticsStore.overview?.unique_visitors || 0) }}
                  </p>
                  <p class="text-xs text-slate-500 dark:text-slate-500">Individual users</p>
                </div>
              </div>
            </div>
          </div>

          <div class="glass dark:glass-dark rounded-xl p-6 hover-lift interactive-card group overflow-hidden relative">
            <div class="absolute inset-0 gradient-secondary opacity-0 group-hover:opacity-5 transition-opacity duration-300"></div>
            <div class="relative z-10">
              <div class="flex items-center mb-4">
                <div class="p-3 bg-purple-500/10 dark:bg-purple-400/10 rounded-xl group-hover:shadow-glow-purple transition-all duration-300">
                  <ClockIcon class="h-6 w-6 text-purple-600 dark:text-purple-400 group-hover:scale-110 transition-transform duration-200" />
                </div>
                <div class="ml-4">
                  <h3 class="text-sm font-medium text-slate-700 dark:text-slate-300">Sessions</h3>
                  <p class="text-2xl font-bold text-slate-900 dark:text-white group-hover:scale-105 transition-transform duration-200">
                    {{ formatNumber(analyticsStore.overview?.total_sessions || 0) }}
                  </p>
                  <p class="text-xs text-slate-500 dark:text-slate-500">User sessions</p>
                </div>
              </div>
            </div>
          </div>

          <div class="glass dark:glass-dark rounded-xl p-6 hover-lift interactive-card group overflow-hidden relative">
            <div class="absolute inset-0 gradient-warning opacity-0 group-hover:opacity-5 transition-opacity duration-300"></div>
            <div class="relative z-10">
              <div class="flex items-center mb-4">
                <div class="p-3 bg-yellow-500/10 dark:bg-yellow-400/10 rounded-xl group-hover:shadow-glow transition-all duration-300">
                  <ChartBarIcon class="h-6 w-6 text-yellow-600 dark:text-yellow-400 group-hover:scale-110 transition-transform duration-200" />
                </div>
                <div class="ml-4">
                  <h3 class="text-sm font-medium text-slate-700 dark:text-slate-300">Pages/Session</h3>
                  <p class="text-2xl font-bold text-slate-900 dark:text-white group-hover:scale-105 transition-transform duration-200">
                    {{ formatDecimal(analyticsStore.overview?.pages_per_session || 0) }}
                  </p>
                  <p class="text-xs text-slate-500 dark:text-slate-500">Average per session</p>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Charts Row 1: Time-based Analytics -->
        <div class="grid grid-cols-1 lg:grid-cols-2 gap-8 fade-in-up">
          <!-- Hourly Traffic -->
          <div class="glass dark:glass-dark rounded-2xl p-6 shadow-large">
            <h3 class="text-lg font-semibold text-slate-900 dark:text-white mb-4">Hourly Traffic</h3>
            <LineChart
              v-if="hourlyChartData"
              :data="hourlyChartData"
              :height="300"
              :options="{ plugins: { legend: { display: true } } }"
            />
            <div v-else class="flex items-center justify-center h-72 text-slate-500 dark:text-slate-400">
              <p>No hourly data available</p>
            </div>
          </div>

          <!-- Daily Traffic -->
          <div class="glass dark:glass-dark rounded-2xl p-6 shadow-large">
            <h3 class="text-lg font-semibold text-slate-900 dark:text-white mb-4">Daily Traffic</h3>
            <LineChart
              v-if="dailyChartData"
              :data="dailyChartData"
              :height="300"
              :options="{ plugins: { legend: { display: true } } }"
            />
            <div v-else class="flex items-center justify-center h-72 text-slate-500 dark:text-slate-400">
              <p>No daily data available</p>
            </div>
          </div>
        </div>

        <!-- Charts Row 2: Top Content and Traffic Sources -->
        <div class="grid grid-cols-1 lg:grid-cols-2 gap-8 fade-in-up">
          <!-- Top Pages -->
          <div class="glass dark:glass-dark rounded-2xl p-6 shadow-large">
            <h3 class="text-lg font-semibold text-slate-900 dark:text-white mb-4">Top Pages</h3>
            <BarChart
              v-if="topPagesChartData"
              :data="topPagesChartData"
              :height="300"
              :horizontal="true"
            />
            <div v-else class="flex items-center justify-center h-72 text-slate-500 dark:text-slate-400">
              <p>No page data available</p>
            </div>
          </div>

          <!-- Top Countries -->
          <div class="glass dark:glass-dark rounded-2xl p-6 shadow-large">
            <h3 class="text-lg font-semibold text-slate-900 dark:text-white mb-4">Top Countries</h3>
            <BarChart
              v-if="topCountriesChartData"
              :data="topCountriesChartData"
              :height="300"
              :horizontal="true"
            />
            <div v-else class="flex items-center justify-center h-72 text-slate-500 dark:text-slate-400">
              <p>No country data available</p>
            </div>
          </div>
        </div>

        <!-- Charts Row 3: Device and Browser Analytics -->
        <div class="grid grid-cols-1 lg:grid-cols-2 gap-8 fade-in-up">
          <!-- Device Breakdown -->
          <div class="glass dark:glass-dark rounded-2xl p-6 shadow-large relative">
            <h3 class="text-lg font-semibold text-slate-900 dark:text-white mb-4">
              Device Types
              <span v-if="!billingStore.hasDeviceStats" class="ml-2 px-2 py-1 bg-yellow-100 dark:bg-yellow-900/30 text-yellow-800 dark:text-yellow-300 text-xs font-medium rounded-full">Pro</span>
            </h3>
            
            <!-- Feature Gate for Free Users -->
            <div v-if="!billingStore.hasDeviceStats" class="absolute inset-0 bg-gradient-to-br from-slate-100/95 to-slate-200/95 dark:from-slate-800/95 dark:to-slate-900/95 backdrop-blur-sm rounded-2xl flex items-center justify-center z-10">
              <div class="text-center p-8">
                <ExclamationTriangleIcon class="w-12 h-12 text-yellow-500 mx-auto mb-4" />
                <h4 class="text-lg font-semibold text-slate-900 dark:text-white mb-2">Pro Feature</h4>
                <p class="text-slate-600 dark:text-slate-400 mb-4">Device analytics require a Pro plan or higher</p>
                <button
                  @click="router.push('/pricing')"
                  class="px-6 py-2 bg-gradient-to-r from-blue-600 to-purple-600 text-white rounded-lg hover:from-blue-700 hover:to-purple-700 transition-all duration-200"
                >
                  Upgrade Now
                </button>
              </div>
            </div>

            <DoughnutChart
              v-if="deviceChartData"
              :data="deviceChartData"
              :height="300"
            />
            <div v-else class="flex items-center justify-center h-72 text-slate-500 dark:text-slate-400">
              <p>No device data available</p>
            </div>
          </div>

          <!-- Browser Breakdown -->
          <div class="glass dark:glass-dark rounded-2xl p-6 shadow-large relative">
            <h3 class="text-lg font-semibold text-slate-900 dark:text-white mb-4">
              Top Browsers
              <span v-if="!billingStore.hasDeviceStats" class="ml-2 px-2 py-1 bg-yellow-100 dark:bg-yellow-900/30 text-yellow-800 dark:text-yellow-300 text-xs font-medium rounded-full">Pro</span>
            </h3>
            
            <!-- Feature Gate for Free Users -->
            <div v-if="!billingStore.hasDeviceStats" class="absolute inset-0 bg-gradient-to-br from-slate-100/95 to-slate-200/95 dark:from-slate-800/95 dark:to-slate-900/95 backdrop-blur-sm rounded-2xl flex items-center justify-center z-10">
              <div class="text-center p-8">
                <ExclamationTriangleIcon class="w-12 h-12 text-yellow-500 mx-auto mb-4" />
                <h4 class="text-lg font-semibold text-slate-900 dark:text-white mb-2">Pro Feature</h4>
                <p class="text-slate-600 dark:text-slate-400 mb-4">Browser analytics require a Pro plan or higher</p>
                <button
                  @click="router.push('/pricing')"
                  class="px-6 py-2 bg-gradient-to-r from-blue-600 to-purple-600 text-white rounded-lg hover:from-blue-700 hover:to-purple-700 transition-all duration-200"
                >
                  Upgrade Now
                </button>
              </div>
            </div>

            <DoughnutChart
              v-if="browserChartData"
              :data="browserChartData"
              :height="300"
            />
            <div v-else class="flex items-center justify-center h-72 text-slate-500 dark:text-slate-400">
              <p>No browser data available</p>
            </div>
          </div>
        </div>

        <!-- Detailed Tables -->
        <div class="grid grid-cols-1 lg:grid-cols-2 gap-8 fade-in-up">
          <!-- Top Referrers Table -->
          <div class="glass dark:glass-dark rounded-2xl shadow-large overflow-hidden">
            <div class="px-6 py-4 bg-gradient-to-r from-slate-50/50 to-purple-50/50 dark:from-slate-800/50 dark:to-slate-700/50 border-b border-slate-200/50 dark:border-slate-700/50">
              <h3 class="text-lg font-semibold text-slate-900 dark:text-white">Top Referrers</h3>
            </div>
            <div class="p-6">
              <div v-if="analyticsStore.charts?.top_referrers?.length" class="space-y-3">
                <div
                  v-for="referrer in analyticsStore.charts.top_referrers.slice(0, 10)"
                  :key="referrer.referrer"
                  class="flex items-center justify-between py-3 px-4 bg-white/50 dark:bg-slate-800/50 rounded-lg hover:bg-white/70 dark:hover:bg-slate-700/50 transition-all duration-200 hover-lift"
                >
                  <div class="flex-1 min-w-0">
                    <p class="text-sm font-medium text-slate-900 dark:text-white truncate">
                      {{ getReferrerDisplay(referrer.referrer) }}
                    </p>
                    <p class="text-xs text-slate-500 dark:text-slate-500">{{ referrer.referrer }}</p>
                  </div>
                  <div class="text-right">
                    <p class="text-sm font-medium text-slate-900 dark:text-white">{{ formatNumber(referrer.visitors) }}</p>
                    <p class="text-xs text-slate-500 dark:text-slate-500">visitors</p>
                  </div>
                </div>
              </div>
              <div v-else class="text-center py-8 text-slate-500 dark:text-slate-400">
                <p>No referrer data available</p>
              </div>
            </div>
          </div>

          <!-- Page Details Table -->
          <div class="glass dark:glass-dark rounded-2xl shadow-large overflow-hidden">
            <div class="px-6 py-4 bg-gradient-to-r from-slate-50/50 to-blue-50/50 dark:from-slate-800/50 dark:to-slate-700/50 border-b border-slate-200/50 dark:border-slate-700/50">
              <h3 class="text-lg font-semibold text-slate-900 dark:text-white">Page Performance</h3>
            </div>
            <div class="p-6">
              <div v-if="analyticsStore.charts?.top_pages?.length" class="space-y-3">
                <div
                  v-for="page in analyticsStore.charts.top_pages.slice(0, 10)"
                  :key="page.url"
                  class="flex items-center justify-between py-3 px-4 bg-white/50 dark:bg-slate-800/50 rounded-lg hover:bg-white/70 dark:hover:bg-slate-700/50 transition-all duration-200 hover-lift"
                >
                  <div class="flex-1 min-w-0">
                    <p class="text-sm font-medium text-slate-900 dark:text-white truncate">{{ getPageDisplay(page.url) }}</p>
                    <p class="text-xs text-slate-500 dark:text-slate-500">{{ page.url }}</p>
                  </div>
                  <div class="text-right">
                    <p class="text-sm font-medium text-slate-900 dark:text-white">{{ formatNumber(page.page_views) }}</p>
                    <p class="text-xs text-slate-500 dark:text-slate-500">views</p>
                  </div>
                </div>
              </div>
              <div v-else class="text-center py-8 text-slate-500 dark:text-slate-400">
                <p>No page data available</p>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Empty State -->
      <div v-else class="glass dark:glass-dark rounded-2xl p-16 text-center shadow-large fade-in-up">
        <div class="relative mb-8">
          <div class="w-24 h-24 gradient-secondary rounded-full flex items-center justify-center mx-auto mb-6 animate-pulse">
            <ChartBarIcon class="h-12 w-12 text-white" />
          </div>
          <div class="absolute inset-0 w-24 h-24 gradient-secondary rounded-full opacity-20 blur-xl mx-auto"></div>
        </div>
        <h3 class="text-2xl font-bold text-slate-900 dark:text-white mb-4">No Analytics Data</h3>
        <p class="text-lg text-slate-600 dark:text-slate-400 mb-6">Start collecting data by adding the tracking script to your website.</p>
        <button
          @click="refreshData"
          class="btn-modern px-8 py-4 gradient-secondary text-white rounded-xl hover:shadow-glow-purple transition-all duration-300 text-base font-semibold hover-lift"
        >
          Refresh Data
        </button>
      </div>
    </main>

    <!-- Tracking Script Modal -->
    <Transition name="modal" appear>
      <div v-if="showTrackingScript && currentWebsite" class="fixed inset-0 bg-black/50 backdrop-blur-sm flex items-center justify-center p-4" style="z-index: 99999 !important;">
        <div class="glass dark:glass-dark rounded-2xl shadow-2xl max-w-4xl w-full border border-white/20 dark:border-white/10 overflow-hidden max-h-[95vh] overflow-y-auto">
          <!-- Modal Header -->
          <div class="px-6 lg:px-8 py-6 bg-gradient-to-r from-green-50/80 to-emerald-50/80 dark:from-slate-800/80 dark:to-slate-700/80 border-b border-slate-200/50 dark:border-slate-700/50">
            <div class="flex items-center justify-between">
              <div>
                <h3 class="text-2xl lg:text-3xl font-bold text-slate-900 dark:text-white mb-2">
                  Tracking Script for {{ currentWebsite.name }}
                </h3>
                <p class="text-slate-600 dark:text-slate-400">
                  Copy and install this script on your website to start collecting analytics.
                </p>
              </div>
              <button
                @click="showTrackingScript = false"
                class="p-2 text-slate-400 hover:text-slate-600 dark:hover:text-slate-300 rounded-lg hover:bg-slate-100 dark:hover:bg-slate-800 transition-all duration-200"
              >
                <XMarkIcon class="h-6 w-6" />
              </button>
            </div>
          </div>

          <!-- Modal Content -->
          <div class="p-6 lg:p-8">
            <TrackingScriptDisplay
              :tracking-id="currentWebsite.tracking_id"
              title=""
              description=""
              :show-view-analytics="false"
              close-button-text="Close"
              @close="showTrackingScript = false"
            />
          </div>
        </div>
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useWebsiteStore } from '../stores/website'
import { useAnalyticsStore } from '../stores/analytics'
import { useBillingStore } from '../stores/billing'

import LineChart from '../components/charts/LineChart.vue'
import BarChart from '../components/charts/BarChart.vue'
import DoughnutChart from '../components/charts/DoughnutChart.vue'
import TrackingScriptDisplay from '../components/TrackingScriptDisplay.vue'

import {
  ArrowLeftIcon,
  ArrowPathIcon,
  EyeIcon,
  UsersIcon,
  ClockIcon,
  ChartBarIcon,
  ExclamationTriangleIcon,
  CodeBracketIcon,
  XMarkIcon
} from '@heroicons/vue/24/outline'

const route = useRoute()
const router = useRouter()
const websiteStore = useWebsiteStore()
const analyticsStore = useAnalyticsStore()
const billingStore = useBillingStore()

const websiteId = computed(() => route.params.websiteId as string)
const showTrackingScript = ref(false)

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
