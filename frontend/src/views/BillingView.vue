<template>
  <div class="min-h-screen bg-gray-50 py-8">
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
      <!-- Header -->
      <div class="mb-8">
        <h1 class="text-3xl font-bold text-gray-900">Billing & Subscription</h1>
        <p class="mt-1 text-sm text-gray-600">
          Manage your subscription, view usage, and access billing information
        </p>
      </div>

      <!-- Loading State -->
      <div v-if="loading" class="text-center py-12">
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600 mx-auto"></div>
        <p class="mt-4 text-gray-600">Loading billing information...</p>
      </div>

      <!-- Error State -->
      <div v-else-if="billingStore.error" class="bg-red-50 border border-red-200 rounded-lg p-4 mb-8">
        <div class="flex">
          <ExclamationTriangleIcon class="h-5 w-5 text-red-400" />
          <div class="ml-3">
            <h3 class="text-sm font-medium text-red-800">Error loading billing information</h3>
            <p class="mt-1 text-sm text-red-700">{{ billingStore.error }}</p>
            <button 
              @click="loadBillingData"
              class="mt-2 bg-red-100 hover:bg-red-200 text-red-800 px-3 py-1 rounded text-sm font-medium transition-colors"
            >
              Try Again
            </button>
          </div>
        </div>
      </div>

      <!-- Main Dashboard -->
      <div v-else class="space-y-8">
        <!-- Current Subscription Card -->
        <div class="bg-white rounded-xl shadow-lg p-6">
          <div class="flex items-center justify-between mb-6">
            <h2 class="text-xl font-semibold text-gray-900">Current Subscription</h2>
            <span
              :class="[
                'px-3 py-1 rounded-full text-sm font-medium',
                subscriptionStatusClass
              ]"
            >
              {{ subscriptionStatusText }}
            </span>
          </div>

          <div v-if="billingStore.currentPlan" class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
            <!-- Plan Info -->
            <div>
              <h3 class="text-lg font-semibold text-gray-900">{{ billingStore.currentPlan.name }}</h3>
              <p class="text-gray-600 text-sm">{{ billingStore.currentPlan.description }}</p>
              <div class="mt-2">
                <span class="text-2xl font-bold text-gray-900">
                  {{ billingStore.formatPrice(billingStore.currentPlan.price) }}
                </span>
                <span class="text-gray-600 text-sm">
                  /{{ billingStore.currentPlan.billing_interval }}
                </span>
              </div>
            </div>

            <!-- Plan Features -->
            <div>
              <h4 class="font-medium text-gray-900 mb-2">Plan Limits</h4>
              <ul class="space-y-1 text-sm text-gray-600">
                <li class="flex items-center">
                  <ChartBarIcon class="h-4 w-4 mr-2 text-blue-500" />
                  {{ billingStore.formatNumber(billingStore.currentPlan.max_page_views) }} page views
                </li>
                <li class="flex items-center">
                  <GlobeAltIcon class="h-4 w-4 mr-2 text-blue-500" />
                  {{ billingStore.currentPlan.max_websites }} websites
                </li>
                <li class="flex items-center">
                  <UsersIcon class="h-4 w-4 mr-2 text-blue-500" />
                  {{ billingStore.currentPlan.max_users }} team members
                </li>
                <li class="flex items-center">
                  <ClockIcon class="h-4 w-4 mr-2 text-blue-500" />
                  {{ billingStore.currentPlan.data_retention }} months retention
                </li>
              </ul>
            </div>

            <!-- Billing Info -->
            <div v-if="billingStore.subscription">
              <h4 class="font-medium text-gray-900 mb-2">Billing Period</h4>
              <div class="space-y-1 text-sm text-gray-600">
                <p>
                  <span class="font-medium">Started:</span>
                  {{ formatDate(billingStore.subscription.current_period_start) }}
                </p>
                <p>
                  <span class="font-medium">{{ billingStore.isFreePlan ? 'Active since' : 'Renews' }}:</span>
                  {{ formatDate(billingStore.subscription.current_period_end) }}
                </p>
                <p v-if="!billingStore.isFreePlan" class="text-green-600 font-medium">
                  Auto-renewal enabled
                </p>
              </div>
            </div>

            <!-- Actions -->
            <div class="flex flex-col space-y-2">
              <button
                v-if="billingStore.canUpgrade && !billingStore.isFreePlan"
                @click="redirectToPricing"
                class="bg-blue-600 text-white px-4 py-2 rounded-lg hover:bg-blue-700 transition-colors text-sm font-medium"
              >
                Upgrade Plan
              </button>
              <button
                v-if="!billingStore.isFreePlan"
                @click="openBillingPortal"
                :disabled="loading"
                class="bg-gray-600 text-white px-4 py-2 rounded-lg hover:bg-gray-700 transition-colors text-sm font-medium disabled:opacity-50"
              >
                Manage Billing
              </button>
              <button
                v-if="!billingStore.isFreePlan && billingStore.subscription?.status === 'active'"
                @click="showCancelModal = true"
                class="bg-red-600 text-white px-4 py-2 rounded-lg hover:bg-red-700 transition-colors text-sm font-medium"
              >
                Cancel Subscription
              </button>
              <button
                v-if="billingStore.isFreePlan"
                @click="redirectToPricing"
                class="bg-blue-600 text-white px-4 py-2 rounded-lg hover:bg-blue-700 transition-colors text-sm font-medium"
              >
                Upgrade Now
              </button>
            </div>
          </div>

          <!-- No Subscription State -->
          <div v-else class="text-center py-8">
            <CreditCardIcon class="h-12 w-12 text-gray-400 mx-auto mb-4" />
            <h3 class="text-lg font-medium text-gray-900 mb-2">No Active Subscription</h3>
            <p class="text-gray-600 mb-4">Get started with a plan that fits your needs</p>
            <button
              @click="redirectToPricing"
              class="bg-blue-600 text-white px-6 py-2 rounded-lg hover:bg-blue-700 transition-colors font-medium"
            >
              View Plans
            </button>
          </div>
        </div>

        <!-- Usage Statistics -->
        <div v-if="billingStore.usageLimits" class="bg-white rounded-xl shadow-lg p-6">
          <h2 class="text-xl font-semibold text-gray-900 mb-6">Current Usage</h2>
          
          <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
            <!-- Page Views Usage -->
            <div>
              <div class="flex items-center justify-between mb-2">
                <h3 class="text-lg font-medium text-gray-900">Page Views</h3>
                <span class="text-sm text-gray-600">
                  {{ billingStore.formatNumber(billingStore.usageLimits.current_page_views) }} / 
                  {{ billingStore.formatNumber(billingStore.usageLimits.max_page_views) }}
                </span>
              </div>
              <div class="w-full bg-gray-200 rounded-full h-3">
                <div
                  :class="[
                    'h-3 rounded-full transition-all duration-300',
                    billingStore.isOverLimit ? 'bg-red-500' : 
                    billingStore.isNearLimit ? 'bg-yellow-500' : 'bg-blue-500'
                  ]"
                  :style="{ width: Math.min(billingStore.usagePercentage, 100) + '%' }"
                ></div>
              </div>
              <div class="flex justify-between text-sm mt-2">
                <span :class="billingStore.isOverLimit ? 'text-red-600' : 'text-gray-600'">
                  {{ billingStore.usagePercentage }}% used
                </span>
                <span v-if="billingStore.isOverLimit" class="text-red-600 font-medium">
                  Over limit!
                </span>
                <span v-else-if="billingStore.isNearLimit" class="text-yellow-600 font-medium">
                  Near limit
                </span>
                <span v-else class="text-green-600">
                  Good
                </span>
              </div>
            </div>

            <!-- Websites Usage -->
            <div>
              <div class="flex items-center justify-between mb-2">
                <h3 class="text-lg font-medium text-gray-900">Websites</h3>
                <span class="text-sm text-gray-600">
                  {{ billingStore.usageLimits.current_websites }} / 
                  {{ billingStore.usageLimits.max_websites }}
                </span>
              </div>
              <div class="w-full bg-gray-200 rounded-full h-3">
                <div
                  class="h-3 rounded-full bg-blue-500 transition-all duration-300"
                  :style="{ width: Math.min(billingStore.websiteUsagePercentage, 100) + '%' }"
                ></div>
              </div>
              <div class="flex justify-between text-sm mt-2">
                <span class="text-gray-600">{{ billingStore.websiteUsagePercentage }}% used</span>
                <span v-if="billingStore.usageLimits.can_add_website" class="text-green-600">
                  Can add more
                </span>
                <span v-else class="text-yellow-600">
                  Limit reached
                </span>
              </div>
            </div>
          </div>

          <!-- Usage Alerts -->
          <div v-if="billingStore.isOverLimit || billingStore.isNearLimit" class="mt-6 p-4 rounded-lg border">
            <div v-if="billingStore.isOverLimit" class="flex items-center text-red-700 bg-red-50 border-red-200">
              <ExclamationTriangleIcon class="h-5 w-5 mr-2" />
              <div>
                <p class="font-medium">Page view limit exceeded</p>
                <p class="text-sm">Upgrade your plan to continue tracking analytics</p>
              </div>
            </div>
            <div v-else-if="billingStore.isNearLimit" class="flex items-center text-yellow-700 bg-yellow-50 border-yellow-200">
              <ExclamationTriangleIcon class="h-5 w-5 mr-2" />
              <div>
                <p class="font-medium">Approaching page view limit</p>
                <p class="text-sm">Consider upgrading to avoid service interruption</p>
              </div>
            </div>
          </div>
        </div>

        <!-- Usage History -->
        <div v-if="billingStore.usageHistory.length > 0" class="bg-white rounded-xl shadow-lg p-6">
          <h2 class="text-xl font-semibold text-gray-900 mb-6">Usage History</h2>
          
          <div class="overflow-x-auto">
            <table class="min-w-full divide-y divide-gray-200">
              <thead class="bg-gray-50">
                <tr>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    Month
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    Website
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    Page Views
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    Unique Visitors
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    Events
                  </th>
                </tr>
              </thead>
              <tbody class="bg-white divide-y divide-gray-200">
                <tr v-for="history in billingStore.usageHistory.slice(0, 10)" :key="`${history.year}-${history.month}-${history.website_id}`">
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                    {{ formatMonth(history.year, history.month) }}
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                    {{ history.website.name }}
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                    {{ billingStore.formatNumber(history.page_views) }}
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                    {{ billingStore.formatNumber(history.unique_visitors) }}
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                    {{ billingStore.formatNumber(history.events) }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <!-- Available Plans -->
        <div class="bg-white rounded-xl shadow-lg p-6">
          <div class="flex items-center justify-between mb-6">
            <h2 class="text-xl font-semibold text-gray-900">Available Plans</h2>
            <button
              @click="redirectToPricing"
              class="text-blue-600 hover:text-blue-700 text-sm font-medium"
            >
              View all plans →
            </button>
          </div>

          <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
            <div
              v-for="plan in billingStore.plans"
              :key="plan.id"
              :class="[
                'p-4 rounded-lg border-2 transition-all',
                isCurrentPlan(plan.plan_type) 
                  ? 'border-green-500 bg-green-50' 
                  : 'border-gray-200 hover:border-blue-300'
              ]"
            >
              <div class="flex items-center justify-between mb-2">
                <h3 class="font-semibold text-gray-900">{{ plan.name }}</h3>
                <span v-if="isCurrentPlan(plan.plan_type)" class="text-xs bg-green-100 text-green-800 px-2 py-1 rounded-full">
                  Current
                </span>
              </div>
              <p class="text-gray-600 text-sm mb-3">{{ plan.description }}</p>
              <div class="mb-3">
                <span class="text-xl font-bold text-gray-900">
                  {{ billingStore.formatPrice(plan.price) }}
                </span>
                <span class="text-gray-600 text-sm">/{{ plan.billing_interval }}</span>
              </div>
              <ul class="space-y-1 text-xs text-gray-600 mb-4">
                <li>{{ billingStore.formatNumber(plan.max_page_views) }} page views</li>
                <li>{{ plan.max_websites }} websites</li>
                <li>{{ plan.max_users }} team members</li>
              </ul>
              <button
                v-if="!isCurrentPlan(plan.plan_type)"
                @click="handlePlanChange(plan)"
                :disabled="loading"
                class="w-full bg-blue-600 text-white px-3 py-2 rounded text-sm hover:bg-blue-700 transition-colors disabled:opacity-50"
              >
                {{ plan.price === 0 ? 'Downgrade' : 'Upgrade' }}
              </button>
              <div v-else class="w-full bg-green-100 text-green-800 px-3 py-2 rounded text-sm text-center font-medium">
                Active Plan
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Cancellation Confirmation Modal -->
    <div v-if="showCancelModal" class="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center p-4 z-50">
      <div class="bg-white rounded-lg shadow-xl max-w-md w-full p-6">
        <div class="flex items-center mb-4">
          <div class="w-12 h-12 bg-red-100 rounded-full flex items-center justify-center mr-4">
            <ExclamationTriangleIcon class="w-6 h-6 text-red-600" />
          </div>
          <div>
            <h3 class="text-lg font-semibold text-gray-900">Cancel Subscription</h3>
            <p class="text-sm text-gray-600">This action cannot be undone</p>
          </div>
        </div>
        
        <div class="mb-6">
          <p class="text-gray-700 mb-4">
            Are you sure you want to cancel your <strong>{{ billingStore.currentPlan?.name }}</strong> subscription?
          </p>
          
          <div class="bg-yellow-50 border border-yellow-200 rounded-lg p-4 mb-4">
            <h4 class="font-medium text-yellow-800 mb-2">What happens when you cancel:</h4>
            <ul class="text-sm text-yellow-700 space-y-1">
              <li>• Your subscription will remain active until the end of your billing period</li>
              <li>• You'll be automatically downgraded to the Free plan</li>
              <li>• Your data will be retained according to the Free plan limits</li>
              <li>• You can resubscribe at any time</li>
            </ul>
          </div>
        </div>

        <div class="flex space-x-3">
          <button
            @click="showCancelModal = false"
            class="flex-1 bg-gray-100 text-gray-700 px-4 py-2 rounded-lg hover:bg-gray-200 transition-colors font-medium"
          >
            Keep Subscription
          </button>
          <button
            @click="confirmCancellation"
            :disabled="loading"
            class="flex-1 bg-red-600 text-white px-4 py-2 rounded-lg hover:bg-red-700 transition-colors font-medium disabled:opacity-50"
          >
            {{ loading ? 'Canceling...' : 'Cancel Subscription' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useBillingStore } from '@/stores/billing'
import { useAuthStore } from '@/stores/auth'
import {
  ExclamationTriangleIcon,
  ChartBarIcon,
  GlobeAltIcon,
  UsersIcon,
  ClockIcon,
  CreditCardIcon
} from '@heroicons/vue/24/outline'

const router = useRouter()
const billingStore = useBillingStore()
const authStore = useAuthStore()

const loading = ref(false)
const showCancelModal = ref(false)

// Computed properties
const subscriptionStatusClass = computed(() => {
  if (!billingStore.subscription) return 'bg-gray-100 text-gray-800'
  
  const status = billingStore.subscription.status
  switch (status) {
    case 'active':
      return 'bg-green-100 text-green-800'
    case 'canceled':
      return 'bg-red-100 text-red-800'
    case 'past_due':
      return 'bg-yellow-100 text-yellow-800'
    default:
      return 'bg-gray-100 text-gray-800'
  }
})

const subscriptionStatusText = computed(() => {
  if (!billingStore.subscription) return 'No Subscription'
  
  const status = billingStore.subscription.status
  switch (status) {
    case 'active':
      return 'Active'
    case 'canceled':
      return 'Canceled'
    case 'past_due':
      return 'Past Due'
    default:
      return status.charAt(0).toUpperCase() + status.slice(1)
  }
})

// Methods
const isCurrentPlan = (planType: string) => {
  return billingStore.currentPlan?.plan_type === planType
}

const formatDate = (dateString: string) => {
  return new Date(dateString).toLocaleDateString('en-US', {
    year: 'numeric',
    month: 'long',
    day: 'numeric'
  })
}

const formatMonth = (year: number, month: number) => {
  const date = new Date(year, month - 1)
  return date.toLocaleDateString('en-US', {
    year: 'numeric',
    month: 'long'
  })
}

const redirectToPricing = () => {
  router.push('/pricing')
}

const openBillingPortal = async () => {
  if (loading.value) return
  
  loading.value = true
  try {
    await billingStore.createBillingPortalSession()
  } catch (error: any) {
    alert(error.response?.data?.error || 'Failed to open billing portal')
  } finally {
    loading.value = false
  }
}

const handlePlanChange = async (plan: any) => {
  if (loading.value) return
  
  loading.value = true
  try {
    // Check if this is a free plan (either by plan_type or price)
    const isFree = plan.plan_type === 'free' || plan.price === 0
    
    if (isFree) {
      // Downgrade to free
      await billingStore.createSubscription('free')
      alert(`Successfully changed to ${plan.name} plan!`)
      await billingStore.fetchSubscription() // Refresh subscription data
    } else {
      // Upgrade to paid plan
      await billingStore.createCheckoutSession(plan.plan_type)
    }
  } catch (error: any) {
    console.error('Plan change error:', error)
    alert(error.response?.data?.error || 'Failed to change plan')
  } finally {
    loading.value = false
  }
}

const confirmCancellation = async () => {
  if (loading.value) return
  
  loading.value = true
  try {
    await billingStore.cancelSubscription()
    showCancelModal.value = false
    
    // Show success message
    alert('Subscription canceled successfully. You will retain access until the end of your billing period.')
    
    // Refresh billing data
    await loadBillingData()
  } catch (error: any) {
    console.error('Cancellation error:', error)
    alert(error.response?.data?.error || 'Failed to cancel subscription. Please try again.')
  } finally {
    loading.value = false
  }
}

const loadBillingData = async () => {
  loading.value = true
  try {
    await Promise.all([
      billingStore.fetchPlans(),
      billingStore.fetchSubscription(),
      billingStore.fetchUsageLimits(),
      billingStore.fetchUsageHistory(6) // Last 6 months
    ])
  } catch (error) {
    console.error('Error loading billing data:', error)
  } finally {
    loading.value = false
  }
}

// Initialize data on mount
onMounted(async () => {
  if (!authStore.isAuthenticated) {
    router.push('/login')
    return
  }
  
  await loadBillingData()
})
</script>
