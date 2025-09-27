<template>
  <div class="min-h-screen">
    <!-- Animated Background Elements -->
    <div class="absolute inset-0 overflow-hidden pointer-events-none">
      <div class="absolute -top-40 -right-40 w-96 h-96 gradient-secondary rounded-full opacity-10 blur-3xl animate-pulse"></div>
    </div>

    <!-- Header -->
    <header v-if="currentWebsite" class="relative z-10 glass dark:glass-dark shadow-large border-b border-white/20 dark:border-white/10">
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
                {{ currentWebsite.name }}
              </h1>
              <p class="text-slate-600 dark:text-slate-400">{{ currentWebsite.domain }}</p>
            </div>
          </div>
          
          <!-- Header Actions -->
          <div class="flex items-center space-x-4">
            <button
              @click="showTrackingScript = true"
              class="btn-modern px-4 py-3 bg-green-500 hover:bg-green-600 text-white rounded-xl hover:shadow-glow-green transition-all duration-300 text-sm font-semibold hover-lift flex items-center space-x-2"
            >
              <CodeBracketIcon class="h-5 w-5" />
              <span>Get Script</span>
            </button>
          </div>
        </div>
      </div>
    </header>

    <!-- Main Content -->
    <main class="relative z-10 space-y-6 sm:space-y-8 max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-6 sm:py-8">
      <!-- Navigation Tabs -->
      <div v-if="currentWebsite" class="glass dark:glass-dark rounded-2xl p-4 sm:p-6 shadow-large fade-in-up">
        <nav class="flex flex-col sm:flex-row space-y-2 sm:space-y-0 sm:space-x-8">
          <button
            @click="activeTab = 'realtime'"
            :class="[
              'py-3 px-4 sm:px-6 rounded-xl font-medium text-sm transition-all duration-300 hover-lift text-center',
              activeTab === 'realtime'
                ? 'gradient-primary text-white shadow-glow'
                : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white hover:bg-slate-100 dark:hover:bg-slate-800'
            ]"
          >
            Real-time Analytics
          </button>
          <button
            @click="activeTab = 'dashboard'"
            :class="[
              'py-3 px-4 sm:px-6 rounded-xl font-medium text-sm transition-all duration-300 hover-lift text-center',
              activeTab === 'dashboard'
                ? 'gradient-secondary text-white shadow-glow-purple'
                : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white hover:bg-slate-100 dark:hover:bg-slate-800'
            ]"
          >
            Dashboard
          </button>
          <button
            @click="activeTab = 'events'"
            :class="[
              'py-3 px-4 sm:px-6 rounded-xl font-medium text-sm transition-all duration-300 hover-lift text-center relative',
              activeTab === 'events'
                ? 'gradient-accent text-white shadow-glow-green'
                : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white hover:bg-slate-100 dark:hover:bg-slate-800'
            ]"
          >
            <span>Events</span>
            <span v-if="!billingStore.hasEventsFeature" class="absolute -top-1 -right-1 w-3 h-3 bg-yellow-400 rounded-full border-2 border-white dark:border-gray-900"></span>
          </button>
        </nav>
      </div>

      <!-- Tab Content -->
      <div v-if="currentWebsite">
        <!-- Real-time Tab -->
        <div v-if="activeTab === 'realtime'" class="fade-in-up">
          <RealtimeStats :websiteId="currentWebsite.tracking_id" />
        </div>

        <!-- Dashboard Tab -->
        <div v-if="activeTab === 'dashboard'" class="fade-in-up">
          <AnalyticsDetailView />
        </div>

        <!-- Events Tab -->
        <div v-if="activeTab === 'events'" class="fade-in-up">
          <EventsAnalytics 
            :websiteId="currentWebsite.tracking_id" 
            @upgrade-required="handleUpgradeRequired"
          />
        </div>
      </div>

      <!-- Not Found State -->
      <div v-else class="glass dark:glass-dark rounded-2xl p-8 sm:p-16 text-center shadow-large fade-in-up">
        <div class="relative mb-6 sm:mb-8">
          <div class="w-20 h-20 sm:w-24 sm:h-24 gradient-primary rounded-full flex items-center justify-center mx-auto mb-4 sm:mb-6 animate-pulse">
            <GlobeAltIcon class="h-10 w-10 sm:h-12 sm:w-12 text-white" />
          </div>
          <div class="absolute inset-0 w-20 h-20 sm:w-24 sm:h-24 gradient-primary rounded-full opacity-20 blur-xl mx-auto"></div>
        </div>
        <h3 class="text-xl sm:text-2xl font-bold text-slate-900 dark:text-white mb-3 sm:mb-4">Website not found</h3>
        <p class="text-base sm:text-lg text-slate-600 dark:text-slate-400 mb-6 sm:mb-8 max-w-md mx-auto px-4">
          The website you're looking for doesn't exist or you don't have access to it.
        </p>
        <button
          @click="$router.push('/dashboard')"
          class="btn-modern w-full sm:w-auto px-6 sm:px-8 py-3 sm:py-4 gradient-primary text-white rounded-xl hover:shadow-glow transition-all duration-300 text-sm sm:text-base font-semibold hover-lift"
        >
          Back to Dashboard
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
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { useWebsiteStore } from '../stores/website'
import { useBillingStore } from '../stores/billing'
import RealtimeStats from '../components/RealtimeStats.vue'
import AnalyticsDetailView from './AnalyticsDetailView.vue'
import EventsAnalytics from '../components/EventsAnalytics.vue'
import TrackingScriptDisplay from '../components/TrackingScriptDisplay.vue'
import { ArrowLeftIcon, GlobeAltIcon, CodeBracketIcon, XMarkIcon } from '@heroicons/vue/24/outline'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const websiteStore = useWebsiteStore()
const billingStore = useBillingStore()

const activeTab = ref('realtime')
const showTrackingScript = ref(false)
const websiteId = computed(() => route.params.websiteId as string)

const currentWebsite = computed(() => {
  return websiteStore.websites.find(w => w.tracking_id === websiteId.value)
})

const handleLogout = () => {
  authStore.logout()
  router.push('/login')
}

const handleUpgradeRequired = () => {
  router.push('/pricing')
}

onMounted(async () => {
  // Ensure websites are loaded
  if (websiteStore.websites.length === 0) {
    await websiteStore.fetchWebsites()
  }
})
</script>
