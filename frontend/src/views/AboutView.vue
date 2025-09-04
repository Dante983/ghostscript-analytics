<template>
  <div class="min-h-screen relative ">
    <!-- Animated Background -->
    <div class="absolute inset-0 pointer-events-none">
      <div class="absolute -top-40 -right-40 w-96 h-96 gradient-success rounded-full opacity-10 blur-3xl animate-pulse"></div>
      <div class="absolute -bottom-40 -left-40 w-96 h-96 gradient-primary rounded-full opacity-10 blur-3xl animate-pulse" style="animation-delay: 2s;"></div>
    </div>

    <div class="relative z-10 max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-16 space-y-20">
      <!-- Hero Section -->
      <div class="text-center space-y-8 fade-in-up">
        <div class="space-y-6">
          <div class="flex items-center justify-center space-x-3 mb-6">
            <div class="w-4 h-4 bg-green-500 rounded-full animate-pulse"></div>
            <span class="text-sm font-semibold text-green-600 dark:text-green-400 uppercase tracking-wider">
              About Ghostscript Analytics
            </span>
          </div>
          <h1 class="text-6xl font-black gradient-text leading-tight">
            Privacy-First<br/>Analytics Platform
          </h1>
          <p class="text-2xl text-slate-600 dark:text-slate-400 max-w-4xl mx-auto leading-relaxed">
            We believe powerful analytics shouldn't come at the cost of user privacy.
            Built for the modern web, designed for privacy compliance.
          </p>
        </div>
      </div>

      <!-- Mission Section -->
      <div class="glass rounded-3xl p-12 space-y-8 fade-in-up">
        <div class="text-center">
          <h2 class="text-4xl font-bold gradient-text mb-6">Our Mission</h2>
          <p class="text-xl text-slate-600 dark:text-slate-400 max-w-4xl mx-auto leading-relaxed">
            To provide website owners with comprehensive, accurate analytics while respecting user privacy and complying with global data protection regulations.
          </p>
        </div>

        <div class="grid grid-cols-1 md:grid-cols-3 gap-8 mt-12">
          <!-- Privacy First -->
          <div class="text-center space-y-4">
            <div class="w-16 h-16 gradient-success rounded-2xl flex items-center justify-center mx-auto shadow-glow">
              <svg class="w-8 h-8 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z" />
              </svg>
            </div>
            <h3 class="text-xl font-bold text-slate-900 dark:text-white">Privacy by Design</h3>
            <p class="text-slate-600 dark:text-slate-400">
              Built from the ground up with privacy in mind. No cookies, no personal data collection, full GDPR compliance.
            </p>
          </div>

          <!-- Performance -->
          <div class="text-center space-y-4">
            <div class="w-16 h-16 gradient-primary rounded-2xl flex items-center justify-center mx-auto shadow-glow">
              <svg class="w-8 h-8 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 10V3L4 14h7v7l9-11h-7z" />
              </svg>
            </div>
            <h3 class="text-xl font-bold text-slate-900 dark:text-white">Lightning Performance</h3>
            <p class="text-slate-600 dark:text-slate-400">
              Lightweight script, real-time data, sub-second loading. Faster than Google Analytics with better accuracy.
            </p>
          </div>

          <!-- Transparency -->
          <div class="text-center space-y-4">
            <div class="w-16 h-16 gradient-secondary rounded-2xl flex items-center justify-center mx-auto shadow-glow">
              <svg class="w-8 h-8 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z" />
              </svg>
            </div>
            <h3 class="text-xl font-bold text-slate-900 dark:text-white">Full Transparency</h3>
            <p class="text-slate-600 dark:text-slate-400">
              Open-source tracking script, clear privacy policy, no hidden data collection or third-party sharing.
            </p>
          </div>
        </div>
      </div>

      <!-- Privacy Commitment -->
      <div class="glass rounded-3xl p-12 space-y-8 fade-in-up border-2 border-green-500/20">
        <div class="text-center">
          <h2 class="text-4xl font-bold gradient-text mb-6">Our Privacy Commitment</h2>
          <p class="text-xl text-slate-600 dark:text-slate-400 max-w-4xl mx-auto leading-relaxed">
            We take privacy seriously. Here's exactly what we do and don't do with your data.
          </p>
        </div>

        <div class="grid grid-cols-1 md:grid-cols-2 gap-8">
          <!-- What We Do -->
          <div class="space-y-6">
            <h3 class="text-2xl font-bold text-green-600 dark:text-green-400 flex items-center">
              <svg class="w-6 h-6 mr-3" fill="currentColor" viewBox="0 0 20 20">
                <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd" />
              </svg>
              What We Do
            </h3>
            <ul class="space-y-3 text-slate-600 dark:text-slate-400">
              <li class="flex items-start">
                <svg class="w-5 h-5 text-green-500 mr-3 mt-0.5" fill="currentColor" viewBox="0 0 20 20">
                  <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd" />
                </svg>
                Anonymize all visitor data immediately
              </li>
              <li class="flex items-start">
                <svg class="w-5 h-5 text-green-500 mr-3 mt-0.5" fill="currentColor" viewBox="0 0 20 20">
                  <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd" />
                </svg>
                Mask IP addresses to protect identity
              </li>
              <li class="flex items-start">
                <svg class="w-5 h-5 text-green-500 mr-3 mt-0.5" fill="currentColor" viewBox="0 0 20 20">
                  <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd" />
                </svg>
                Provide full GDPR & CCPA compliance
              </li>
              <li class="flex items-start">
                <svg class="w-5 h-5 text-green-500 mr-3 mt-0.5" fill="currentColor" viewBox="0 0 20 20">
                  <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd" />
                </svg>
                Offer data deletion upon request
              </li>
              <li class="flex items-start">
                <svg class="w-5 h-5 text-green-500 mr-3 mt-0.5" fill="currentColor" viewBox="0 0 20 20">
                  <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd" />
                </svg>
                Maintain transparent privacy policies
              </li>
            </ul>
          </div>

          <!-- What We Don't Do! -->
          <div class="space-y-6">
            <h3 class="text-2xl font-bold text-red-600 dark:text-red-400 flex items-center">
              <svg class="w-6 h-6 mr-3" fill="currentColor" viewBox="0 0 20 20">
                <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clip-rule="evenodd" />
              </svg>
              What We Never Do
            </h3>
            <ul class="space-y-3 text-slate-600 dark:text-slate-400">
              <li class="flex items-start">
                <svg class="w-5 h-5 text-red-500 mr-3 mt-0.5" fill="currentColor" viewBox="0 0 20 20">
                  <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clip-rule="evenodd" />
                </svg>
                Use cookies or fingerprinting
              </li>
              <li class="flex items-start">
                <svg class="w-5 h-5 text-red-500 mr-3 mt-0.5" fill="currentColor" viewBox="0 0 20 20">
                  <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clip-rule="evenodd" />
                </svg>
                Sell or share data with third parties
              </li>
              <li class="flex items-start">
                <svg class="w-5 h-5 text-red-500 mr-3 mt-0.5" fill="currentColor" viewBox="0 0 20 20">
                  <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clip-rule="evenodd" />
                </svg>
                Track users across different websites
              </li>
              <li class="flex items-start">
                <svg class="w-5 h-5 text-red-500 mr-3 mt-0.5" fill="currentColor" viewBox="0 0 20 20">
                  <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clip-rule="evenodd" />
                </svg>
                Collect personal information
              </li>
              <li class="flex items-start">
                <svg class="w-5 h-5 text-red-500 mr-3 mt-0.5" fill="currentColor" viewBox="0 0 20 20">
                  <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clip-rule="evenodd" />
                </svg>
                Store data longer than necessary
              </li>
            </ul>
          </div>
        </div>
      </div>

      <!-- CTA Section -->
      <div class="text-center space-y-8 py-16 pb-24 fade-in-up">
        <h2 class="text-5xl font-bold gradient-text">
          Ready to try privacy-first analytics?
        </h2>
        <p class="text-xl text-slate-600 dark:text-slate-400 max-w-3xl mx-auto">
          Join thousands of websites that trust Ghostscript Analytics for accurate, privacy-compliant insights.
        </p>
        <div class="flex flex-col sm:flex-row gap-4 justify-center items-center">
          <router-link
            to="/register"
            class="btn-modern px-12 py-5 gradient-primary text-white rounded-2xl hover:shadow-glow transition-all duration-300 text-xl font-bold hover-lift inline-flex items-center space-x-3"
          >
            <span>Start Free Trial</span>
            <svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 7l5 5m0 0l-5 5m5-5H6" />
            </svg>
          </router-link>
          <router-link
            to="/pricing"
            class="px-12 py-5 text-xl font-semibold text-slate-700 dark:text-slate-300 glass rounded-2xl hover:shadow-medium transition-all duration-300 hover-lift"
          >
            View Pricing
          </router-link>
        </div>
        <p class="text-sm text-slate-500 dark:text-slate-400">
          10,000 page views free forever • No credit card required • Setup in 2 minutes
        </p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
// This page is static content, no additional script needed
</script>
