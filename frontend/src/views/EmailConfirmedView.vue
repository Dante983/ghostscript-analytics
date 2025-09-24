<template>
  <div class="min-h-[calc(100vh-64px)] relative flex items-center justify-center p-4">
    <!-- Animated Background -->
    <div class="absolute inset-0 pointer-events-none">
      <div class="absolute -top-40 -right-40 w-96 h-96 gradient-success rounded-full opacity-10 blur-3xl animate-pulse"></div>
      <div class="absolute -bottom-40 -left-40 w-96 h-96 gradient-secondary rounded-full opacity-10 blur-3xl animate-pulse" style="animation-delay: 2s;"></div>
    </div>

    <div class="relative z-10 max-w-md w-full">
      <!-- Header -->
      <div class="text-center mb-8 fade-in-up">
        <div class="flex items-center justify-center space-x-3 mb-6">
          <div class="w-4 h-4 bg-green-500 rounded-full animate-pulse"></div>
          <span class="text-sm font-semibold text-green-600 dark:text-green-400 uppercase tracking-wider">
            Email Confirmed
          </span>
        </div>
        <h1 class="text-4xl font-bold gradient-text mb-4">Welcome to Ghostscript!</h1>
        <p class="text-xl text-slate-600 dark:text-slate-400">Your email has been successfully verified</p>
      </div>

      <!-- Success Card -->
      <div class="glass rounded-2xl p-8 shadow-large fade-in-up"
           style="animation-delay: 0.1s;">
        
        <!-- Loading State -->
        <div v-if="isLoading" class="text-center">
          <div class="w-16 h-16 bg-blue-100 dark:bg-blue-900/30 rounded-full flex items-center justify-center mx-auto mb-6">
            <div class="w-8 h-8 border-2 border-blue-600 dark:border-blue-400 border-t-transparent rounded-full animate-spin"></div>
          </div>
          
          <h2 class="text-2xl font-bold text-slate-900 dark:text-white mb-4">
            Confirming Your Email...
          </h2>
          
          <p class="text-slate-600 dark:text-slate-400">
            Please wait while we verify your email address.
          </p>
        </div>

        <!-- Success State with Checkout -->
        <div v-else-if="isSuccess && checkoutUrl" class="text-center">
          <div class="w-16 h-16 bg-blue-100 dark:bg-blue-900/30 rounded-full flex items-center justify-center mx-auto mb-6">
            <svg class="w-8 h-8 text-blue-600 dark:text-blue-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7" />
            </svg>
          </div>
          
          <h2 class="text-2xl font-bold text-slate-900 dark:text-white mb-4">
            Email Confirmed Successfully!
          </h2>
          
          <p class="text-slate-600 dark:text-slate-400 mb-6">
            Your account is now activated. Complete your subscription to the {{ intendedPlan }} plan to get started.
          </p>

          <button
            @click="goToCheckout"
            class="btn-modern w-full gradient-primary text-white py-4 px-6 rounded-xl font-semibold text-lg shadow-glow hover:shadow-glow-purple transition-all duration-300 flex items-center justify-center hover-lift mb-4"
          >
            <svg class="w-5 h-5 mr-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 10h18M7 15h1m4 0h1m-7 4h12a3 3 0 003-3V8a3 3 0 00-3-3H6a3 3 0 00-3 3v8a3 3 0 003 3z" />
            </svg>
            Complete Subscription
          </button>

          <button
            @click="goToDashboard"
            class="w-full py-3 px-6 rounded-xl font-semibold text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white transition-colors hover:bg-slate-100 dark:hover:bg-slate-800"
          >
            Skip for now (use free plan)
          </button>
        </div>

        <!-- Success State without Checkout -->
        <div v-else-if="isSuccess" class="text-center">
          <div class="w-16 h-16 bg-green-100 dark:bg-green-900/30 rounded-full flex items-center justify-center mx-auto mb-6">
            <svg class="w-8 h-8 text-green-600 dark:text-green-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7" />
            </svg>
          </div>
          
          <h2 class="text-2xl font-bold text-slate-900 dark:text-white mb-4">
            Email Confirmed Successfully!
          </h2>
          
          <p class="text-slate-600 dark:text-slate-400 mb-6">
            Your account is now fully activated. You can start using Ghostscript Analytics right away.
          </p>

          <button
            @click="goToDashboard"
            class="btn-modern w-full gradient-success text-white py-4 px-6 rounded-xl font-semibold text-lg shadow-glow-green hover:shadow-glow transition-all duration-300 flex items-center justify-center hover-lift"
          >
            <svg class="w-5 h-5 mr-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 7l5 5m0 0l-5 5m5-5H6" />
            </svg>
            Go to Dashboard
          </button>
        </div>

        <!-- Error State -->
        <div v-else class="text-center">
          <div class="w-16 h-16 bg-red-100 dark:bg-red-900/30 rounded-full flex items-center justify-center mx-auto mb-6">
            <svg class="w-8 h-8 text-red-600 dark:text-red-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
            </svg>
          </div>
          
          <h2 class="text-2xl font-bold text-slate-900 dark:text-white mb-4">
            Confirmation Failed
          </h2>
          
          <p class="text-slate-600 dark:text-slate-400 mb-6">
            {{ errorMessage || 'The confirmation link is invalid or has expired.' }}
          </p>

          <div class="space-y-4">
            <button
              @click="goToLogin"
              class="btn-modern w-full gradient-primary text-white py-3 px-6 rounded-xl font-semibold shadow-glow hover:shadow-glow-purple transition-all duration-300 flex items-center justify-center hover-lift"
            >
              <svg class="w-5 h-5 mr-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 16l-4-4m0 0l4-4m-4 4h14m-5 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h7a3 3 0 013 3v1" />
              </svg>
              Back to Login
            </button>

            <button
              @click="goToRegister"
              class="w-full py-3 px-6 rounded-xl font-semibold text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white transition-colors hover:bg-slate-100 dark:hover:bg-slate-800"
            >
              Create New Account
            </button>
          </div>
        </div>
      </div>

      <!-- Footer -->
      <div class="mt-8 text-center text-sm text-slate-500 dark:text-slate-400 fade-in-up"
           style="animation-delay: 0.2s;">
        <p>&copy; 2025 Ghostscript Analytics. All rights reserved.</p>
        <p class="mt-2 text-xs">Need help? Contact our support team.</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import axios from 'axios'
import { getApiUrl } from '@/config/api'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()

const isLoading = ref(true)
const isSuccess = ref(false)
const errorMessage = ref('')
const checkoutUrl = ref('')
const intendedPlan = ref('')

onMounted(async () => {
  const token = route.query.token as string
  
  if (!token) {
    errorMessage.value = 'No confirmation token provided.'
    isLoading.value = false
    return
  }

  try {
    const response = await axios.get(getApiUrl('/auth/confirm-email'), {
      params: { token }
    })

    if (response.data.token && response.data.user) {
      // Store the auth data
      authStore.setToken(response.data.token)
      authStore.setUser(response.data.user)
      
      // Check if there's a checkout URL for payment portal
      if (response.data.checkout_url) {
        checkoutUrl.value = response.data.checkout_url
        intendedPlan.value = response.data.intended_plan || ''
      }
      
      isSuccess.value = true
    } else {
      errorMessage.value = response.data.error || 'Confirmation failed.'
    }
  } catch (error: any) {
    errorMessage.value = error.response?.data?.error || 'Failed to confirm email.'
  } finally {
    isLoading.value = false
  }
})

const goToDashboard = () => {
  router.push('/dashboard')
}

const goToCheckout = () => {
  if (checkoutUrl.value) {
    // Redirect to Paddle checkout
    window.location.href = checkoutUrl.value
  }
}

const goToLogin = () => {
  router.push('/login')
}

const goToRegister = () => {
  router.push('/register')
}
</script>
