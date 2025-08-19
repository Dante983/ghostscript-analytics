<template>
  <div class="min-h-[calc(100vh-64px)] bg-gradient-to-br from-blue-50 to-indigo-100 flex items-center justify-center p-4">
    <div class="max-w-md w-full">
      <!-- Header -->
      <div class="text-center mb-8">
        <h1 class="text-3xl font-bold text-gray-900 mb-2">Create Account</h1>
        <p class="text-gray-600">Start tracking your website analytics today</p>
      </div>

      <!-- Registration Form -->
      <div class="bg-white rounded-xl shadow-lg p-8">
        <form @submit.prevent="handleSubmit" class="space-y-6">
          <!-- Name Fields Row -->
          <div class="grid grid-cols-2 gap-4">
            <!-- First Name -->
            <div>
              <label for="first_name" class="block text-sm font-medium text-gray-700 mb-2">
                First Name
              </label>
              <input
                id="first_name"
                v-model="form.first_name"
                type="text"
                required
                autocomplete="given-name"
                :disabled="authStore.isLoading"
                class="w-full px-4 py-3 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent transition-colors disabled:bg-gray-50 disabled:cursor-not-allowed"
                placeholder="John"
              />
            </div>

            <!-- Last Name -->
            <div>
              <label for="last_name" class="block text-sm font-medium text-gray-700 mb-2">
                Last Name
              </label>
              <input
                id="last_name"
                v-model="form.last_name"
                type="text"
                required
                autocomplete="family-name"
                :disabled="authStore.isLoading"
                class="w-full px-4 py-3 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent transition-colors disabled:bg-gray-50 disabled:cursor-not-allowed"
                placeholder="Doe"
              />
            </div>
          </div>

          <!-- Email Field -->
          <div>
            <label for="email" class="block text-sm font-medium text-gray-700 mb-2">
              Email Address
            </label>
            <input
              id="email"
              v-model="form.email"
              type="email"
              required
              autocomplete="email"
              :disabled="authStore.isLoading"
              class="w-full px-4 py-3 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent transition-colors disabled:bg-gray-50 disabled:cursor-not-allowed"
              placeholder="john@example.com"
            />
          </div>

          <!-- Password Field -->
          <div>
            <label for="password" class="block text-sm font-medium text-gray-700 mb-2">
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
                class="w-full px-4 py-3 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent transition-colors disabled:bg-gray-50 disabled:cursor-not-allowed pr-12"
                placeholder="At least 8 characters"
                minlength="8"
              />
              <button
                type="button"
                @click="showPassword = !showPassword"
                class="absolute inset-y-0 right-0 pr-3 flex items-center"
                :disabled="authStore.isLoading"
              >
                <EyeIcon v-if="!showPassword" class="h-5 w-5 text-gray-400" />
                <EyeSlashIcon v-else class="h-5 w-5 text-gray-400" />
              </button>
            </div>
            <!-- Password Requirements -->
            <div class="mt-2 text-sm text-gray-500">
              <p>Password must contain at least:</p>
              <ul class="list-disc list-inside mt-1 space-y-1">
                <li :class="passwordRequirements.length ? 'text-green-600' : 'text-gray-500'">
                  8 characters
                </li>
                <li :class="passwordRequirements.hasLetter ? 'text-green-600' : 'text-gray-500'">
                  One letter
                </li>
                <li :class="passwordRequirements.hasNumber ? 'text-green-600' : 'text-gray-500'">
                  One number
                </li>
              </ul>
            </div>
          </div>

          <!-- Error Message -->
          <div v-if="authStore.error" class="bg-red-50 border border-red-200 rounded-lg p-4">
            <div class="flex items-center">
              <ExclamationTriangleIcon class="h-5 w-5 text-red-400 mr-2" />
              <p class="text-red-700 text-sm">{{ authStore.error }}</p>
            </div>
          </div>

          <!-- Terms and Privacy -->
          <div class="text-sm text-gray-600">
            By creating an account, you agree to our
            <a href="/terms" class="text-blue-600 hover:text-blue-700 font-medium">Terms of Service</a>
            and
            <a href="/privacy" class="text-blue-600 hover:text-blue-700 font-medium">Privacy Policy</a>.
          </div>

          <!-- Submit Button -->
          <button
            type="submit"
            :disabled="authStore.isLoading || !isFormValid"
            class="w-full bg-blue-600 text-white py-3 px-4 rounded-lg font-medium hover:bg-blue-700 focus:ring-2 focus:ring-blue-500 focus:ring-offset-2 transition-colors disabled:bg-gray-300 disabled:cursor-not-allowed flex items-center justify-center"
          >
            <div v-if="authStore.isLoading" class="w-5 h-5 border-2 border-white border-t-transparent rounded-full animate-spin mr-2"></div>
            {{ authStore.isLoading ? 'Creating Account...' : 'Create Account' }}
          </button>
        </form>

        <!-- Divider -->
        <div class="mt-8 border-t border-gray-200 pt-6">
          <p class="text-center text-sm text-gray-600">
            Already have an account?
            <router-link
              to="/login"
              class="font-medium text-blue-600 hover:text-blue-700"
            >
              Sign in here
            </router-link>
          </p>
        </div>
      </div>

      <!-- Footer -->
      <div class="mt-8 text-center text-sm text-gray-500">
        <p>&copy; 2025 Ghostscript Analytics. All rights reserved.</p>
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

  const success = await authStore.register(form.value)
  if (success) {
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

// Clear any existing errors on mount
authStore.error = null
</script>
