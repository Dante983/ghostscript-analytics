<template>
  <div class="min-h-screen bg-gradient-to-br from-slate-50 to-blue-50 py-12">
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
      <!-- Header -->
      <div class="text-center mb-16">
        <h1 class="text-4xl font-bold text-gray-900 mb-4">
          Simple, transparent pricing
        </h1>
        <p class="text-xl text-gray-600 max-w-3xl mx-auto">
          Choose the perfect plan for your analytics needs. Start free and upgrade as you grow.
        </p>
      </div>

      <!-- Loading State -->
      <div v-if="billingStore.loading && billingStore.plans.length === 0" class="text-center">
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600 mx-auto"></div>
        <p class="mt-4 text-gray-600">Loading pricing plans...</p>
      </div>

      <!-- Error State -->
      <div v-else-if="billingStore.error" class="bg-red-50 border border-red-200 rounded-lg p-4 mb-8">
        <div class="flex">
          <ExclamationTriangleIcon class="h-5 w-5 text-red-400" />
          <div class="ml-3">
            <h3 class="text-sm font-medium text-red-800">Error loading plans</h3>
            <p class="mt-1 text-sm text-red-700">{{ billingStore.error }}</p>
            <button 
              @click="loadPlans"
              class="mt-2 bg-red-100 hover:bg-red-200 text-red-800 px-3 py-1 rounded text-sm font-medium transition-colors"
            >
              Try Again
            </button>
          </div>
        </div>
      </div>

      <!-- Pricing Cards -->
      <div v-else class="grid grid-cols-1 lg:grid-cols-3 gap-8 mb-16">
        <div
          v-for="plan in billingStore.plans"
          :key="plan.id"
          :class="[
            'relative rounded-2xl border-2 bg-white p-8 shadow-lg transition-all duration-200',
            plan.plan_type === 'pro' 
              ? 'border-blue-500 ring-2 ring-blue-500 ring-opacity-20 scale-105' 
              : 'border-gray-200 hover:border-gray-300 hover:shadow-xl',
            isCurrentPlan(plan.plan_type) && 'bg-gradient-to-br from-green-50 to-emerald-50'
          ]"
        >
          <!-- Popular Badge -->
          <div 
            v-if="plan.plan_type === 'pro'"
            class="absolute -top-4 left-1/2 transform -translate-x-1/2"
          >
            <span class="bg-gradient-to-r from-blue-500 to-purple-600 text-white px-4 py-1 rounded-full text-sm font-medium">
              Most Popular
            </span>
          </div>

          <!-- Current Plan Badge -->
          <div 
            v-if="isCurrentPlan(plan.plan_type)"
            class="absolute -top-4 right-4"
          >
            <span class="bg-green-500 text-white px-3 py-1 rounded-full text-sm font-medium flex items-center">
              <CheckIcon class="h-4 w-4 mr-1" />
              Current Plan
            </span>
          </div>

          <!-- Plan Header -->
          <div class="mb-6">
            <h3 class="text-2xl font-bold text-gray-900">{{ plan.name }}</h3>
            <p class="text-gray-600 mt-2">{{ plan.description }}</p>
          </div>

          <!-- Price -->
          <div class="mb-8">
            <div class="flex items-baseline">
              <span class="text-4xl font-bold text-gray-900">
                {{ billingStore.formatPrice(plan.price) }}
              </span>
              <span class="text-gray-600 ml-2">/{{ plan.billing_interval }}</span>
            </div>
            <p v-if="plan.price === 0" class="text-green-600 text-sm mt-1">Forever free</p>
          </div>

          <!-- Features -->
          <div class="space-y-4 mb-8">
            <div class="flex items-center">
              <ChartBarIcon class="h-5 w-5 text-blue-500 mr-3" />
              <span class="text-gray-700">
                {{ billingStore.formatNumber(plan.max_page_views) }} page views/month
              </span>
            </div>
            
            <div class="flex items-center">
              <GlobeAltIcon class="h-5 w-5 text-blue-500 mr-3" />
              <span class="text-gray-700">
                {{ plan.max_websites }} {{ plan.max_websites === 1 ? 'website' : 'websites' }}
              </span>
            </div>
            
            <div class="flex items-center">
              <UsersIcon class="h-5 w-5 text-blue-500 mr-3" />
              <span class="text-gray-700">
                {{ plan.max_users }} team {{ plan.max_users === 1 ? 'member' : 'members' }}
              </span>
            </div>
            
            <div class="flex items-center">
              <ClockIcon class="h-5 w-5 text-blue-500 mr-3" />
              <span class="text-gray-700">
                {{ plan.data_retention }} months data retention
              </span>
            </div>

            <!-- Premium Features -->
            <div class="pt-4 border-t border-gray-200">
              <div v-if="plan.feature_realtime" class="flex items-center mb-2">
                <CheckIcon class="h-5 w-5 text-green-500 mr-3" />
                <span class="text-gray-700">Real-time analytics</span>
              </div>
              
              <div v-if="plan.feature_api" class="flex items-center mb-2">
                <CheckIcon class="h-5 w-5 text-green-500 mr-3" />
                <span class="text-gray-700">API access</span>
              </div>
              <div v-else class="flex items-center mb-2">
                <XMarkIcon class="h-5 w-5 text-gray-400 mr-3" />
                <span class="text-gray-400">API access</span>
              </div>
              
              <div v-if="plan.feature_custom_domain" class="flex items-center mb-2">
                <CheckIcon class="h-5 w-5 text-green-500 mr-3" />
                <span class="text-gray-700">Custom domain</span>
              </div>
              <div v-else class="flex items-center mb-2">
                <XMarkIcon class="h-5 w-5 text-gray-400 mr-3" />
                <span class="text-gray-400">Custom domain</span>
              </div>
              
              <div v-if="plan.feature_white_label" class="flex items-center mb-2">
                <CheckIcon class="h-5 w-5 text-green-500 mr-3" />
                <span class="text-gray-700">White-label solution</span>
              </div>
              <div v-else class="flex items-center mb-2">
                <XMarkIcon class="h-5 w-5 text-gray-400 mr-3" />
                <span class="text-gray-400">White-label solution</span>
              </div>
              
              <div v-if="plan.feature_priority" class="flex items-center mb-2">
                <CheckIcon class="h-5 w-5 text-green-500 mr-3" />
                <span class="text-gray-700">Priority support</span>
              </div>
              <div v-else class="flex items-center mb-2">
                <XMarkIcon class="h-5 w-5 text-gray-400 mr-3" />
                <span class="text-gray-400">Priority support</span>
              </div>
            </div>
          </div>

          <!-- Action Button -->
          <button
            @click="handlePlanSelection(plan)"
            :disabled="isCurrentPlan(plan.plan_type) || loading"
            :class="[
              'w-full py-3 px-4 rounded-lg font-medium transition-all duration-200',
              isCurrentPlan(plan.plan_type)
                ? 'bg-green-100 text-green-700 cursor-default'
                : plan.plan_type === 'pro'
                ? 'bg-gradient-to-r from-blue-500 to-purple-600 hover:from-blue-600 hover:to-purple-700 text-white shadow-lg hover:shadow-xl'
                : 'bg-gray-900 hover:bg-gray-800 text-white',
              loading && 'opacity-50 cursor-not-allowed'
            ]"
          >
            <span v-if="loading" class="flex items-center justify-center">
              <div class="animate-spin rounded-full h-4 w-4 border-b-2 border-white mr-2"></div>
              Processing...
            </span>
            <span v-else-if="isCurrentPlan(plan.plan_type)">
              Current Plan
            </span>
            <span v-else-if="plan.price === 0">
              Start Free
            </span>
            <span v-else>
              Subscribe to {{ plan.name }}
            </span>
          </button>
        </div>
      </div>

      <!-- FAQ Section -->
      <div class="bg-white rounded-2xl p-8 shadow-lg">
        <h2 class="text-2xl font-bold text-gray-900 mb-6 text-center">Frequently Asked Questions</h2>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-8">
          <div>
            <h3 class="text-lg font-semibold text-gray-900 mb-2">Can I change plans anytime?</h3>
            <p class="text-gray-600">Yes, you can upgrade or downgrade your plan at any time. Changes take effect immediately.</p>
          </div>
          <div>
            <h3 class="text-lg font-semibold text-gray-900 mb-2">What happens to my data?</h3>
            <p class="text-gray-600">Your data is retained according to your plan's retention period. We never delete data when you upgrade.</p>
          </div>
          <div>
            <h3 class="text-lg font-semibold text-gray-900 mb-2">Is there a free trial?</h3>
            <p class="text-gray-600">Our Free plan is permanent and includes all core features. You can upgrade anytime without losing data.</p>
          </div>
          <div>
            <h3 class="text-lg font-semibold text-gray-900 mb-2">How accurate is the analytics?</h3>
            <p class="text-gray-600">Our analytics are highly accurate with real-time data processing and privacy-focused tracking.</p>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useBillingStore } from '@/stores/billing'
import { useAuthStore } from '@/stores/auth'
import {
  CheckIcon,
  XMarkIcon,
  ChartBarIcon,
  GlobeAltIcon,
  UsersIcon,
  ClockIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'

const billingStore = useBillingStore()
const authStore = useAuthStore()
const router = useRouter()

const loading = ref(false)

// Check if the plan is the user's current plan
const isCurrentPlan = (planType: string) => {
  return billingStore.currentPlan?.plan_type === planType
}

// Handle plan selection
const handlePlanSelection = async (plan: any) => {
  // Check if user is authenticated (check token instead of full auth state)
  if (!authStore.token) {
    // Store intended plan and redirect to register for new users
    localStorage.setItem('intended_plan', plan.plan_type)
    router.push('/register?redirect=pricing')
    return
  }

  if (isCurrentPlan(plan.plan_type)) {
    return // Already on this plan
  }

  loading.value = true
  
  try {
    if (plan.plan_type === 'free') {
      // For free plan, just create subscription directly
      await billingStore.createSubscription(plan.plan_type)
      alert(`Successfully subscribed to ${plan.name} plan!`)
      router.push('/dashboard')
    } else {
      // For paid plans, redirect to Stripe Checkout
      await billingStore.createCheckoutSession(plan.plan_type)
      // Note: User will be redirected to Stripe Checkout automatically
    }
  } catch (error: any) {
    alert(error.response?.data?.error || 'Failed to update subscription')
  } finally {
    loading.value = false
  }
}

// Load plans and subscription
const loadPlans = async () => {
  await Promise.all([
    billingStore.fetchPlans(),
    billingStore.fetchStripeConfig()
  ])
  
  if (authStore.isAuthenticated) {
    try {
      await Promise.all([
        billingStore.fetchSubscription(),
        billingStore.fetchUsageLimits()
      ])
    } catch (error) {
      // Silently handle errors for new users who don't have subscriptions yet
      console.log('Note: Subscription data not available yet (new user)')
    }
  }
}

onMounted(async () => {
  await loadPlans()
  
  // Handle intended plan after login
  const intendedPlan = localStorage.getItem('intended_plan')
  if (intendedPlan && authStore.isAuthenticated) {
    localStorage.removeItem('intended_plan')
    const plan = billingStore.plans.find(p => p.plan_type === intendedPlan)
    if (plan && !isCurrentPlan(plan.plan_type)) {
      await handlePlanSelection(plan)
    }
  }
})
</script>
