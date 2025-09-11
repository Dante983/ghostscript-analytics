<template>
  <div class="min-h-[calc(100vh-64px)] relative flex items-center justify-center p-4">
    <!-- Animated Background -->
    <div class="absolute inset-0 pointer-events-none">
      <div class="absolute -top-40 -right-40 w-96 h-96 gradient-primary rounded-full opacity-10 blur-3xl animate-pulse"></div>
      <div class="absolute -bottom-40 -left-40 w-96 h-96 gradient-success rounded-full opacity-10 blur-3xl animate-pulse" style="animation-delay: 2s;"></div>
    </div>

    <div class="relative z-10 max-w-md w-full">
      <!-- Header -->
      <div class="text-center mb-8 fade-in-up">
        <div class="flex items-center justify-center space-x-3 mb-6">
          <div class="w-4 h-4 bg-blue-500 rounded-full animate-pulse"></div>
          <span class="text-sm font-semibold text-blue-600 dark:text-blue-400 uppercase tracking-wider">
            Sign In
          </span>
        </div>
        <h1 class="text-4xl font-bold gradient-text mb-4">Welcome Back</h1>
        <p class="text-xl text-slate-600 dark:text-slate-400">Sign in to your Ghostscript Analytics account</p>
      </div>

      <!-- Login Form -->
      <div class="glass rounded-2xl p-8 shadow-large fade-in-up"
           style="animation-delay: 0.1s;">
        <form @submit.prevent="handleSubmit" class="space-y-6">
          <!-- Email Field -->
          <div>
            <label for="email" class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-3">
              Email Address
            </label>
            <input
              id="email"
              v-model="form.email"
              type="email"
              required
              autocomplete="email"
              :disabled="authStore.isLoading"
              class="w-full px-4 py-4 glass rounded-xl focus:ring-2 focus:ring-blue-500 focus:border-transparent transition-all duration-300 disabled:opacity-50 disabled:cursor-not-allowed text-slate-900 dark:text-white placeholder-slate-500 dark:placeholder-slate-400"
              placeholder="Enter your email"
            />
          </div>

          <!-- Password Field -->
          <div>
            <label for="password" class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-3">
              Password
            </label>
            <div class="relative">
              <input
                id="password"
                v-model="form.password"
                :type="showPassword ? 'text' : 'password'"
                required
                autocomplete="current-password"
                :disabled="authStore.isLoading"
                class="w-full px-4 py-4 glass rounded-xl focus:ring-2 focus:ring-blue-500 focus:border-transparent transition-all duration-300 disabled:opacity-50 disabled:cursor-not-allowed pr-12 text-slate-900 dark:text-white placeholder-slate-500 dark:placeholder-slate-400"
                placeholder="Enter your password"
              />
              <button
                type="button"
                @click="showPassword = !showPassword"
                class="absolute inset-y-0 right-0 pr-4 flex items-center hover:text-blue-500 transition-colors"
                :disabled="authStore.isLoading"
              >
                <EyeIcon v-if="!showPassword" class="h-5 w-5 text-slate-400 dark:text-slate-500" />
                <EyeSlashIcon v-else class="h-5 w-5 text-slate-400 dark:text-slate-500" />
              </button>
            </div>
          </div>

          <!-- Error Message -->
          <div v-if="authStore.error" class="glass rounded-xl border-l-4 border-red-500 p-4 shadow-large">
            <div class="flex items-center">
              <div class="p-2 bg-red-100 dark:bg-red-900/30 rounded-lg mr-3">
                <ExclamationTriangleIcon class="h-5 w-5 text-red-600 dark:text-red-400" />
              </div>
              <div class="flex-1">
                <p class="text-red-700 dark:text-red-300 text-sm font-medium">{{ authStore.error }}</p>
                <div v-if="showEmailVerificationPrompt" class="mt-3">
                  <button
                    @click="goToEmailConfirmation"
                    class="text-sm text-blue-600 dark:text-blue-400 hover:text-blue-700 dark:hover:text-blue-300 font-semibold transition-colors hover:underline"
                  >
                    Resend confirmation email
                  </button>
                </div>
              </div>
            </div>
          </div>

          <!-- Submit Button -->
          <button
            type="submit"
            :disabled="authStore.isLoading || !isFormValid"
            class="btn-modern w-full gradient-primary text-white py-4 px-6 rounded-xl font-semibold text-lg shadow-glow hover:shadow-glow-purple transition-all duration-300 disabled:opacity-50 disabled:cursor-not-allowed flex items-center justify-center hover-lift"
          >
            <div v-if="authStore.isLoading" class="w-6 h-6 border-2 border-white/30 border-t-white rounded-full animate-spin mr-3"></div>
            {{ authStore.isLoading ? 'Signing In...' : 'Sign In' }}
          </button>
        </form>

        <!-- Forgot Password Link -->
        <div class="mt-8 text-center">
          <router-link
            to="/forgot-password"
            class="text-sm text-blue-600 dark:text-blue-400 hover:text-blue-700 dark:hover:text-blue-300 font-semibold transition-colors hover:underline"
          >
            Forgot your password?
          </router-link>
        </div>

        <!-- Divider -->
        <div class="mt-8 border-t border-slate-200/50 dark:border-slate-700/50 pt-6">
          <p class="text-center text-sm text-slate-600 dark:text-slate-400">
            Don't have an account?
            <router-link
              to="/register"
              class="font-semibold text-blue-600 dark:text-blue-400 hover:text-blue-700 dark:hover:text-blue-300 transition-colors hover:underline ml-1"
            >
              Sign up for free
            </router-link>
          </p>
        </div>
      </div>

      <!-- Footer -->
      <div class="mt-8 text-center text-sm text-slate-500 dark:text-slate-400 fade-in-up"
           style="animation-delay: 0.2s;">
        <p>&copy; 2025 Ghostscript Analytics. All rights reserved.</p>
        <p class="mt-2 text-xs">Privacy-first analytics for the modern web</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore, type LoginCredentials } from '../stores/auth'
import {
  EyeIcon,
  EyeSlashIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'

const router = useRouter()
const authStore = useAuthStore()

const form = ref<LoginCredentials>({
  email: '',
  password: ''
})

const showPassword = ref(false)
const showEmailVerificationPrompt = ref(false)

const isFormValid = computed(() => {
  return form.value.email.trim() !== '' && form.value.password.trim() !== ''
})

const handleSubmit = async () => {
  if (!isFormValid.value) return

  const success = await authStore.login(form.value)
  if (success) {
    // Check if user came from pricing page with intended plan
    const intendedPlan = localStorage.getItem('intended_plan')
    if (intendedPlan) {
      // Keep the intended plan for pricing page to handle
      router.push('/pricing')
    } else {
      // Regular login flow - go to dashboard
      router.push('/dashboard')
    }
  } else {
    // Check if the error is about email verification
    showEmailVerificationPrompt.value = authStore.error?.includes('verify your email') || false
  }
}

const goToEmailConfirmation = () => {
  // Store the email for the confirmation page
  if (form.value.email) {
    // We'll need to create a user object with the email for the confirmation page
    authStore.setUser({
      id: 0,
      email: form.value.email,
      first_name: '',
      last_name: '',
      is_active: true,
      is_verified: false,
      plan_type: 'free',
      created_at: '',
      updated_at: ''
    })
  }
  router.push('/email-confirmation')
}

// Clear any existing errors on mount
authStore.error = null
</script>
