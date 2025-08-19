import { defineStore } from 'pinia'
import axios from 'axios'

interface Plan {
  id: number
  name: string
  description: string
  plan_type: string
  price: number
  currency: string
  billing_interval: string
  max_websites: number
  max_page_views: number
  max_users: number
  data_retention: number
  feature_realtime: boolean
  feature_api: boolean
  feature_custom_domain: boolean
  feature_white_label: boolean
  feature_priority: boolean
  is_active: boolean
}

interface Subscription {
  id: number
  user_id: number
  plan_id: number
  status: string
  current_period_start: string
  current_period_end: string
  current_page_views: number
  current_websites: number
  usage_reset_at: string
  plan: Plan
}

interface UsageLimits {
  max_page_views: number
  current_page_views: number
  max_websites: number
  current_websites: number
  can_add_website: boolean
  can_track_page_view: boolean
}

interface UsageHistory {
  id: number
  user_id: number
  website_id: number
  year: number
  month: number
  page_views: number
  unique_visitors: number
  events: number
  website: {
    id: number
    name: string
    domain: string
  }
}

interface BillingState {
  plans: Plan[]
  subscription: Subscription | null
  usageLimits: UsageLimits | null
  usageHistory: UsageHistory[]
  loading: boolean
  error: string | null
  stripePublishableKey: string | null
}

export const useBillingStore = defineStore('billing', {
  state: (): BillingState => ({
    plans: [],
    subscription: null,
    usageLimits: null,
    usageHistory: [],
    loading: false,
    error: null,
    stripePublishableKey: null
  }),

  getters: {
    currentPlan: (state) => {
      return state.subscription?.plan || null
    },
    
    isFreePlan: (state) => {
      return state.subscription?.plan?.plan_type === 'free' || !state.subscription
    },
    
    isPaidPlan: (state) => {
      return state.subscription?.plan?.plan_type !== 'free' && state.subscription
    },
    
    canUpgrade: (state) => {
      const currentType = state.subscription?.plan?.plan_type
      return currentType === 'free' || currentType === 'pro'
    },
    
    usagePercentage: (state) => {
      if (!state.usageLimits) return 0
      return Math.round((state.usageLimits.current_page_views / state.usageLimits.max_page_views) * 100)
    },
    
    websiteUsagePercentage: (state) => {
      if (!state.usageLimits) return 0
      return Math.round((state.usageLimits.current_websites / state.usageLimits.max_websites) * 100)
    },
    
    isNearLimit: (state) => {
      if (!state.usageLimits) return false
      const percentage = (state.usageLimits.current_page_views / state.usageLimits.max_page_views) * 100
      return percentage >= 80
    },
    
    isOverLimit: (state) => {
      if (!state.usageLimits) return false
      return state.usageLimits.current_page_views >= state.usageLimits.max_page_views
    }
  },

  actions: {
    async fetchPlans() {
      this.loading = true
      this.error = null
      
      try {
        // Make public request without auth headers
        const response = await axios.get('/api/v1/plans', {
          headers: {
            'Authorization': undefined  // Explicitly remove auth header for public endpoint
          }
        })
        this.plans = response.data.plans || []
      } catch (error: any) {
        this.error = error.response?.data?.error || 'Failed to fetch plans'
        console.error('Error fetching plans:', error)
      } finally {
        this.loading = false
      }
    },

    async fetchSubscription() {
      this.loading = true
      this.error = null
      
      try {
        const response = await axios.get('/api/v1/subscription', {
          headers: {
            'Authorization': `Bearer ${localStorage.getItem('token')}`
          }
        })
        this.subscription = response.data.subscription
      } catch (error: any) {
        if (error.response?.status !== 404) {
          this.error = error.response?.data?.error || 'Failed to fetch subscription'
          console.error('Error fetching subscription:', error)
        }
        this.subscription = null
      } finally {
        this.loading = false
      }
    },

    async createSubscription(planType: string) {
      this.loading = true
      this.error = null
      
      try {
        const response = await axios.post('/api/v1/subscription', 
          { plan_type: planType },
          {
            headers: {
              'Authorization': `Bearer ${localStorage.getItem('token')}`
            }
          }
        )
        this.subscription = response.data.subscription
        await this.fetchUsageLimits() // Refresh usage limits
        return response.data.subscription
      } catch (error: any) {
        this.error = error.response?.data?.error || 'Failed to create subscription'
        console.error('Error creating subscription:', error)
        throw error
      } finally {
        this.loading = false
      }
    },

    async upgradeSubscription(planType: string) {
      this.loading = true
      this.error = null
      
      try {
        const response = await axios.put('/api/v1/subscription/upgrade',
          { plan_type: planType },
          {
            headers: {
              'Authorization': `Bearer ${localStorage.getItem('token')}`
            }
          }
        )
        this.subscription = response.data.subscription
        await this.fetchUsageLimits() // Refresh usage limits
        return response.data.subscription
      } catch (error: any) {
        this.error = error.response?.data?.error || 'Failed to upgrade subscription'
        console.error('Error upgrading subscription:', error)
        throw error
      } finally {
        this.loading = false
      }
    },

    async cancelSubscription() {
      this.loading = true
      this.error = null
      
      try {
        await axios.delete('/api/v1/subscription', {
          headers: {
            'Authorization': `Bearer ${localStorage.getItem('token')}`
          }
        })
        await this.fetchSubscription() // Refresh subscription
        return true
      } catch (error: any) {
        this.error = error.response?.data?.error || 'Failed to cancel subscription'
        console.error('Error canceling subscription:', error)
        throw error
      } finally {
        this.loading = false
      }
    },

    async fetchUsageLimits() {
      try {
        const response = await axios.get('/api/v1/subscription/usage', {
          headers: {
            'Authorization': `Bearer ${localStorage.getItem('token')}`
          }
        })
        this.usageLimits = response.data.usage_limits
      } catch (error: any) {
        console.error('Error fetching usage limits:', error)
      }
    },

    async fetchUsageHistory(months = 12) {
      this.loading = true
      
      try {
        const response = await axios.get(`/api/v1/subscription/usage/history?months=${months}`, {
          headers: {
            'Authorization': `Bearer ${localStorage.getItem('token')}`
          }
        })
        this.usageHistory = response.data.usage_history || []
      } catch (error: any) {
        console.error('Error fetching usage history:', error)
      } finally {
        this.loading = false
      }
    },

    async fetchBillingInfo() {
      try {
        const response = await axios.get('/api/v1/subscription/billing', {
          headers: {
            'Authorization': `Bearer ${localStorage.getItem('token')}`
          }
        })
        return response.data
      } catch (error: any) {
        console.error('Error fetching billing info:', error)
        throw error
      }
    },

    async initializePlans() {
      try {
        await axios.post('/api/v1/plans/initialize')
        await this.fetchPlans()
      } catch (error: any) {
        console.error('Error initializing plans:', error)
        throw error
      }
    },

    clearError() {
      this.error = null
    },

    formatPrice(price: number, currency = 'USD') {
      return new Intl.NumberFormat('en-US', {
        style: 'currency',
        currency: currency,
        minimumFractionDigits: 2
      }).format(price / 100)
    },

    formatNumber(num: number) {
      return new Intl.NumberFormat('en-US').format(num)
    },

    async fetchStripeConfig() {
      try {
        // Make public request without auth headers
        const response = await axios.get('/api/v1/stripe/config', {
          headers: {
            'Authorization': undefined  // Explicitly remove auth header for public endpoint
          }
        })
        this.stripePublishableKey = response.data.publishable_key
      } catch (error: any) {
        console.error('Error fetching Stripe config:', error)
      }
    },

    async createCheckoutSession(planType: string) {
      this.loading = true
      this.error = null
      
      try {
        const response = await axios.post('/api/v1/checkout/session', {
          plan_type: planType,
          success_url: `${window.location.origin}/checkout/success?session_id={CHECKOUT_SESSION_ID}`,
          cancel_url: `${window.location.origin}/pricing`
        }, {
          headers: {
            'Authorization': `Bearer ${localStorage.getItem('token')}`
          }
        })
        
        // Redirect to Stripe Checkout
        window.location.href = response.data.checkout_url
        return response.data
      } catch (error: any) {
        this.error = error.response?.data?.error || 'Failed to create checkout session'
        console.error('Error creating checkout session:', error)
        throw error
      } finally {
        this.loading = false
      }
    },

    async createBillingPortalSession() {
      this.loading = true
      this.error = null
      
      try {
        const response = await axios.post('/api/v1/billing/portal', {
          return_url: window.location.origin + '/pricing'
        }, {
          headers: {
            'Authorization': `Bearer ${localStorage.getItem('token')}`
          }
        })
        
        // Redirect to Stripe Billing Portal
        window.location.href = response.data.billing_portal_url
        return response.data
      } catch (error: any) {
        this.error = error.response?.data?.error || 'Failed to create billing portal session'
        console.error('Error creating billing portal session:', error)
        throw error
      } finally {
        this.loading = false
      }
    },

    async handleCheckoutSuccess(sessionId: string) {
      try {
        const response = await axios.get(`/api/v1/checkout/success?session_id=${sessionId}`)
        await this.fetchSubscription() // Refresh subscription
        return response.data
      } catch (error: any) {
        console.error('Error handling checkout success:', error)
        throw error
      }
    }
  }
})
