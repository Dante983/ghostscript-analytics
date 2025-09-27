<template>
  <div class="events-analytics">
    <!-- Header -->
    <div class="flex items-center justify-between mb-6">
      <div>
        <h2 class="text-2xl font-bold text-gray-900 dark:text-white">Custom Events</h2>
        <p class="text-gray-600 dark:text-gray-400 mt-1">Track user interactions and conversions</p>
      </div>
      <div class="flex items-center space-x-3">
        <select 
          v-model="selectedPeriod" 
          @change="fetchEventsData"
          class="px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-800 text-gray-900 dark:text-white focus:ring-2 focus:ring-blue-500"
        >
          <option value="7">Last 7 days</option>
          <option value="30">Last 30 days</option>
          <option value="90">Last 90 days</option>
        </select>
        <button
          @click="fetchEventsData"
          :disabled="loading"
          class="px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 disabled:opacity-50 flex items-center space-x-2"
        >
          <ArrowPathIcon class="w-4 h-4" :class="{ 'animate-spin': loading }" />
          <span>Refresh</span>
        </button>
      </div>
    </div>

    <!-- Pro Feature Gate -->
    <div v-if="!hasEventsFeature" class="bg-gradient-to-r from-blue-50 to-purple-50 dark:from-blue-900/20 dark:to-purple-900/20 border border-blue-200 dark:border-blue-800 rounded-xl p-6 mb-6">
      <div class="flex items-start space-x-4">
        <div class="flex-shrink-0">
          <div class="w-12 h-12 bg-gradient-to-r from-blue-500 to-purple-600 rounded-xl flex items-center justify-center">
            <ChartBarIcon class="w-6 h-6 text-white" />
          </div>
        </div>
        <div class="flex-1">
          <h3 class="text-lg font-semibold text-gray-900 dark:text-white mb-2">
            Unlock Custom Events Analytics
          </h3>
          <p class="text-gray-600 dark:text-gray-400 mb-4">
            Track button clicks, form submissions, purchases, and other custom interactions. 
            Get insights into user behavior and conversion funnels with Pro plan.
          </p>
          <div class="flex flex-wrap gap-3 mb-4">
            <div class="flex items-center space-x-2 text-sm text-gray-700 dark:text-gray-300">
              <CheckIcon class="w-4 h-4 text-green-500" />
              <span>Event tracking & analytics</span>
            </div>
            <div class="flex items-center space-x-2 text-sm text-gray-700 dark:text-gray-300">
              <CheckIcon class="w-4 h-4 text-green-500" />
              <span>Conversion funnel analysis</span>
            </div>
            <div class="flex items-center space-x-2 text-sm text-gray-700 dark:text-gray-300">
              <CheckIcon class="w-4 h-4 text-green-500" />
              <span>Custom event metadata</span>
            </div>
          </div>
          <button
            @click="$emit('upgrade-required')"
            class="inline-flex items-center px-4 py-2 bg-gradient-to-r from-blue-600 to-purple-600 text-white font-medium rounded-lg hover:from-blue-700 hover:to-purple-700 transition-all duration-200"
          >
            <span>Upgrade to Pro</span>
            <ArrowRightIcon class="w-4 h-4 ml-2" />
          </button>
        </div>
      </div>
    </div>

    <!-- Events Dashboard (Pro+ only) -->
    <div v-else>
      <!-- Loading State -->
      <div v-if="loading" class="flex items-center justify-center py-12">
        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
      </div>

      <!-- Error State -->
      <div v-else-if="error" class="bg-red-50 dark:bg-red-900/20 border border-red-200 dark:border-red-800 rounded-xl p-6">
        <div class="flex items-center space-x-3">
          <ExclamationTriangleIcon class="w-6 h-6 text-red-500" />
          <div>
            <h3 class="text-lg font-medium text-red-900 dark:text-red-100">Error Loading Events</h3>
            <p class="text-red-700 dark:text-red-300 mt-1">{{ error }}</p>
          </div>
        </div>
      </div>

      <!-- Events Data -->
      <div v-else-if="eventsData" class="space-y-6">
        <!-- Summary Stats -->
        <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
          <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
            <div class="flex items-center justify-between">
              <div>
                <p class="text-sm font-medium text-gray-600 dark:text-gray-400">Total Events</p>
                <p class="text-2xl font-bold text-gray-900 dark:text-white mt-1">
                  {{ formatNumber(eventsData.total_events) }}
                </p>
              </div>
              <div class="w-12 h-12 bg-blue-100 dark:bg-blue-900/30 rounded-xl flex items-center justify-center">
                <CursorArrowRaysIcon class="w-6 h-6 text-blue-600 dark:text-blue-400" />
              </div>
            </div>
          </div>

          <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
            <div class="flex items-center justify-between">
              <div>
                <p class="text-sm font-medium text-gray-600 dark:text-gray-400">Event Types</p>
                <p class="text-2xl font-bold text-gray-900 dark:text-white mt-1">
                  {{ eventsData.top_events?.length || 0 }}
                </p>
              </div>
              <div class="w-12 h-12 bg-green-100 dark:bg-green-900/30 rounded-xl flex items-center justify-center">
                <TagIcon class="w-6 h-6 text-green-600 dark:text-green-400" />
              </div>
            </div>
          </div>

          <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
            <div class="flex items-center justify-between">
              <div>
                <p class="text-sm font-medium text-gray-600 dark:text-gray-400">Avg. Daily Events</p>
                <p class="text-2xl font-bold text-gray-900 dark:text-white mt-1">
                  {{ Math.round((eventsData.total_events || 0) / selectedPeriod) }}
                </p>
              </div>
              <div class="w-12 h-12 bg-purple-100 dark:bg-purple-900/30 rounded-xl flex items-center justify-center">
                <CalendarDaysIcon class="w-6 h-6 text-purple-600 dark:text-purple-400" />
              </div>
            </div>
          </div>
        </div>

        <!-- Top Events -->
        <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
          <h3 class="text-lg font-semibold text-gray-900 dark:text-white mb-4">Top Events</h3>
          <div v-if="eventsData.top_events?.length" class="space-y-3">
            <div 
              v-for="(event, index) in eventsData.top_events" 
              :key="event.event_name"
              class="flex items-center justify-between p-3 bg-gray-50 dark:bg-gray-700/50 rounded-lg"
            >
              <div class="flex items-center space-x-3">
                <div class="w-8 h-8 bg-blue-100 dark:bg-blue-900/30 rounded-lg flex items-center justify-center text-sm font-medium text-blue-600 dark:text-blue-400">
                  {{ index + 1 }}
                </div>
                <div>
                  <p class="font-medium text-gray-900 dark:text-white">{{ event.event_name }}</p>
                  <p class="text-sm text-gray-500 dark:text-gray-400">Custom Event</p>
                </div>
              </div>
              <div class="text-right">
                <p class="font-semibold text-gray-900 dark:text-white">{{ formatNumber(event.count) }}</p>
                <p class="text-sm text-gray-500 dark:text-gray-400">triggers</p>
              </div>
            </div>
          </div>
          <div v-else class="text-center py-8">
            <CursorArrowRaysIcon class="w-12 h-12 text-gray-400 mx-auto mb-3" />
            <p class="text-gray-500 dark:text-gray-400">No events tracked yet</p>
            <p class="text-sm text-gray-400 dark:text-gray-500 mt-1">
              Start tracking custom events with gs.track('event_name')
            </p>
          </div>
        </div>

        <!-- Events Timeline Chart -->
        <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
          <h3 class="text-lg font-semibold text-gray-900 dark:text-white mb-4">Events Over Time</h3>
          <div v-if="chartData" class="h-64">
            <LineChart :data="chartData" :options="chartOptions" />
          </div>
          <div v-else class="h-64 flex items-center justify-center">
            <p class="text-gray-500 dark:text-gray-400">No timeline data available</p>
          </div>
        </div>
      </div>

      <!-- No Data State -->
      <div v-else class="text-center py-12">
        <CursorArrowRaysIcon class="w-16 h-16 text-gray-400 mx-auto mb-4" />
        <h3 class="text-lg font-medium text-gray-900 dark:text-white mb-2">No Events Data</h3>
        <p class="text-gray-500 dark:text-gray-400">
          Start tracking custom events to see analytics here
        </p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useBillingStore } from '@/stores/billing'
import axios from 'axios'
import { apiConfig } from '@/config/api'
import LineChart from './charts/LineChart.vue'

import {
  ArrowPathIcon,
  ArrowRightIcon,
  ChartBarIcon,
  CheckIcon,
  ExclamationTriangleIcon,
  CursorArrowRaysIcon,
  TagIcon,
  CalendarDaysIcon
} from '@heroicons/vue/24/outline'

interface EventsData {
  website_id: string
  total_events: number
  top_events: Array<{
    event_name: string
    count: number
  }>
  timeline: Array<{
    date: string
    count: number
  }>
  last_updated: string
}

const props = defineProps<{
  websiteId: string
}>()

const emit = defineEmits<{
  'upgrade-required': []
}>()

const billingStore = useBillingStore()

const loading = ref(false)
const error = ref<string | null>(null)
const eventsData = ref<EventsData | null>(null)
const selectedPeriod = ref(30)

const hasEventsFeature = computed(() => billingStore.hasEventsFeature)

const chartData = computed(() => {
  if (!eventsData.value?.timeline?.length) return null

  return {
    labels: eventsData.value.timeline.map(point => {
      const date = new Date(point.date)
      return date.toLocaleDateString('en-US', { month: 'short', day: 'numeric' })
    }),
    datasets: [
      {
        label: 'Events',
        data: eventsData.value.timeline.map(point => point.count),
        borderColor: '#3b82f6',
        backgroundColor: 'rgba(59, 130, 246, 0.1)',
        fill: true,
        tension: 0.4
      }
    ]
  }
})

const chartOptions = {
  responsive: true,
  maintainAspectRatio: false,
  plugins: {
    legend: {
      display: false
    }
  },
  scales: {
    y: {
      beginAtZero: true,
      grid: {
        color: 'rgba(0, 0, 0, 0.1)'
      }
    },
    x: {
      grid: {
        display: false
      }
    }
  }
}

const fetchEventsData = async () => {
  if (!hasEventsFeature.value) return

  loading.value = true
  error.value = null

  try {
    const response = await axios.get(
      `${apiConfig.baseURL}${apiConfig.version}/analytics/${props.websiteId}/events?days=${selectedPeriod.value}`
    )
    eventsData.value = response.data.events_stats
  } catch (err: any) {
    if (err.response?.status === 403) {
      error.value = 'Events analytics requires Pro plan or higher'
    } else {
      error.value = err.response?.data?.error || 'Failed to load events data'
    }
  } finally {
    loading.value = false
  }
}

const formatNumber = (num: number) => {
  return new Intl.NumberFormat('en-US').format(num)
}

// Watch for feature access changes
watch(hasEventsFeature, (hasFeature) => {
  if (hasFeature) {
    fetchEventsData()
  }
})

onMounted(() => {
  if (hasEventsFeature.value) {
    fetchEventsData()
  }
})
</script>

<style scoped>
.events-analytics {
  @apply space-y-6;
}
</style>
