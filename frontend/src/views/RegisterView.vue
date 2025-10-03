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
            Create Account
          </span>
        </div>
        <h1 class="text-4xl font-bold gradient-text mb-4">Join Clickalytic</h1>
        <p class="text-xl text-slate-600 dark:text-slate-400">Start tracking your website analytics today</p>
      </div>

      <!-- Registration Form -->
      <div class="glass rounded-2xl p-8 shadow-large fade-in-up"
           style="animation-delay: 0.1s;">
        <form @submit.prevent="handleSubmit" class="space-y-6">
          <!-- Name Fields Row -->
          <div class="grid grid-cols-2 gap-4">
            <!-- First Name -->
            <div>
              <label for="first_name" class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-3">
                First Name
              </label>
              <input
                id="first_name"
                v-model="form.first_name"
                type="text"
                required
                autocomplete="given-name"
                :disabled="authStore.isLoading"
                class="w-full px-4 py-3 glass rounded-xl focus:ring-2 focus:ring-green-500 focus:border-transparent transition-all duration-300 disabled:opacity-50 disabled:cursor-not-allowed text-slate-900 dark:text-white placeholder-slate-500 dark:placeholder-slate-400"
                placeholder="John"
              />
            </div>

            <!-- Last Name -->
            <div>
              <label for="last_name" class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-3">
                Last Name
              </label>
              <input
                id="last_name"
                v-model="form.last_name"
                type="text"
                required
                autocomplete="family-name"
                :disabled="authStore.isLoading"
                class="w-full px-4 py-3 glass rounded-xl focus:ring-2 focus:ring-green-500 focus:border-transparent transition-all duration-300 disabled:opacity-50 disabled:cursor-not-allowed text-slate-900 dark:text-white placeholder-slate-500 dark:placeholder-slate-400"
                placeholder="Doe"
              />
            </div>
          </div>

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
              class="w-full px-4 py-4 glass rounded-xl focus:ring-2 focus:ring-green-500 focus:border-transparent transition-all duration-300 disabled:opacity-50 disabled:cursor-not-allowed text-slate-900 dark:text-white placeholder-slate-500 dark:placeholder-slate-400"
              placeholder="john@example.com"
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
                autocomplete="new-password"
                :disabled="authStore.isLoading"
                class="w-full px-4 py-4 glass rounded-xl focus:ring-2 focus:ring-green-500 focus:border-transparent transition-all duration-300 disabled:opacity-50 disabled:cursor-not-allowed pr-12 text-slate-900 dark:text-white placeholder-slate-500 dark:placeholder-slate-400"
                placeholder="At least 8 characters"
                minlength="8"
              />
              <button
                type="button"
                @click="showPassword = !showPassword"
                class="absolute inset-y-0 right-0 pr-4 flex items-center hover:text-green-500 transition-colors"
                :disabled="authStore.isLoading"
              >
                <EyeIcon v-if="!showPassword" class="h-5 w-5 text-slate-400 dark:text-slate-500" />
                <EyeSlashIcon v-else class="h-5 w-5 text-slate-400 dark:text-slate-500" />
              </button>
            </div>
            <!-- Password Requirements -->
            <div class="mt-3 glass rounded-lg p-4">
              <p class="text-sm font-semibold text-slate-700 dark:text-slate-300 mb-2">Password requirements:</p>
              <ul class="space-y-1 text-sm">
                <li class="flex items-center space-x-2">
                  <div class="w-4 h-4 rounded-full flex items-center justify-center"
                       :class="passwordRequirements.length ? 'bg-green-500' : 'bg-slate-300 dark:bg-slate-600'">
                    <svg v-if="passwordRequirements.length" class="w-2.5 h-2.5 text-white" fill="currentColor" viewBox="0 0 20 20">
                      <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
                    </svg>
                  </div>
                  <span :class="passwordRequirements.length ? 'text-green-600 dark:text-green-400' : 'text-slate-500 dark:text-slate-400'">
                    At least 8 characters
                  </span>
                </li>
                <li class="flex items-center space-x-2">
                  <div class="w-4 h-4 rounded-full flex items-center justify-center"
                       :class="passwordRequirements.hasLetter ? 'bg-green-500' : 'bg-slate-300 dark:bg-slate-600'">
                    <svg v-if="passwordRequirements.hasLetter" class="w-2.5 h-2.5 text-white" fill="currentColor" viewBox="0 0 20 20">
                      <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
                    </svg>
                  </div>
                  <span :class="passwordRequirements.hasLetter ? 'text-green-600 dark:text-green-400' : 'text-slate-500 dark:text-slate-400'">
                    At least one letter
                  </span>
                </li>
                <li class="flex items-center space-x-2">
                  <div class="w-4 h-4 rounded-full flex items-center justify-center"
                       :class="passwordRequirements.hasNumber ? 'bg-green-500' : 'bg-slate-300 dark:bg-slate-600'">
                    <svg v-if="passwordRequirements.hasNumber" class="w-2.5 h-2.5 text-white" fill="currentColor" viewBox="0 0 20 20">
                      <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
                    </svg>
                  </div>
                  <span :class="passwordRequirements.hasNumber ? 'text-green-600 dark:text-green-400' : 'text-slate-500 dark:text-slate-400'">
                    At least one number
                  </span>
                </li>
              </ul>
            </div>
          </div>

          <!-- Error Message -->
          <div v-if="authStore.error" class="glass rounded-xl border-l-4 border-red-500 p-4 shadow-large">
            <div class="flex items-center">
              <div class="p-2 bg-red-100 dark:bg-red-900/30 rounded-lg mr-3">
                <ExclamationTriangleIcon class="h-5 w-5 text-red-600 dark:text-red-400" />
              </div>
              <p class="text-red-700 dark:text-red-300 text-sm font-medium">{{ authStore.error }}</p>
            </div>
          </div>

          <!-- Terms and Privacy -->
          <div class="glass rounded-lg p-4 text-sm text-slate-600 dark:text-slate-400">
            By creating an account, you agree to our
            <a href="/terms" class="text-green-600 dark:text-green-400 hover:text-green-700 dark:hover:text-green-300 font-semibold transition-colors hover:underline">Terms of Service</a>
            and
            <a href="/privacy" class="text-green-600 dark:text-green-400 hover:text-green-700 dark:hover:text-green-300 font-semibold transition-colors hover:underline">Privacy Policy</a>.
          </div>

          <!-- Submit Button -->
          <button
            type="submit"
            :disabled="authStore.isLoading || !isFormValid"
            class="btn-modern w-full gradient-success text-white py-4 px-6 rounded-xl font-semibold text-lg shadow-glow-green hover:shadow-glow transition-all duration-300 disabled:opacity-50 disabled:cursor-not-allowed flex items-center justify-center hover-lift"
          >
            <div v-if="authStore.isLoading" class="w-6 h-6 border-2 border-white/30 border-t-white rounded-full animate-spin mr-3"></div>
            {{ authStore.isLoading ? 'Creating Account...' : 'Create Account' }}
          </button>
        </form>

        <!-- Divider -->
        <div class="mt-8 border-t border-slate-200/50 dark:border-slate-700/50 pt-6">
          <p class="text-center text-sm text-slate-600 dark:text-slate-400">
            Already have an account?
            <router-link
              to="/login"
              class="font-semibold text-green-600 dark:text-green-400 hover:text-green-700 dark:hover:text-green-300 transition-colors hover:underline ml-1"
            >
              Sign in here
            </router-link>
          </p>
        </div>
      </div>

      <!-- Footer -->
      <div class="mt-8 text-center text-sm text-slate-500 dark:text-slate-400 fade-in-up"
           style="animation-delay: 0.2s;">
        <p>&copy; 2025 Clickalytic Analytics. All rights reserved.</p>
        <p class="mt-2 text-xs">Join thousands of websites that trust our privacy-first analytics</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore, type RegisterCredentials } from '../stores/auth'
import {
  EyeIcon,
  EyeSlashIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'

const router = useRouter()
const authStore = useAuthStore()

const form = ref<RegisterCredentials>({
  email: '',
  password: '',
  first_name: '',
  last_name: ''
})

const showPassword = ref(false)

const passwordRequirements = computed(() => ({
  length: form.value.password.length >= 8,
  hasLetter: /[a-zA-Z]/.test(form.value.password),
  hasNumber: /\d/.test(form.value.password)
}))

const isPasswordValid = computed(() => {
  return passwordRequirements.value.length &&
         passwordRequirements.value.hasLetter &&
         passwordRequirements.value.hasNumber
})

const isFormValid = computed(() => {
  return form.value.email.trim() !== '' &&
         form.value.first_name.trim() !== '' &&
         form.value.last_name.trim() !== '' &&
         isPasswordValid.value
})

const handleSubmit = async () => {
  if (!isFormValid.value) return

  const result = await authStore.register(form.value)
  if (result.success) {
    if (result.requiresConfirmation) {
      // Redirect to email confirmation page
      router.push('/email-confirmation')
    } else {
      // Check if user came from pricing page with intended plan
      const intendedPlan = localStorage.getItem('intended_plan')
      if (intendedPlan) {
        // Keep the intended plan for pricing page to handle
        router.push('/pricing')
      } else {
        // Regular registration flow - go to dashboard
        router.push('/dashboard')
      }
    }
  }
}

// Clear any existing errors on mount
authStore.error = null
</script>
