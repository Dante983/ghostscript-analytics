<template>
  <div class="min-h-screen relative">
    <!-- Animated Background -->
    <div class="absolute inset-0 pointer-events-none">
      <div class="absolute -top-40 -right-40 w-96 h-96 gradient-secondary rounded-full opacity-10 blur-3xl animate-pulse"></div>
      <div class="absolute -bottom-40 -left-40 w-96 h-96 gradient-primary rounded-full opacity-10 blur-3xl animate-pulse" style="animation-delay: 2s;"></div>
    </div>

    <div class="relative z-10 max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-16">
      <!-- Header -->
      <div class="text-center mb-16 fade-in-up">
        <div class="flex items-center justify-center space-x-3 mb-6">
          <div class="w-4 h-4 bg-blue-500 rounded-full animate-pulse"></div>
          <span class="text-sm font-semibold text-blue-600 dark:text-blue-400 uppercase tracking-wider">
            Pricing Plans
          </span>
        </div>
        <h1 class="text-6xl font-black gradient-text mb-6">
          Simple, Transparent Pricing
        </h1>
        <p class="text-2xl text-slate-600 dark:text-slate-400 max-w-4xl mx-auto">
          Choose the perfect plan for your analytics needs. Start free and upgrade as you grow.
        </p>
      </div>

      <!-- Loading State -->
      <div v-if="billingStore.loading && billingStore.plans.length === 0" class="text-center fade-in-up">
        <div class="relative">
          <div class="w-16 h-16 border-4 border-blue-200 dark:border-blue-800 border-t-blue-600 dark:border-t-blue-400 rounded-full animate-spin mx-auto mb-6"></div>
          <div class="absolute inset-0 w-16 h-16 border-4 border-transparent border-t-purple-400 rounded-full animate-spin mx-auto" style="animation-direction: reverse; animation-duration: 1.5s;"></div>
        </div>
        <h4 class="text-lg font-semibold text-slate-900 dark:text-white mb-2">Loading pricing plans...</h4>
        <p class="text-slate-600 dark:text-slate-400">Please wait while we fetch the latest pricing</p>
      </div>

      <!-- Error State -->
      <div v-else-if="billingStore.error" class="glass rounded-xl border-l-4 border-red-500 p-6 shadow-large mb-8">
        <div class="flex items-center">
          <div class="p-2 bg-red-100 dark:bg-red-900/30 rounded-lg mr-4">
            <ExclamationTriangleIcon class="h-6 w-6 text-red-600 dark:text-red-400" />
          </div>
          <div class="flex-1">
            <h3 class="text-lg font-semibold text-red-800 dark:text-red-300 mb-1">Error loading plans</h3>
            <p class="text-red-700 dark:text-red-400 mb-4">{{ billingStore.error }}</p>
            <button
              @click="loadPlans"
              class="btn-modern px-4 py-2 bg-red-600 hover:bg-red-700 text-white rounded-lg transition-all duration-200 text-sm font-semibold hover-lift"
            >
              Try Again
            </button>
          </div>
        </div>
      </div>

      <!-- Pricing Cards -->
      <div v-else class="grid grid-cols-1 lg:grid-cols-3 gap-8 mb-16 slide-in-right">
        <div
          v-for="plan in billingStore.plans"
          :key="plan.id"
          :class="[
            'relative glass rounded-2xl p-8 transition-all duration-300 hover-lift group overflow-hidden',
            plan.plan_type === 'pro'
              ? 'border-2 border-blue-500/50 shadow-glow scale-105'
              : 'hover:shadow-large',
            isCurrentPlan(plan.plan_type) && 'border-2 border-green-500/50 shadow-glow-green'
          ]"
        >
          <!-- Background Gradient -->
          <div class="absolute inset-0 opacity-0 group-hover:opacity-5 transition-opacity duration-300"
               :class="plan.plan_type === 'pro' ? 'gradient-primary' : 'gradient-success'"></div>

          <!-- Popular Badge -->
          <div
            v-if="plan.plan_type === 'pro'"
            class="absolute left-1/2 transform -translate-x-1/2 z-10"
          >
            <span class="btn-modern gradient-primary text-white px-6 py-2 rounded-full text-sm font-bold shadow-glow">
              Most Popular
            </span>
          </div>

          <!-- Current Plan Badge -->
          <div
            v-if="isCurrentPlan(plan.plan_type)"
            class="absolute -top-5 right-4 z-10"
          >
            <span class="gradient-success text-white px-4 py-2 rounded-full text-sm font-bold flex items-center shadow-glow-green">
              <CheckIcon class="h-4 w-4 mr-1" />
              Current Plan
            </span>
          </div>

          <div class="relative z-10">
            <!-- Plan Header -->
            <div class="mb-6">
              <h3 class="text-2xl font-bold text-slate-900 dark:text-white">{{ plan.name }}</h3>
              <p class="text-slate-600 dark:text-slate-400 mt-2">{{ plan.description }}</p>
            </div>

            <!-- Price -->
            <div class="mb-8">
              <div class="flex items-baseline">
                <span class="text-4xl font-bold text-slate-900 dark:text-white">
                  {{ billingStore.formatPrice(plan.price) }}
                </span>
                <span class="text-slate-600 dark:text-slate-400 ml-2">/{{ plan.billing_interval }}</span>
              </div>
              <p v-if="plan.price === 0" class="text-green-600 dark:text-green-400 text-sm mt-1 font-semibold">Forever free</p>
            </div>

            <!-- Features -->
            <div class="space-y-4 mb-8">
              <div class="flex items-center">
                <ChartBarIcon class="h-5 w-5 text-blue-500 dark:text-blue-400 mr-3" />
                <span class="text-slate-700 dark:text-slate-300">
                  {{ billingStore.formatNumber(plan.max_page_views) }} page views/month
                </span>
              </div>

              <div class="flex items-center">
                <GlobeAltIcon class="h-5 w-5 text-blue-500 dark:text-blue-400 mr-3" />
                <span class="text-slate-700 dark:text-slate-300">
                  {{ plan.max_websites }} {{ plan.max_websites === 1 ? 'website' : 'websites' }}
                </span>
              </div>

              <div class="flex items-center">
                <UsersIcon class="h-5 w-5 text-blue-500 dark:text-blue-400 mr-3" />
                <span class="text-slate-700 dark:text-slate-300">
                  {{ plan.max_users }} team {{ plan.max_users === 1 ? 'member' : 'members' }}
                </span>
              </div>

              <div class="flex items-center">
                <ClockIcon class="h-5 w-5 text-blue-500 dark:text-blue-400 mr-3" />
                <span class="text-slate-700 dark:text-slate-300">
                  {{ plan.data_retention }} months data retention
                </span>
              </div>

              <!-- Premium Features -->
              <div class="pt-4 border-t border-slate-200/50 dark:border-slate-700/50">
                <div v-if="plan.feature_realtime" class="flex items-center mb-2">
                  <CheckIcon class="h-5 w-5 text-green-500 dark:text-green-400 mr-3" />
                  <span class="text-slate-700 dark:text-slate-300">Real-time analytics</span>
                </div>

                <div v-if="plan.feature_api" class="flex items-center mb-2">
                  <CheckIcon class="h-5 w-5 text-green-500 dark:text-green-400 mr-3" />
                  <span class="text-slate-700 dark:text-slate-300">API access</span>
                </div>
                <div v-else class="flex items-center mb-2">
                  <XMarkIcon class="h-5 w-5 text-slate-400 dark:text-slate-500 mr-3" />
                  <span class="text-slate-400 dark:text-slate-500">API access</span>
                </div>

                <div v-if="plan.feature_custom_domain" class="flex items-center mb-2">
                  <CheckIcon class="h-5 w-5 text-green-500 dark:text-green-400 mr-3" />
                  <span class="text-slate-700 dark:text-slate-300">Custom domain</span>
                </div>
                <div v-else class="flex items-center mb-2">
                  <XMarkIcon class="h-5 w-5 text-slate-400 dark:text-slate-500 mr-3" />
                  <span class="text-slate-400 dark:text-slate-500">Custom domain</span>
                </div>

                <div v-if="plan.feature_white_label" class="flex items-center mb-2">
                  <CheckIcon class="h-5 w-5 text-green-500 dark:text-green-400 mr-3" />
                  <span class="text-slate-700 dark:text-slate-300">White-label solution</span>
                </div>
                <div v-else class="flex items-center mb-2">
                  <XMarkIcon class="h-5 w-5 text-slate-400 dark:text-slate-500 mr-3" />
                  <span class="text-slate-400 dark:text-slate-500">White-label solution</span>
                </div>

                <div v-if="plan.feature_priority" class="flex items-center mb-2">
                  <CheckIcon class="h-5 w-5 text-green-500 dark:text-green-400 mr-3" />
                  <span class="text-slate-700 dark:text-slate-300">Priority support</span>
                </div>

                <div v-if="plan.feature_events" class="flex items-center mb-2">
                  <CheckIcon class="h-5 w-5 text-green-500 dark:text-green-400 mr-3" />
                  <span class="text-slate-700 dark:text-slate-300">Custom events tracking</span>
                  <span class="ml-2 px-2 py-1 bg-blue-100 dark:bg-blue-900/30 text-blue-700 dark:text-blue-300 text-xs font-medium rounded-full">New</span>
                </div>

                <div v-if="plan.feature_utm_tracking" class="flex items-center mb-2">
                  <CheckIcon class="h-5 w-5 text-green-500 dark:text-green-400 mr-3" />
                  <span class="text-slate-700 dark:text-slate-300">UTM campaign tracking</span>
                  <span class="ml-2 px-2 py-1 bg-blue-100 dark:bg-blue-900/30 text-blue-700 dark:text-blue-300 text-xs font-medium rounded-full">New</span>
                </div>

                <div v-if="plan.feature_advanced_geo" class="flex items-center mb-2">
                  <CheckIcon class="h-5 w-5 text-green-500 dark:text-green-400 mr-3" />
                  <span class="text-slate-700 dark:text-slate-300">Advanced geo analytics</span>
                  <span class="ml-2 px-2 py-1 bg-blue-100 dark:bg-blue-900/30 text-blue-700 dark:text-blue-300 text-xs font-medium rounded-full">New</span>
                </div>

                <div v-if="plan.feature_device_stats" class="flex items-center mb-2">
                  <CheckIcon class="h-5 w-5 text-green-500 dark:text-green-400 mr-3" />
                  <span class="text-slate-700 dark:text-slate-300">Device & browser analytics</span>
                  <span class="ml-2 px-2 py-1 bg-blue-100 dark:bg-blue-900/30 text-blue-700 dark:text-blue-300 text-xs font-medium rounded-full">New</span>
                </div>
                <div v-else class="flex items-center mb-2">
                  <XMarkIcon class="h-5 w-5 text-slate-400 dark:text-slate-500 mr-3" />
                  <span class="text-slate-400 dark:text-slate-500">Priority support</span>
                </div>
              </div>
            </div>

            <!-- Action Button -->
            <button
              @click="handlePlanSelection(plan)"
              :disabled="isCurrentPlan(plan.plan_type) || loading"
              :class="[
                'btn-modern w-full py-4 px-6 rounded-xl font-semibold transition-all duration-300 hover-lift',
                isCurrentPlan(plan.plan_type)
                  ? 'gradient-success text-white shadow-glow-green cursor-default'
                  : plan.plan_type === 'pro'
                  ? 'gradient-primary text-white shadow-glow hover:shadow-glow-purple'
                  : 'bg-slate-900 dark:bg-slate-700 hover:bg-slate-800 dark:hover:bg-slate-600 text-white shadow-large',
                loading && 'opacity-50 cursor-not-allowed'
              ]"
            >
              <span v-if="loading" class="flex items-center justify-center">
                <div class="animate-spin rounded-full h-5 w-5 border-2 border-white/30 border-t-white mr-2"></div>
                Processing...
              </span>
              <span v-else-if="isCurrentPlan(plan.plan_type)" class="flex items-center justify-center">
                <CheckIcon class="h-5 w-5 mr-2" />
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
      </div>

      <!-- FAQ Section -->
      <div class="glass rounded-3xl p-12 shadow-large fade-in-up">
        <div class="text-center mb-12">
          <h2 class="text-4xl font-bold gradient-text mb-4">Frequently Asked Questions</h2>
          <p class="text-xl text-slate-600 dark:text-slate-400">Everything you need to know about our pricing and plans</p>
        </div>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-8">
          <div class="glass rounded-xl p-6 hover-lift">
            <h3 class="text-xl font-bold text-slate-900 dark:text-white mb-3 flex items-center">
              <div class="w-8 h-8 gradient-primary rounded-lg flex items-center justify-center mr-3">
                <svg class="w-4 h-4 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8.228 9c.549-1.165 2.03-2 3.772-2 2.21 0 4 1.343 4 3 0 1.4-1.278 2.575-3.006 2.907-.542.104-.994.54-.994 1.093m0 3h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                </svg>
              </div>
              Can I change plans anytime?
            </h3>
            <p class="text-slate-600 dark:text-slate-400">Yes, you can upgrade or downgrade your plan at any time. Changes take effect immediately and we'll prorate any billing changes.</p>
          </div>
          <div class="glass rounded-xl p-6 hover-lift">
            <h3 class="text-xl font-bold text-slate-900 dark:text-white mb-3 flex items-center">
              <div class="w-8 h-8 gradient-success rounded-lg flex items-center justify-center mr-3">
                <svg class="w-4 h-4 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
                </svg>
              </div>
              What happens to my data?
            </h3>
            <p class="text-slate-600 dark:text-slate-400">Your data is retained according to your plan's retention period. We never delete data when you upgrade - only when you downgrade beyond retention limits.</p>
          </div>
          <div class="glass rounded-xl p-6 hover-lift">
            <h3 class="text-xl font-bold text-slate-900 dark:text-white mb-3 flex items-center">
              <div class="w-8 h-8 gradient-secondary rounded-lg flex items-center justify-center mr-3">
                <svg class="w-4 h-4 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8c-1.657 0-3 .895-3 2s1.343 2 3 2 3 .895 3 2-1.343 2-3 2m0-8c1.11 0 2.08.402 2.599 1M12 8V7m0 1v8m0 0v1m0-1c-1.11 0-2.08-.402-2.599-1" />
                </svg>
              </div>
              Is there a free trial?
            </h3>
            <p class="text-slate-600 dark:text-slate-400">Our Free plan is permanent with 10,000 monthly page views and includes all core features. You can upgrade anytime without losing data.</p>
          </div>
          <div class="glass rounded-xl p-6 hover-lift">
            <h3 class="text-xl font-bold text-slate-900 dark:text-white mb-3 flex items-center">
              <div class="w-8 h-8 gradient-warning rounded-lg flex items-center justify-center mr-3">
                <svg class="w-4 h-4 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 19v-6a2 2 0 00-2-2H5a2 2 0 00-2 2v6a2 2 0 002 2h2a2 2 0 002-2zm0 0V9a2 2 0 012-2h2a2 2 0 012 2v10m-6 0a2 2 0 002 2h2a2 2 0 002-2m0 0V5a2 2 0 012-2h2a2 2 0 012 2v14a2 2 0 01-2 2h-2a2 2 0 01-2-2z" />
                </svg>
              </div>
              How accurate is the analytics?
            </h3>
            <p class="text-slate-600 dark:text-slate-400">Our analytics are highly accurate with real-time data processing, privacy-focused tracking, and advanced filtering to eliminate bot traffic.</p>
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
    // Check if this is a free plan (either by plan_type or price)
    const isFree = plan.plan_type === 'free' || plan.price === 0
    
    if (isFree) {
      // For free plan, just create subscription directly
      await billingStore.createSubscription('free')
      alert(`Successfully subscribed to ${plan.name} plan!`)
      router.push('/dashboard')
    } else {
      // For paid plans, redirect to Paddle Checkout
      await billingStore.createCheckoutSession(plan.plan_type)
      // Note: User will be redirected to Paddle Checkout automatically
    }
  } catch (error: any) {
    console.error('Plan selection error:', error)
    alert(error.response?.data?.error || 'Failed to update subscription')
  } finally {
    loading.value = false
  }
}

// Load plans and subscription
const loadPlans = async () => {
  await Promise.all([
    billingStore.fetchPlans(),
    		billingStore.fetchPaddleConfig()
  ])

  if (authStore.isAuthenticated) {
    try {
      await Promise.all([
        billingStore.fetchSubscription(),
        billingStore.fetchUsageLimits()
      ])
    } catch (error) {
      // Silently handle errors for new users who don't have subscriptions yet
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
