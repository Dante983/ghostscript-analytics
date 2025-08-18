<template>
  <div class="min-h-screen bg-gray-50">

    <!-- Main Content -->
    <main class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <!-- Navigation Tabs -->
      <div v-if="currentWebsite" class="mb-6">
        <nav class="flex space-x-8">
          <button
            @click="activeTab = 'realtime'"
            :class="[
              'py-2 px-1 border-b-2 font-medium text-sm',
              activeTab === 'realtime'
                ? 'border-blue-500 text-blue-600'
                : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
            ]"
          >
            Real-time
          </button>
          <button
            @click="activeTab = 'dashboard'"
            :class="[
              'py-2 px-1 border-b-2 font-medium text-sm',
              activeTab === 'dashboard'
                ? 'border-blue-500 text-blue-600'
                : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
            ]"
          >
            Dashboard
          </button>
        </nav>
      </div>

      <!-- Tab Content -->
      <div v-if="currentWebsite">
        <!-- Real-time Tab -->
        <div v-if="activeTab === 'realtime'">
          <RealtimeStats :websiteId="currentWebsite.tracking_id" />
        </div>

        <!-- Dashboard Tab -->
        <div v-if="activeTab === 'dashboard'">
          <AnalyticsDetailView />
        </div>
      </div>

      <!-- Not Found State -->
      <div v-else class="text-center py-12">
        <GlobeAltIcon class="h-12 w-12 text-gray-400 mx-auto mb-4" />
        <h3 class="text-lg font-medium text-gray-900 mb-2">Website not found</h3>
        <p class="text-gray-600 mb-4">The website you're looking for doesn't exist or you don't have access to it.</p>
        <button
          @click="$router.push('/dashboard')"
          class="bg-blue-600 text-white px-4 py-2 rounded-lg hover:bg-blue-700 transition-colors"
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
