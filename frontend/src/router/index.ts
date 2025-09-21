import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import HomeView from '../views/HomeView.vue'
import LoginView from '../views/LoginView.vue'
import RegisterView from '../views/RegisterView.vue'
import EmailConfirmationView from '../views/EmailConfirmationView.vue'
import EmailConfirmedView from '../views/EmailConfirmedView.vue'
import DashboardView from '../views/DashboardView.vue'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  scrollBehavior(to, from, savedPosition) {
    if (savedPosition) {
      return savedPosition
    } else if (to.hash) {
      return { el: to.hash, behavior: 'smooth' }
    } else {
      return { top: 0, behavior: 'smooth' }
    }
  },
  routes: [
    {
      path: '/',
      name: 'home',
      component: HomeView,
    },
    {
      path: '/login',
      name: 'login',
      component: LoginView,
      meta: { requiresGuest: true }
    },
    {
      path: '/register',
      name: 'register',
      component: RegisterView,
      meta: { requiresGuest: true }
    },
    {
      path: '/email-confirmation',
      name: 'email-confirmation',
      component: EmailConfirmationView,
      meta: { requiresGuest: true }
    },
    {
      path: '/confirm-email',
      name: 'confirm-email',
      component: EmailConfirmedView,
      meta: { requiresGuest: true }
    },
    {
      path: '/dashboard',
      name: 'dashboard',
      component: DashboardView,
      meta: { requiresAuth: true }
    },
    {
      path: '/analytics/:websiteId',
      name: 'analytics',
      component: () => import('../views/AnalyticsView.vue'),
      meta: { requiresAuth: true }
    },
    {
      path: '/analytics/:websiteId/detailed',
      name: 'analytics-detailed', 
      component: () => import('../views/AnalyticsDetailView.vue'),
      meta: { requiresAuth: true }
    },
    {
      path: '/pricing',
      name: 'pricing',
      component: () => import('../views/PricingView.vue')
    },
    {
      path: '/checkout',
      name: 'checkout',
      component: () => import('../views/CheckoutView.vue')
    },
    {
      path: '/checkout/success',
      name: 'checkout-success',
      component: () => import('../views/CheckoutSuccessView.vue'),
      meta: { requiresAuth: true }
    },
    {
      path: '/billing',
      name: 'billing',
      component: () => import('../views/BillingView.vue'),
      meta: { requiresAuth: true }
    },
    {
      path: '/about',
      name: 'about',
      component: () => import('../views/AboutView.vue'),
    },
    {
      path: '/terms',
      name: 'terms-and-conditions',
      component: () => import('../views/TermsAndConditionsView.vue'),
      meta: { title: 'Terms & Conditions' }
    },
    {
      path: '/privacy',
      name: 'privacy-policy',
      component: () => import('../views/PrivacyPolicyView.vue'),
      meta: { title: 'Privacy Policy' }
    },
    {
      path: '/:pathMatch(.*)*',
      name: 'not-found',
      component: () => import('../views/NotFoundView.vue'),
      meta: { title: '404 - Page Not Found' }
    }
  ],
})

// Route guards
router.beforeEach(async (to, from, next) => {
  const authStore = useAuthStore()
  
  // Initialize auth if token exists but user is not loaded
  if (authStore.token && !authStore.user) {
    await authStore.initialize()
  }

  // Check if route requires authentication
  if (to.meta.requiresAuth && !authStore.isAuthenticated) {
    next('/login')
    return
  }

  // Check if route requires guest (not authenticated)
  if (to.meta.requiresGuest && authStore.isAuthenticated) {
    next('/dashboard')
    return
  }

  next()
})

// Update document title after navigation
router.afterEach((to) => {
  if (to.meta.title) {
    document.title = to.meta.title as string
  }
})

// Performance optimization: Preload critical routes
router.beforeResolve(async (to, from, next) => {
  // Preload dashboard components if user is authenticated
  const authStore = useAuthStore()
  if (authStore.isAuthenticated && to.name === 'dashboard') {
    // Preload analytics data in background
    try {
      // This will be handled by the analytics store
    } catch (error) {
      console.warn('Failed to preload analytics data:', error)
    }
  }
  next()
})

export default router
