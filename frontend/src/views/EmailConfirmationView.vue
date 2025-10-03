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
          <div class="w-4 h-4 bg-blue-500 rounded-full animate-pulse"></div>
          <span class="text-sm font-semibold text-blue-600 dark:text-blue-400 uppercase tracking-wider">
            Email Confirmation
          </span>
        </div>
        <h1 class="text-4xl font-bold gradient-text mb-4">Check Your Email</h1>
        <p class="text-xl text-slate-600 dark:text-slate-400">We've sent you a confirmation link</p>
      </div>

      <!-- Confirmation Card -->
      <div class="glass rounded-2xl p-8 shadow-large fade-in-up"
           style="animation-delay: 0.1s;">
        
        <!-- Success State -->
        <div v-if="!isResending" class="text-center">
          <div class="w-16 h-16 bg-green-100 dark:bg-green-900/30 rounded-full flex items-center justify-center mx-auto mb-6">
            <svg class="w-8 h-8 text-green-600 dark:text-green-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 8l7.89 4.26a2 2 0 002.22 0L21 8M5 19h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z" />
            </svg>
          </div>
          
          <h2 class="text-2xl font-bold text-slate-900 dark:text-white mb-4">
            Almost There!
          </h2>
          
          <p class="text-slate-600 dark:text-slate-400 mb-6">
            We've sent a confirmation link to <strong class="text-slate-900 dark:text-white">{{ userEmail }}</strong>
          </p>
          
          <div class="glass rounded-lg p-4 mb-6 text-sm text-slate-600 dark:text-slate-400">
            <p class="font-semibold mb-2">What's next?</p>
            <ol class="list-decimal list-inside space-y-1">
              <li>Check your email inbox (and spam folder)</li>
              <li>Click the confirmation link in the email</li>
              <li>You'll be automatically logged in</li>
            </ol>
          </div>

          <div class="space-y-4">
            <button
              @click="resendEmail"
              :disabled="authStore.isLoading || resendCooldown > 0"
              class="btn-modern w-full gradient-secondary text-white py-3 px-6 rounded-xl font-semibold shadow-glow-blue hover:shadow-glow transition-all duration-300 disabled:opacity-50 disabled:cursor-not-allowed flex items-center justify-center hover-lift"
            >
              <div v-if="authStore.isLoading" class="w-5 h-5 border-2 border-white/30 border-t-white rounded-full animate-spin mr-3"></div>
              <svg v-else class="w-5 h-5 mr-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
              </svg>
              {{ resendCooldown > 0 ? `Resend in ${resendCooldown}s` : 'Resend Confirmation Email' }}
            </button>

            <button
              @click="goToLogin"
              class="w-full py-3 px-6 rounded-xl font-semibold text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white transition-colors hover:bg-slate-100 dark:hover:bg-slate-800"
            >
              Back to Login
            </button>
          </div>
        </div>

        <!-- Resending State -->
        <div v-else class="text-center">
          <div class="w-16 h-16 bg-blue-100 dark:bg-blue-900/30 rounded-full flex items-center justify-center mx-auto mb-6">
            <div class="w-8 h-8 border-2 border-blue-600 dark:border-blue-400 border-t-transparent rounded-full animate-spin"></div>
          </div>
          
          <h2 class="text-2xl font-bold text-slate-900 dark:text-white mb-4">
            Sending Email...
          </h2>
          
          <p class="text-slate-600 dark:text-slate-400">
            Please wait while we send you a new confirmation email.
          </p>
        </div>

        <!-- Error Message -->
        <div v-if="authStore.error" class="mt-6 glass rounded-xl border-l-4 border-red-500 p-4 shadow-large">
          <div class="flex items-center">
            <div class="p-2 bg-red-100 dark:bg-red-900/30 rounded-lg mr-3">
              <svg class="h-5 w-5 text-red-600 dark:text-red-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4m0 4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
            </div>
            <p class="text-red-700 dark:text-red-300 text-sm font-medium">{{ authStore.error }}</p>
          </div>
        </div>

        <!-- Success Message -->
        <div v-if="resendSuccess" class="mt-6 glass rounded-xl border-l-4 border-green-500 p-4 shadow-large">
          <div class="flex items-center">
            <div class="p-2 bg-green-100 dark:bg-green-900/30 rounded-lg mr-3">
              <svg class="h-5 w-5 text-green-600 dark:text-green-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7" />
              </svg>
            </div>
            <p class="text-green-700 dark:text-green-300 text-sm font-medium">Confirmation email sent successfully!</p>
          </div>
        </div>
      </div>

      <!-- Footer -->
      <div class="mt-8 text-center text-sm text-slate-500 dark:text-slate-400 fade-in-up"
           style="animation-delay: 0.2s;">
        <p>&copy; 2025 Clickalytic Analytics. All rights reserved.</p>
        <p class="mt-2 text-xs">Didn't receive the email? Check your spam folder or contact support.</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const router = useRouter()
const authStore = useAuthStore()

const userEmail = ref('')
const isResending = ref(false)
const resendSuccess = ref(false)
const resendCooldown = ref(0)
let cooldownInterval: number | null = null

onMounted(() => {
  // Get user email from auth store or route params
  if (authStore.user?.email) {
    userEmail.value = authStore.user.email
  } else {
    // If no user in store, redirect to registration
    router.push('/register')
  }
})

onUnmounted(() => {
  if (cooldownInterval) {
    clearInterval(cooldownInterval)
  }
})

const startCooldown = () => {
  resendCooldown.value = 60 // 60 seconds cooldown
  cooldownInterval = setInterval(() => {
    resendCooldown.value--
    if (resendCooldown.value <= 0) {
      clearInterval(cooldownInterval!)
      cooldownInterval = null
    }
  }, 1000)
}

const resendEmail = async () => {
  if (!userEmail.value || resendCooldown.value > 0) return

  isResending.value = true
  resendSuccess.value = false
  authStore.error = null

  const success = await authStore.resendConfirmationEmail(userEmail.value)
  
  isResending.value = false
  
  if (success) {
    resendSuccess.value = true
    startCooldown()
    
    // Hide success message after 5 seconds
    setTimeout(() => {
      resendSuccess.value = false
    }, 5000)
  }
}

const goToLogin = () => {
  router.push('/login')
}
</script>
