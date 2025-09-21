<template>
  <div class="min-h-screen bg-gradient-to-br from-blue-50 to-purple-50 dark:from-gray-900 dark:to-gray-800">
    <div class="container mx-auto px-4 py-16">
      <!-- Header -->
      <div class="text-center mb-12">
        <h1 class="text-4xl font-bold text-gray-900 dark:text-white mb-4">
          Complete Your Purchase
        </h1>
        <p class="text-xl text-gray-600 dark:text-gray-300">
          Secure checkout powered by Paddle
        </p>
      </div>

      <!-- Loading State -->
      <div v-if="loading" class="text-center">
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600 mx-auto mb-4"></div>
        <p class="text-gray-600 dark:text-gray-300">Loading checkout...</p>
      </div>

      <!-- Error State -->
      <div v-else-if="error" class="max-w-md mx-auto bg-white dark:bg-gray-800 rounded-lg shadow-lg p-8 text-center">
        <div class="w-16 h-16 bg-red-100 rounded-full flex items-center justify-center mx-auto mb-4">
          <ExclamationTriangleIcon class="w-8 h-8 text-red-600" />
        </div>
        <h2 class="text-2xl font-bold text-gray-900 dark:text-white mb-2">Checkout Error</h2>
        <p class="text-gray-600 dark:text-gray-300 mb-6">{{ error }}</p>
        <div class="space-y-3">
          <button 
            @click="goToPricing"
            class="w-full bg-blue-600 hover:bg-blue-700 text-white py-3 px-4 rounded-lg font-medium transition-colors"
          >
            Back to Pricing
          </button>
        </div>
      </div>

      <!-- Success Message -->
      <div v-else class="max-w-md mx-auto bg-white dark:bg-gray-800 rounded-lg shadow-lg p-8 text-center">
        <div class="w-16 h-16 bg-green-100 rounded-full flex items-center justify-center mx-auto mb-4">
          <svg class="w-8 h-8 text-green-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7"></path>
          </svg>
        </div>
        <h2 class="text-2xl font-bold text-gray-900 dark:text-white mb-2">Checkout Ready</h2>
        <p class="text-gray-600 dark:text-gray-300 mb-6">
          Your secure checkout will open automatically. If it doesn't appear, please check your popup blocker.
        </p>
        <button 
          @click="goToPricing"
          class="w-full bg-gray-100 hover:bg-gray-200 text-gray-700 py-3 px-4 rounded-lg font-medium transition-colors"
        >
          Back to Pricing
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useBillingStore } from '@/stores/billing'
import { ExclamationTriangleIcon } from '@heroicons/vue/24/outline'

const route = useRoute()
const router = useRouter()
const billingStore = useBillingStore()

const loading = ref(true)
const error = ref('')

const goToPricing = () => {
  router.push('/pricing')
}

// Initialize Paddle.js when component mounts
onMounted(async () => {
  try {
    // Wait for Paddle.js to load
    if (typeof window.Paddle === 'undefined') {
      // Load Paddle.js dynamically
      const script = document.createElement('script')
      script.src = 'https://cdn.paddle.com/paddle/v2/paddle.js'
      script.async = true
      
      script.onload = () => {
        initializePaddle()
      }
      
      script.onerror = () => {
        error.value = 'Failed to load Paddle checkout. Please try again.'
        loading.value = false
      }
      
      document.head.appendChild(script)
    } else {
      initializePaddle()
    }
  } catch (err) {
    console.error('Error loading checkout:', err)
    error.value = 'Failed to initialize checkout. Please try again.'
    loading.value = false
  }
})

const initializePaddle = async () => {
  try {
    // Get Paddle configuration
    await billingStore.fetchPaddleConfig()
    
    if (!billingStore.paddleConfig?.publishable_key) {
      throw new Error('Paddle configuration not available')
    }

    // Check for transaction ID in URL first
    const transactionId = route.query._ptxn as string
    
    if (!transactionId) {
      // No transaction ID, redirect to pricing
      console.log('No transaction ID found, redirecting to pricing')
      router.push('/pricing')
      return
    }

    console.log('Opening checkout for transaction:', transactionId)

    // Wait a bit for DOM to be ready
    await new Promise(resolve => setTimeout(resolve, 100))

    // Initialize Paddle with simpler settings
    window.Paddle.Initialize({
      token: billingStore.paddleConfig.publishable_key,
      checkout: {
        settings: {
          displayMode: "overlay",
          theme: "light",
          locale: "en"
        }
      }
    })

    // Paddle.js will automatically open checkout for the transaction
    // when _ptxn parameter is present in the URL
    
    loading.value = false
  } catch (err) {
    console.error('Error initializing Paddle:', err)
    error.value = 'Failed to initialize checkout. Please try again.'
    loading.value = false
  }
}

// Add Paddle types to window
declare global {
  interface Window {
    Paddle: any
  }
}
</script>

<style scoped>
.container {
  max-width: 1200px;
}
</style>
