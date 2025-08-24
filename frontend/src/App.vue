<script setup lang="ts">
import { onMounted } from 'vue'
import { RouterLink, RouterView, useRouter, useRoute } from 'vue-router'
import { useAuthStore } from './stores/auth'
import { useThemeStore } from './stores/theme'
import ThemeToggle from './components/ThemeToggle.vue'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()
const themeStore = useThemeStore()

// Initialize authentication and theme on app mount
onMounted(async () => {
  await authStore.initialize()
  themeStore.initializeTheme()
})

const handleLogout = () => {
  authStore.logout()
  router.push('/login')
}
</script>

<template>
  <div class="min-h-screen transition-all duration-500" style="background-color: var(--color-bg-primary)">
    <!-- Background Pattern -->
    <div class="fixed inset-0 grid-pattern bg-[size:40px_40px] pointer-events-none"></div>
    
    <!-- Navigation Header -->
    <header class="fixed top-0 left-0 right-0 z-50 glass backdrop-blur-xl border-b" style="border-color: var(--glass-border)">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="flex justify-between items-center h-16">
          <!-- Logo Section -->
          <div class="flex items-center space-x-3">
            <RouterLink to="/" class="flex items-center space-x-3 group">
              <div class="relative">
                <div class="w-8 h-8 gradient-primary rounded-lg shadow-lg group-hover:shadow-glow transition-all duration-300 flex items-center justify-center">
                  <svg class="w-5 h-5 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 10V3L4 14h7v7l9-11h-7z" />
                  </svg>
                </div>
                <div class="absolute -inset-1 gradient-primary rounded-lg blur opacity-25 group-hover:opacity-75 transition duration-300"></div>
              </div>
              <span class="text-xl font-bold gradient-text group-hover:scale-105 transition-transform duration-200">
                Ghostscript Analytics
              </span>
            </RouterLink>
          </div>

          <!-- Navigation based on authentication state and page -->
          <nav class="flex items-center space-x-2">
            <template v-if="['login', 'register'].includes(route.name as string)">
              <!-- Auth Pages Navigation -->
              <RouterLink
                to="/pricing"
                class="px-4 py-2 text-sm font-medium text-slate-600 dark:text-slate-300 hover:text-blue-600 dark:hover:text-blue-400 rounded-lg hover:bg-white/50 dark:hover:bg-white/10 transition-all duration-200 hover-lift"
              >
                Pricing
              </RouterLink>
              <RouterLink
                to="/about"
                class="px-4 py-2 text-sm font-medium text-slate-600 dark:text-slate-300 hover:text-blue-600 dark:hover:text-blue-400 rounded-lg hover:bg-white/50 dark:hover:bg-white/10 transition-all duration-200 hover-lift"
              >
                About
              </RouterLink>
              <div class="h-6 w-px bg-slate-300 dark:bg-slate-600 mx-2"></div>
              <RouterLink
                v-if="route.name === 'register'"
                to="/login"
                class="px-4 py-2 text-sm font-medium text-slate-600 dark:text-slate-300 hover:text-blue-600 dark:hover:text-blue-400 rounded-lg hover:bg-white/50 dark:hover:bg-white/10 transition-all duration-200 hover-lift"
              >
                Login
              </RouterLink>
              <RouterLink
                v-if="route.name === 'login'"
                to="/register"
                class="btn-modern px-6 py-2.5 gradient-primary text-white rounded-lg hover:shadow-glow transition-all duration-300 text-sm font-semibold hover-lift"
              >
                Sign Up
              </RouterLink>
            </template>
            <template v-else-if="authStore.isAuthenticated">
              <!-- Authenticated Navigation -->
              <RouterLink
                to="/dashboard"
                class="px-4 py-2 text-sm font-medium rounded-lg transition-all duration-200 hover-lift"
                :class="$route.path === '/dashboard' 
                  ? 'text-blue-600 dark:text-blue-400 bg-blue-50 dark:bg-blue-900/30 shadow-glow' 
                  : 'text-slate-600 dark:text-slate-300 hover:text-blue-600 dark:hover:text-blue-400 hover:bg-white/50 dark:hover:bg-white/10'"
              >
                Dashboard
              </RouterLink>
              <RouterLink
                to="/billing"
                class="px-4 py-2 text-sm font-medium rounded-lg transition-all duration-200 hover-lift"
                :class="$route.path === '/billing' 
                  ? 'text-blue-600 dark:text-blue-400 bg-blue-50 dark:bg-blue-900/30 shadow-glow' 
                  : 'text-slate-600 dark:text-slate-300 hover:text-blue-600 dark:hover:text-blue-400 hover:bg-white/50 dark:hover:bg-white/10'"
              >
                Billing
              </RouterLink>
              <div class="h-6 w-px bg-slate-300 dark:bg-slate-600 mx-2"></div>
              <div class="flex items-center space-x-3">
                <span class="text-sm font-medium text-slate-700 dark:text-slate-300 px-3 py-1 bg-white/30 dark:bg-white/10 rounded-full">
                  {{ authStore.userName }}
                </span>
                <button
                  @click="handleLogout"
                  class="px-4 py-2 text-sm font-medium text-red-600 dark:text-red-400 hover:text-red-700 dark:hover:text-red-300 hover:bg-red-50 dark:hover:bg-red-900/20 rounded-lg transition-all duration-200 hover-lift"
                >
                  Logout
                </button>
              </div>
            </template>
            <template v-else>
              <!-- Guest Navigation -->
              <RouterLink
                to="/pricing"
                class="px-4 py-2 text-sm font-medium rounded-lg transition-all duration-200 hover-lift"
                :class="$route.path === '/pricing' 
                  ? 'text-blue-600 dark:text-blue-400 bg-blue-50 dark:bg-blue-900/30 shadow-glow' 
                  : 'text-slate-600 dark:text-slate-300 hover:text-blue-600 dark:hover:text-blue-400 hover:bg-white/50 dark:hover:bg-white/10'"
              >
                Pricing
              </RouterLink>
              <RouterLink
                to="/about"
                class="px-4 py-2 text-sm font-medium rounded-lg transition-all duration-200 hover-lift"
                :class="$route.path === '/about' 
                  ? 'text-blue-600 dark:text-blue-400 bg-blue-50 dark:bg-blue-900/30 shadow-glow' 
                  : 'text-slate-600 dark:text-slate-300 hover:text-blue-600 dark:hover:text-blue-400 hover:bg-white/50 dark:hover:bg-white/10'"
              >
                About
              </RouterLink>
              <div class="h-6 w-px bg-slate-300 dark:bg-slate-600 mx-2"></div>
              <RouterLink
                to="/login"
                class="px-4 py-2 text-sm font-medium text-slate-600 dark:text-slate-300 hover:text-blue-600 dark:hover:text-blue-400 rounded-lg hover:bg-white/50 dark:hover:bg-white/10 transition-all duration-200 hover-lift"
              >
                Login
              </RouterLink>
              <RouterLink
                to="/register"
                class="btn-modern px-6 py-2.5 gradient-primary text-white rounded-lg hover:shadow-glow transition-all duration-300 text-sm font-semibold hover-lift"
              >
                Sign Up
              </RouterLink>
            </template>
            
            <!-- Theme Toggle -->
            <div class="ml-2">
              <ThemeToggle />
            </div>
          </nav>
        </div>
      </div>
    </header>

    <!-- Main Content -->
    <main 
      class="relative z-10 transition-all duration-300"
      :class="['login', 'register'].includes(route.name as string) 
        ? 'min-h-screen pt-16' 
        : 'max-w-7xl mx-auto py-6 px-4 sm:px-6 lg:px-8 pt-24'"
    >
      <Transition name="page" mode="out-in">
        <RouterView />
      </Transition>
    </main>
  </div>
</template>
