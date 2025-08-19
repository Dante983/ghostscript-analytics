<script setup lang="ts">
import { useRouter } from 'vue-router'
import RealtimeStats from '@/components/RealtimeStats.vue'
import UsageWarnings from '@/components/UsageWarnings.vue'

const router = useRouter()

// Demo website ID - in a real app this would come from user's websites
const demoWebsiteId = 'demo-website-123'

const handleUpgradePlan = () => {
  router.push('/pricing')
}
</script>

<template>
  <div class="space-y-6">
    <!-- Usage Warnings -->
    <UsageWarnings 
      :show-upgrade-prompt="true" 
      @upgrade-plan="handleUpgradePlan" 
    />
    
    <!-- Welcome Section -->
    <div class="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
      <div class="text-center">
        <h2 class="text-3xl font-bold text-gray-900 mb-4">
          Welcome to Ghostscript Analytics
        </h2>
        <p class="text-lg text-gray-600 mb-8 max-w-2xl mx-auto">
          Modern analytics platform built with Vue 3, TailwindCSS, and powered by Go backend with ClickHouse.
        </p>
        
        <!-- Status Cards -->
        <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mt-8">
          <div class="bg-gradient-to-r from-blue-500 to-blue-600 rounded-lg p-6 text-white">
            <h3 class="text-lg font-semibold mb-2">Phase Progress</h3>
            <p class="text-3xl font-bold">5/10</p>
            <p class="text-blue-100 text-sm">Current: Real-time WebSocket</p>
          </div>
          
          <div class="bg-gradient-to-r from-green-500 to-green-600 rounded-lg p-6 text-white">
            <h3 class="text-lg font-semibold mb-2">TailwindCSS</h3>
            <p class="text-2xl font-bold">✓ Ready</p>
            <p class="text-green-100 text-sm">v4 Configured</p>
          </div>
          
          <div class="bg-gradient-to-r from-purple-500 to-purple-600 rounded-lg p-6 text-white">
            <h3 class="text-lg font-semibold mb-2">WebSocket</h3>
            <p class="text-2xl font-bold">✓ Live</p>
            <p class="text-purple-100 text-sm">Real-time Data</p>
          </div>
        </div>
      </div>
    </div>

    <!-- Real-time Analytics Demo -->
    <RealtimeStats :websiteId="demoWebsiteId" />

    <!-- Next Steps -->
    <div class="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
      <h3 class="text-xl font-semibold text-gray-900 mb-4">Next Development Steps</h3>
      <div class="space-y-3">
        <div class="flex items-center text-sm">
          <div class="w-2 h-2 bg-green-500 rounded-full mr-3"></div>
          <span class="text-gray-700">✓ Phase 5: Implement WebSocket real-time features</span>
        </div>
        <div class="flex items-center text-sm">
          <div class="w-2 h-2 bg-blue-500 rounded-full mr-3"></div>
          <span class="text-gray-700">Phase 6: Add authentication & user management</span>
        </div>
        <div class="flex items-center text-sm">
          <div class="w-2 h-2 bg-gray-300 rounded-full mr-3"></div>
          <span class="text-gray-700">Phase 7: Create analytics tracking script</span>
        </div>
      </div>
    </div>
  </div>
</template>
