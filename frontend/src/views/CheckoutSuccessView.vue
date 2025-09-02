<template>
  <div class="min-h-screen bg-gradient-to-br from-green-50 to-blue-50 flex items-center justify-center">
    <div class="max-w-md w-full mx-4">
      <!-- Loading State -->
      <div v-if="loading" class="bg-white rounded-2xl p-8 shadow-lg text-center">
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-green-600 mx-auto mb-4"></div>
        <h2 class="text-xl font-semibold text-gray-900 mb-2">Processing your payment...</h2>
        <p class="text-gray-600">Please wait while we confirm your subscription.</p>
      </div>

      <!-- Success State -->
      <div v-else-if="success" class="bg-white rounded-2xl p-8 shadow-lg text-center">
        <div class="w-16 h-16 bg-green-100 rounded-full flex items-center justify-center mx-auto mb-4">
          <CheckIcon class="w-8 h-8 text-green-600" />
        </div>
        <h2 class="text-2xl font-bold text-gray-900 mb-2">Payment Successful!</h2>
        <p class="text-gray-600 mb-6">
          Welcome to your new subscription plan. Your account has been upgraded successfully.
        </p>
        
        <!-- Subscription Details -->
        <div v-if="billingStore.subscription" class="bg-gray-50 rounded-lg p-4 mb-6 text-left">
          <h3 class="font-semibold text-gray-900 mb-2">Subscription Details</h3>
          <div class="space-y-1 text-sm text-gray-600">
            <div class="flex justify-between">
              <span>Plan:</span>
              <span class="font-medium">{{ billingStore.subscription.plan.name }}</span>
            </div>
            <div class="flex justify-between">
              <span>Price:</span>
              <span class="font-medium">{{ billingStore.formatPrice(billingStore.subscription.plan.price) }}/{{ billingStore.subscription.plan.billing_interval }}</span>
            </div>
            <div class="flex justify-between">
              <span>Websites:</span>
              <span class="font-medium">{{ billingStore.subscription.plan.max_websites }}</span>
            </div>
            <div class="flex justify-between">
              <span>Page Views:</span>
              <span class="font-medium">{{ billingStore.formatNumber(billingStore.subscription.plan.max_page_views) }}/month</span>
            </div>
          </div>
        </div>

        <!-- Action Buttons -->
        <div class="space-y-3">
          <button 
            @click="goToDashboard"
            class="w-full bg-blue-600 hover:bg-blue-700 text-white py-3 px-4 rounded-lg font-medium transition-colors"
          >
            Go to Dashboard
          </button>
          <button 
            @click="goToPricing"
            class="w-full bg-gray-100 hover:bg-gray-200 text-gray-700 py-3 px-4 rounded-lg font-medium transition-colors"
          >
            View Pricing Plans
          </button>
        </div>
      </div>

      <!-- Error State -->
      <div v-else class="bg-white rounded-2xl p-8 shadow-lg text-center">
        <div class="w-16 h-16 bg-red-100 rounded-full flex items-center justify-center mx-auto mb-4">
          <ExclamationTriangleIcon class="w-8 h-8 text-red-600" />
        </div>
        <h2 class="text-2xl font-bold text-gray-900 mb-2">Payment Failed</h2>
        <p class="text-gray-600 mb-6">
          {{ error || 'There was an issue processing your payment. Please try again.' }}
        </p>
        
        <!-- Action Buttons -->
        <div class="space-y-3">
          <button 
            @click="goToPricing"
            class="w-full bg-blue-600 hover:bg-blue-700 text-white py-3 px-4 rounded-lg font-medium transition-colors"
          >
            Try Again
          </button>
          <button 
            @click="goToDashboard"
            class="w-full bg-gray-100 hover:bg-gray-200 text-gray-700 py-3 px-4 rounded-lg font-medium transition-colors"
          >
            Go to Dashboard
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useBillingStore } from '@/stores/billing'
import { CheckIcon, ExclamationTriangleIcon } from '@heroicons/vue/24/outline'

const route = useRoute()
const router = useRouter()
const billingStore = useBillingStore()

const loading = ref(true)
const success = ref(false)
const error = ref('')

const goToDashboard = () => {
  router.push('/dashboard')
}

const goToPricing = () => {
  router.push('/pricing')
}

onMounted(async () => {
  // Paddle redirects with _ptxn (transaction ID) parameter, not session_id
  const transactionId = route.query._ptxn as string
  
  if (!transactionId) {
    error.value = 'Missing transaction ID'
    loading.value = false
    return
  }

  try {
    // Process the successful checkout
    await billingStore.handleCheckoutSuccess(transactionId)
    success.value = true
  } catch (err: any) {
    error.value = err.response?.data?.error || 'Failed to process checkout'
    console.error('Checkout success error:', err)
  } finally {
    loading.value = false
  }
})
</script>
