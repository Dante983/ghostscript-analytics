<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { RouterLink, RouterView, useRouter, useRoute } from 'vue-router'
import { useAuthStore } from './stores/auth'
import { useThemeStore } from './stores/theme'
import ThemeToggle from './components/ThemeToggle.vue'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()
const themeStore = useThemeStore()
const mobileMenuOpen = ref(false)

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
            <RouterLink to="/" class="logo-link group">
              <div class="logo-icon group-hover:shadow-glow transition-all duration-300">
                <svg class="w-5 h-5 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 10V3L4 14h7v7l9-11h-7z" />
                </svg>
              </div>
              <span class="logo-text group-hover:scale-105 transition-transform duration-200 hidden sm:block">
                Ghostscript Analytics
              </span>
              <span class="logo-text group-hover:scale-105 transition-transform duration-200 sm:hidden">
                Ghostscript
              </span>
            </RouterLink>
          </div>

          <!-- Desktop Navigation -->
          <nav class="desktop-nav hidden md:flex items-center space-x-2">
            <template v-if="['login', 'register'].includes(route.name as string)">
              <!-- Auth Pages Navigation -->
              <RouterLink
                to="/pricing"
                class="nav-link"
              >
                Pricing
              </RouterLink>
              <RouterLink
                to="/about"
                class="nav-link"
              >
                About
              </RouterLink>
              <div class="h-6 w-px bg-slate-300 dark:bg-slate-600 mx-2"></div>
              <RouterLink
                v-if="route.name === 'register'"
                to="/login"
                class="nav-link"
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
                class="nav-link"
                :class="$route.path === '/dashboard' ? 'router-link-active' : ''"
              >
                Dashboard
              </RouterLink>
              <RouterLink
                to="/billing"
                class="nav-link"
                :class="$route.path === '/billing' ? 'router-link-active' : ''"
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
                class="nav-link"
                :class="$route.path === '/pricing' ? 'router-link-active' : ''"
              >
                Pricing
              </RouterLink>
              <RouterLink
                to="/about"
                class="nav-link"
                :class="$route.path === '/about' ? 'router-link-active' : ''"
              >
                About
              </RouterLink>
              <div class="h-6 w-px bg-slate-300 dark:bg-slate-600 mx-2"></div>
              <RouterLink
                to="/login"
                class="nav-link"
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

          <!-- Mobile Menu Button -->
          <div class="md:hidden flex items-center space-x-2">
            <!-- Theme Toggle for Mobile -->
            <ThemeToggle />
            
            <!-- Mobile Menu Button -->
            <button
              @click="mobileMenuOpen = !mobileMenuOpen"
              class="mobile-menu-button"
            >
              <svg v-if="!mobileMenuOpen" class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 6h16M4 12h16M4 18h16" />
              </svg>
              <svg v-else class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
              </svg>
            </button>
          </div>
        </div>

        <!-- Mobile Navigation Menu -->
        <Transition
          enter-active-class="transition ease-out duration-200"
          enter-from-class="opacity-0 -translate-y-2"
          enter-to-class="opacity-100 translate-y-0"
          leave-active-class="transition ease-in duration-150"
          leave-from-class="opacity-100 translate-y-0"
          leave-to-class="opacity-0 -translate-y-2"
        >
          <div v-if="mobileMenuOpen" class="mobile-nav md:hidden py-4 border-t border-slate-200/50 dark:border-slate-700/50">
            <div class="space-y-2">
              <template v-if="['login', 'register'].includes(route.name as string)">
                <!-- Mobile Auth Navigation -->
                <RouterLink
                  to="/pricing"
                  @click="mobileMenuOpen = false"
                  class="block px-4 py-3 text-base font-medium text-slate-600 dark:text-slate-300 hover:text-blue-600 dark:hover:text-blue-400 hover:bg-white/50 dark:hover:bg-white/10 rounded-lg transition-all duration-200"
                >
                  Pricing
                </RouterLink>
                <RouterLink
                  to="/about"
                  @click="mobileMenuOpen = false"
                  class="block px-4 py-3 text-base font-medium text-slate-600 dark:text-slate-300 hover:text-blue-600 dark:hover:text-blue-400 hover:bg-white/50 dark:hover:bg-white/10 rounded-lg transition-all duration-200"
                >
                  About
                </RouterLink>
                <div class="h-px bg-slate-200 dark:bg-slate-700 mx-4"></div>
                <RouterLink
                  v-if="route.name === 'register'"
                  to="/login"
                  @click="mobileMenuOpen = false"
                  class="block px-4 py-3 text-base font-medium text-slate-600 dark:text-slate-300 hover:text-blue-600 dark:hover:text-blue-400 hover:bg-white/50 dark:hover:bg-white/10 rounded-lg transition-all duration-200"
                >
                  Login
                </RouterLink>
                <RouterLink
                  v-if="route.name === 'login'"
                  to="/register"
                  @click="mobileMenuOpen = false"
                  class="block px-4 py-3 text-base font-medium text-white bg-gradient-to-r from-blue-600 to-indigo-600 rounded-lg hover:from-blue-700 hover:to-indigo-700 transition-all duration-200"
                >
                  Sign Up
                </RouterLink>
              </template>
              <template v-else-if="authStore.isAuthenticated">
                <!-- Mobile Authenticated Navigation -->
                <RouterLink
                  to="/dashboard"
                  @click="mobileMenuOpen = false"
                  class="block px-4 py-3 text-base font-medium rounded-lg transition-all duration-200"
                  :class="$route.path === '/dashboard' 
                    ? 'text-blue-600 dark:text-blue-400 bg-blue-50 dark:bg-blue-900/30' 
                    : 'text-slate-600 dark:text-slate-300 hover:text-blue-600 dark:hover:text-blue-400 hover:bg-white/50 dark:hover:bg-white/10'"
                >
                  Dashboard
                </RouterLink>
                <RouterLink
                  to="/billing"
                  @click="mobileMenuOpen = false"
                  class="block px-4 py-3 text-base font-medium rounded-lg transition-all duration-200"
                  :class="$route.path === '/billing' 
                    ? 'text-blue-600 dark:text-blue-400 bg-blue-50 dark:bg-blue-900/30' 
                    : 'text-slate-600 dark:text-slate-300 hover:text-blue-600 dark:hover:text-blue-400 hover:bg-white/50 dark:hover:bg-white/10'"
                >
                  Billing
                </RouterLink>
                <div class="h-px bg-slate-200 dark:bg-slate-700 mx-4"></div>
                <div class="px-4 py-3">
                  <span class="text-base font-medium text-slate-700 dark:text-slate-300 px-3 py-2 bg-white/30 dark:bg-white/10 rounded-lg block text-center">
                    {{ authStore.userName }}
                  </span>
                </div>
                <button
                  @click="handleLogout; mobileMenuOpen = false"
                  class="w-full text-left px-4 py-3 text-base font-medium text-red-600 dark:text-red-400 hover:text-red-700 dark:hover:text-red-300 hover:bg-red-50 dark:hover:bg-red-900/20 rounded-lg transition-all duration-200"
                >
                  Logout
                </button>
              </template>
              <template v-else>
                <!-- Mobile Guest Navigation -->
                <RouterLink
                  to="/pricing"
                  @click="mobileMenuOpen = false"
                  class="block px-4 py-3 text-base font-medium rounded-lg transition-all duration-200"
                  :class="$route.path === '/pricing' 
                    ? 'text-blue-600 dark:text-blue-400 bg-blue-50 dark:bg-blue-900/30' 
                    : 'text-slate-600 dark:text-slate-300 hover:text-blue-600 dark:hover:text-blue-400 hover:bg-white/50 dark:hover:bg-white/10'"
                >
                  Pricing
                </RouterLink>
                <RouterLink
                  to="/about"
                  @click="mobileMenuOpen = false"
                  class="block px-4 py-3 text-base font-medium rounded-lg transition-all duration-200"
                  :class="$route.path === '/about' 
                    ? 'text-blue-600 dark:text-blue-400 bg-blue-50 dark:bg-blue-900/30' 
                    : 'text-slate-600 dark:text-slate-300 hover:text-blue-600 dark:hover:text-blue-400 hover:bg-white/50 dark:hover:bg-white/10'"
                >
                  About
                </RouterLink>
                <div class="h-px bg-slate-200 dark:bg-slate-700 mx-4"></div>
                <RouterLink
                  to="/login"
                  @click="mobileMenuOpen = false"
                  class="block px-4 py-3 text-base font-medium text-slate-600 dark:text-slate-300 hover:text-blue-600 dark:hover:text-blue-400 hover:bg-white/50 dark:hover:bg-white/10 rounded-lg transition-all duration-200"
                >
                  Login
                </RouterLink>
                <RouterLink
                  to="/register"
                  @click="mobileMenuOpen = false"
                  class="block px-4 py-3 text-base font-medium text-white bg-gradient-to-r from-blue-600 to-indigo-600 rounded-lg hover:from-blue-700 hover:to-indigo-700 transition-all duration-200"
                >
                  Sign Up
                </RouterLink>
              </template>
            </div>
          </div>
        </Transition>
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

    <!-- Footer -->
    <footer class="relative z-10 py-8 mt-12 border-t" style="border-color: var(--glass-border); background-color: var(--color-bg-primary)">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 flex justify-between items-center text-sm text-gray-500 dark:text-gray-400">
        <div>
          &copy; {{ new Date().getFullYear() }} Ghostscript Analytics. All rights reserved.
        </div>
        <div class="flex space-x-4">
          <RouterLink to="/privacy" class="hover:text-blue-600 dark:hover:text-blue-400 transition-colors duration-200">Privacy Policy</RouterLink>
          <RouterLink to="/terms" class="hover:text-blue-600 dark:hover:text-blue-400 transition-colors duration-200">Terms & Conditions</RouterLink>
        </div>
      </div>
    </footer>
  </div>
</template>
