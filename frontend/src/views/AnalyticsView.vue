<template>
  <div class="min-h-screen">
    <!-- Animated Background Elements -->
    <div class="absolute inset-0 overflow-hidden pointer-events-none">
      <div class="absolute -top-40 -right-40 w-96 h-96 gradient-secondary rounded-full opacity-10 blur-3xl animate-pulse"></div>
    </div>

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
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { useWebsiteStore } from '../stores/website'
import RealtimeStats from '../components/RealtimeStats.vue'
import AnalyticsDetailView from './AnalyticsDetailView.vue'
import { ArrowLeftIcon, GlobeAltIcon } from '@heroicons/vue/24/outline'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const websiteStore = useWebsiteStore()

const activeTab = ref('realtime')
const websiteId = computed(() => route.params.websiteId as string)

const currentWebsite = computed(() => {
  return websiteStore.websites.find(w => w.tracking_id === websiteId.value)
})

const handleLogout = () => {
  authStore.logout()
  router.push('/login')
}

onMounted(async () => {
  // Ensure websites are loaded
  if (websiteStore.websites.length === 0) {
    await websiteStore.fetchWebsites()
  }
})
</script>
