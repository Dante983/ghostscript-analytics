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
                {{ currentWebsite?.name || 'Analytics' }}
              </h1>
              <p class="text-sm text-gray-500">{{ currentWebsite?.domain }}</p>
            </div>
          </div>
          
          <div class="flex items-center space-x-4">
            <span class="text-sm text-gray-700">{{ authStore.userName }}</span>
            <button
              @click="handleLogout"
              class="bg-red-600 text-white px-4 py-2 rounded-lg hover:bg-red-700 transition-colors text-sm font-medium"
            >
              Logout
            </button>
          </div>
        </div>
      </div>
    </header>

    <!-- Main Content -->
    <main class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <!-- Real-time Stats Component -->
      <div v-if="currentWebsite">
        <RealtimeStats :websiteId="currentWebsite.tracking_id" />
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
import { computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { useWebsiteStore } from '../stores/website'
import RealtimeStats from '../components/RealtimeStats.vue'
import { ArrowLeftIcon, GlobeAltIcon } from '@heroicons/vue/24/outline'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const websiteStore = useWebsiteStore()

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
