<script setup lang="ts">
import { useRouter } from 'vue-router'
import UsageWarnings from '@/components/UsageWarnings.vue'

const router = useRouter()

const handleUpgradePlan = () => {
  router.push('/pricing')
}
</script>

<template>
  <div class="min-h-screen relative ">
    <!-- Animated Background -->
    <div class="absolute inset-0  pointer-events-none">
      <div class="absolute -top-40 -right-40 w-96 h-96 gradient-primary rounded-full opacity-10 blur-3xl animate-pulse"></div>
      <div class="absolute -bottom-40 -left-40 w-96 h-96 gradient-secondary rounded-full opacity-10 blur-3xl animate-pulse" style="animation-delay: 2s;"></div>
      <!-- <div class="absolute top-1/2 left-1/2 transform -translate-x-1/2 -translate-y-1/2 w-80 h-80 gradient-success rounded-full opacity-5 blur-3xl animate-pulse" style="animation-delay: 1s;"></div> -->
    </div>

    <div class="relative z-10 space-y-16">
      <!-- Usage Warnings -->
      <div class="fade-in-up">
        <UsageWarnings
          :show-upgrade-prompt="true"
          @upgrade-plan="handleUpgradePlan"
        />
      </div>

      <!-- Hero Section -->
      <div class="text-center space-y-8 py-12 sm:py-16 md:py-20 fade-in-up">
        <div class="space-y-6 sm:space-y-8">
          <div class="space-y-4">
            <div class="flex items-center justify-center space-x-3 mb-4 sm:mb-6">
              <div class="w-3 h-3 bg-green-500 rounded-full animate-pulse"></div>
              <span class="text-xs sm:text-sm font-semibold text-green-600 dark:text-green-400 uppercase tracking-wider">Privacy-First Analytics</span>
            </div>
            <h1 class="text-4xl sm:text-5xl md:text-6xl lg:text-7xl font-black gradient-text leading-tight px-4">
              Analytics That<br class="hidden sm:block"/>Respects Privacy
            </h1>
          </div>
          <p class="text-lg sm:text-xl md:text-2xl text-slate-600 dark:text-slate-400 max-w-4xl mx-auto leading-relaxed px-4">
            Get powerful insights without compromising your users' privacy. GDPR compliant, cookie-less tracking, and lightning-fast performance.
            <span class="block mt-3 sm:mt-4 text-base sm:text-lg md:text-xl font-semibold text-slate-700 dark:text-slate-300">
              🚀 Up to 10,000 page views free forever
            </span>
          </p>
        </div>

        <!-- CTA Buttons -->
        <div class="flex flex-col sm:flex-row gap-4 justify-center items-center pt-6 sm:pt-8 px-4">
          <button
            @click="$router.push('/register')"
            class="btn-modern w-full sm:w-auto px-8 sm:px-10 py-4 sm:py-5 gradient-primary text-white rounded-2xl hover:shadow-glow transition-all duration-300 text-lg sm:text-xl font-bold hover-lift flex items-center justify-center space-x-3"
          >
            <span>Start Free Trial</span>
            <svg class="w-5 h-5 sm:w-6 sm:h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 7l5 5m0 0l-5 5m5-5H6" />
            </svg>
          </button>
        </div>

        <!-- Trust Badges -->
        <div class="flex flex-wrap justify-center items-center gap-4 sm:gap-6 md:gap-8 pt-8 sm:pt-12 opacity-70 px-4">
          <div class="flex items-center space-x-2">
            <svg class="w-4 h-4 sm:w-5 sm:h-5 text-green-500" fill="currentColor" viewBox="0 0 20 20">
              <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd" />
            </svg>
            <span class="text-xs sm:text-sm font-medium text-slate-600 dark:text-slate-400">GDPR Compliant</span>
          </div>
          <div class="flex items-center space-x-2">
            <svg class="w-4 h-4 sm:w-5 sm:h-5 text-green-500" fill="currentColor" viewBox="0 0 20 20">
              <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd" />
            </svg>
            <span class="text-xs sm:text-sm font-medium text-slate-600 dark:text-slate-400">Cookie-less</span>
          </div>
          <div class="flex items-center space-x-2">
            <svg class="w-4 h-4 sm:w-5 sm:h-5 text-green-500" fill="currentColor" viewBox="0 0 20 20">
              <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd" />
            </svg>
            <span class="text-xs sm:text-sm font-medium text-slate-600 dark:text-slate-400">Lightweight Script</span>
          </div>
          <div class="flex items-center space-x-2">
            <svg class="w-4 h-4 sm:w-5 sm:h-5 text-green-500" fill="currentColor" viewBox="0 0 20 20">
              <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd" />
            </svg>
            <span class="text-xs sm:text-sm font-medium text-slate-600 dark:text-slate-400">99.9% Uptime</span>
          </div>
        </div>
      </div>

      <!-- Core Features -->
      <div class="space-y-8 sm:space-y-12 slide-in-right">
        <div class="text-center px-4">
          <h2 class="text-2xl sm:text-3xl md:text-4xl font-bold text-slate-900 dark:text-white mb-4">
            Everything you need to understand your audience
          </h2>
          <p class="text-lg sm:text-xl text-slate-600 dark:text-slate-400 max-w-3xl mx-auto">
            Comprehensive analytics without the complexity. Get insights that matter while keeping your users' data private.
          </p>
        </div>

        <div class="grid grid-cols-1 md:grid-cols-3 gap-6 sm:gap-8 px-4">
          <!-- Privacy First -->
          <div class="glass rounded-2xl p-6 sm:p-8 hover-lift interactive-card group overflow-hidden relative">
            <div class="absolute inset-0 gradient-success opacity-0 group-hover:opacity-5 transition-opacity duration-300"></div>
            <div class="relative z-10 space-y-4">
              <div class="w-12 h-12 sm:w-16 sm:h-16 gradient-success rounded-2xl flex items-center justify-center shadow-glow group-hover:shadow-glow-green transition-all duration-300">
                <svg class="w-6 h-6 sm:w-8 sm:h-8 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z" />
                </svg>
              </div>
              <h3 class="text-xl sm:text-2xl font-bold text-slate-900 dark:text-white">Privacy Protection</h3>
              <p class="text-sm sm:text-base text-slate-600 dark:text-slate-400 leading-relaxed">
                GDPR & CCPA compliant with data anonymization, IP masking, and user consent controls. Your users' privacy is our priority.
              </p>
              <ul class="space-y-2 text-xs sm:text-sm text-slate-500 dark:text-slate-400">
                <li>• No cookies required</li>
                <li>• Data anonymization</li>
                <li>• Right to deletion</li>
                <li>• Transparent privacy policy</li>
              </ul>
            </div>
          </div>

          <!-- Real-time Insights -->
          <div class="glass rounded-2xl p-6 sm:p-8 hover-lift interactive-card group overflow-hidden relative">
            <div class="absolute inset-0 gradient-primary opacity-0 group-hover:opacity-5 transition-opacity duration-300"></div>
            <div class="relative z-10 space-y-4">
              <div class="w-12 h-12 sm:w-16 sm:h-16 gradient-primary rounded-2xl flex items-center justify-center shadow-glow group-hover:shadow-glow-blue transition-all duration-300">
                <svg class="w-6 h-6 sm:w-8 sm:h-8 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 10V3L4 14h7v7l9-11h-7z" />
                </svg>
              </div>
              <h3 class="text-xl sm:text-2xl font-bold text-slate-900 dark:text-white">Lightning Fast</h3>
              <p class="text-sm sm:text-base text-slate-600 dark:text-slate-400 leading-relaxed">
                Sub-second dashboard loading with real-time data updates. Our lightweight script loads faster than Google Analytics.
              </p>
              <ul class="space-y-2 text-xs sm:text-sm text-slate-500 dark:text-slate-400">
                <li>• Real-time visitor tracking</li>
                <li>• Live traffic monitoring</li>
                <li>• Instant data processing</li>
                <li>• CDN-based delivery</li>
              </ul>
            </div>
          </div>

          <!-- Comprehensive Analytics -->
          <div class="glass rounded-2xl p-6 sm:p-8 hover-lift interactive-card group overflow-hidden relative">
            <div class="absolute inset-0 gradient-secondary opacity-0 group-hover:opacity-5 transition-opacity duration-300"></div>
            <div class="relative z-10 space-y-4">
              <div class="w-12 h-12 sm:w-16 sm:h-16 gradient-secondary rounded-2xl flex items-center justify-center shadow-glow group-hover:shadow-glow-purple transition-all duration-300">
                <svg class="w-6 h-6 sm:w-8 sm:h-8 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 19v-6a2 2 0 00-2-2H5a2 2 0 00-2 2v6a2 2 0 002 2h2a2 2 0 002-2zm0 0V9a2 2 0 012-2h2a2 2 0 012 2v10m-6 0a2 2 0 002 2h2a2 2 0 002-2m0 0V5a2 2 0 012-2h2a2 2 0 012 2v14a2 2 0 01-2 2h-2a2 2 0 01-2-2z" />
                </svg>
              </div>
              <h3 class="text-xl sm:text-2xl font-bold text-slate-900 dark:text-white">Complete Insights</h3>
              <p class="text-sm sm:text-base text-slate-600 dark:text-slate-400 leading-relaxed">
                Track everything that matters: page views, user behavior, traffic sources, conversions, and more.
              </p>
              <ul class="space-y-2 text-xs sm:text-sm text-slate-500 dark:text-slate-400">
                <li>• Traffic & behavior analytics</li>
                <li>• Goal & conversion tracking</li>
                <li>• Geographic insights</li>
                <li>• Custom event tracking</li>
              </ul>
            </div>
          </div>
        </div>
      </div>

            <!-- Pricing Preview -->
      <div class="glass rounded-3xl p-6 sm:p-8 md:p-12 text-center space-y-6 sm:space-y-8 fade-in-up border-0 mx-4">
        <h2 class="text-2xl sm:text-3xl md:text-4xl font-bold gradient-text mb-4 sm:mb-6">Simple, Transparent Pricing</h2>

        <div class="grid grid-cols-1 md:grid-cols-2 gap-6 sm:gap-8 max-w-4xl mx-auto">
          <!-- Free Plan -->
          <div class="glass rounded-2xl p-6 sm:p-8 border-2 border-green-500/20 relative overflow-hidden">
            <div class="absolute top-4 right-4">
              <span class="px-3 py-1 bg-green-500/20 text-green-600 dark:text-green-400 text-xs font-semibold rounded-full">
                FREE FOREVER
              </span>
            </div>
            <div class="space-y-4">
              <h3 class="text-xl sm:text-2xl font-bold text-slate-900 dark:text-white">Free Plan</h3>
              <div class="text-3xl sm:text-4xl font-black text-slate-900 dark:text-white">
                $0<span class="text-base sm:text-lg font-normal text-slate-500">/month</span>
              </div>
              <ul class="space-y-3 text-left text-sm sm:text-base text-slate-600 dark:text-slate-400">
                <li class="flex items-center">
                  <svg class="w-4 h-4 sm:w-5 sm:h-5 text-green-500 mr-3 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20">
                    <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd" />
                  </svg>
                  10,000 page views/month
                </li>
                <li class="flex items-center">
                  <svg class="w-4 h-4 sm:w-5 sm:h-5 text-green-500 mr-3 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20">
                    <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd" />
                  </svg>
                  3 websites maximum
                </li>
                <li class="flex items-center">
                  <svg class="w-4 h-4 sm:w-5 sm:h-5 text-green-500 mr-3 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20">
                    <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd" />
                  </svg>
                  Essential analytics
                </li>
                <li class="flex items-center">
                  <svg class="w-4 h-4 sm:w-5 sm:h-5 text-green-500 mr-3 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20">
                    <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd" />
                  </svg>
                  7-day data retention
                </li>
              </ul>
            </div>
          </div>

          <!-- Pro Plan -->
          <div class="glass rounded-2xl p-6 sm:p-8 border-2 border-blue-500 relative overflow-hidden">
            <div class="absolute inset-0 gradient-primary opacity-5"></div>
            <div class="absolute top-4 right-4">
              <span class="px-3 py-1 bg-blue-500 text-white text-xs font-semibold rounded-full">
                MOST POPULAR
              </span>
            </div>
            <div class="relative z-10 space-y-4">
              <h3 class="text-xl sm:text-2xl font-bold text-slate-900 dark:text-white">Pro Plan</h3>
              <div class="text-3xl sm:text-4xl font-black text-slate-900 dark:text-white">
                $19<span class="text-base sm:text-lg font-normal text-slate-500">/month</span>
              </div>
              <ul class="space-y-3 text-left text-sm sm:text-base text-slate-600 dark:text-slate-400">
                <li class="flex items-center">
                  <svg class="w-4 h-4 sm:w-5 sm:h-5 text-blue-500 mr-3 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20">
                    <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd" />
                  </svg>
                  Unlimited page views
                </li>
                <li class="flex items-center">
                  <svg class="w-4 h-4 sm:w-5 sm:h-5 text-blue-500 mr-3 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20">
                    <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd" />
                  </svg>
                  Unlimited websites
                </li>
                <li class="flex items-center">
                  <svg class="w-4 h-4 sm:w-5 sm:h-5 text-blue-500 mr-3 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20">
                    <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd" />
                  </svg>
                  Advanced analytics & funnels
                </li>
                <li class="flex items-center">
                  <svg class="w-4 h-4 sm:w-5 sm:h-5 text-blue-500 mr-3 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20">
                    <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd" />
                  </svg>
                  2-year data retention
                </li>
                <li class="flex items-center">
                  <svg class="w-4 h-4 sm:w-5 sm:h-5 text-blue-500 mr-3 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20">
                    <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd" />
                  </svg>
                  API access & exports
                </li>
              </ul>
            </div>
          </div>
        </div>

        <button
          @click="$router.push('/pricing')"
          class="btn-modern w-full sm:w-auto px-6 sm:px-8 py-3 gradient-primary text-white rounded-xl hover:shadow-glow transition-all duration-300 font-semibold hover-lift"
        >
          View All Plans & Features
        </button>
      </div>

      <!-- Final CTA -->
      <div class="text-center space-y-6 sm:space-y-8 py-12 sm:py-16 md:py-20 pb-16 sm:pb-20 md:pb-24 fade-in-up px-4">
        <h2 class="text-3xl sm:text-4xl md:text-5xl font-bold gradient-text">
          Ready to respect your users' privacy?
        </h2>
        <p class="text-lg sm:text-xl text-slate-600 dark:text-slate-400 max-w-3xl mx-auto">
          Join thousands of websites that choose privacy-first analytics. Get started in under 2 minutes.
        </p>
        <button
          @click="$router.push('/register')"
          class="btn-modern w-full sm:w-auto px-8 sm:px-12 py-4 sm:py-5 gradient-primary text-white rounded-2xl hover:shadow-glow transition-all duration-300 text-lg sm:text-xl font-bold hover-lift inline-flex items-center justify-center space-x-3"
        >
          <span>Start Your Free Trial</span>
          <svg class="w-5 h-5 sm:w-6 sm:h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 7l5 5m0 0l-5 5m5-5H6" />
          </svg>
        </button>
        <p class="text-sm text-slate-500 dark:text-slate-400">
          No credit card required • Setup in 2 minutes • Cancel anytime
        </p>
      </div>
    </div>
  </div>
</template>
