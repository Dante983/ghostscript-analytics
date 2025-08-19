<script setup lang="ts">
import { onMounted } from 'vue'
import { RouterLink, RouterView, useRouter, useRoute } from 'vue-router'
import { useAuthStore } from './stores/auth'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()

// Initialize authentication on app mount
onMounted(async () => {
  await authStore.initialize()
})

const handleLogout = () => {
  authStore.logout()
  router.push('/login')
}
</script>

<template>
  <div class="min-h-screen bg-gray-50">
    <!-- Navigation Header -->
    <header class="bg-white shadow-sm border-b border-gray-200">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="flex justify-between items-center h-16">
          <div class="flex items-center">
            <RouterLink to="/" class="text-2xl font-bold text-gray-900 hover:text-blue-600 transition-colors">
              Ghostscript Analytics
            </RouterLink>
          </div>

          <!-- Navigation based on authentication state and page -->
          <nav class="flex items-center space-x-6">
            <template v-if="['login', 'register'].includes(route.name as string)">
              <!-- Auth Pages Navigation -->
              <RouterLink
                to="/pricing"
                class="text-gray-600 hover:text-blue-600 px-3 py-2 text-sm font-medium transition-colors duration-200"
              >
                Pricing
              </RouterLink>
              <RouterLink
                to="/about"
                class="text-gray-600 hover:text-blue-600 px-3 py-2 text-sm font-medium transition-colors duration-200"
              >
                About
              </RouterLink>
              <RouterLink
                v-if="route.name === 'register'"
                to="/login"
                class="text-gray-600 hover:text-blue-600 px-3 py-2 text-sm font-medium transition-colors duration-200"
              >
                Login
              </RouterLink>
              <RouterLink
                v-if="route.name === 'login'"
                to="/register"
                class="bg-blue-600 text-white px-4 py-2 rounded-lg hover:bg-blue-700 transition-colors text-sm font-medium"
              >
                Sign Up
              </RouterLink>
            </template>
            <template v-else-if="authStore.isAuthenticated">
              <!-- Authenticated Navigation -->
              <RouterLink
                to="/dashboard"
                class="text-gray-600 hover:text-blue-600 px-3 py-2 text-sm font-medium transition-colors duration-200"
                :class="{ 'text-blue-600 border-b-2 border-blue-600': $route.path === '/dashboard' }"
              >
                Dashboard
              </RouterLink>
              <RouterLink
                to="/billing"
                class="text-gray-600 hover:text-blue-600 px-3 py-2 text-sm font-medium transition-colors duration-200"
                :class="{ 'text-blue-600 border-b-2 border-blue-600': $route.path === '/billing' }"
              >
                Billing
              </RouterLink>
              <span class="text-sm text-gray-700">{{ authStore.userName }}</span>
              <button
                @click="handleLogout"
                class="bg-red-600 text-white px-4 py-2 rounded-lg hover:bg-red-700 transition-colors text-sm font-medium"
              >
                Logout
              </button>
            </template>
            <template v-else>
              <!-- Guest Navigation -->
              <RouterLink
                to="/pricing"
                class="text-gray-600 hover:text-blue-600 px-3 py-2 text-sm font-medium transition-colors duration-200"
                :class="{ 'text-blue-600 border-b-2 border-blue-600': $route.path === '/pricing' }"
              >
                Pricing
              </RouterLink>
              <RouterLink
                to="/about"
                class="text-gray-600 hover:text-blue-600 px-3 py-2 text-sm font-medium transition-colors duration-200"
                :class="{ 'text-blue-600 border-b-2 border-blue-600': $route.path === '/about' }"
              >
                About
              </RouterLink>
              <RouterLink
                to="/login"
                class="text-gray-600 hover:text-blue-600 px-3 py-2 text-sm font-medium transition-colors duration-200"
              >
                Login
              </RouterLink>
              <RouterLink
                to="/register"
                class="bg-blue-600 text-white px-4 py-2 rounded-lg hover:bg-blue-700 transition-colors text-sm font-medium"
              >
                Sign Up
              </RouterLink>
            </template>
          </nav>
        </div>
      </div>
    </header>

    <!-- Main Content -->
    <main :class="['login', 'register'].includes(route.name as string) ? 'min-h-[calc(100vh-64px)]' : 'max-w-7xl mx-auto py-6 px-4 sm:px-6 lg:px-8'">
      <RouterView />
    </main>
  </div>
</template>
