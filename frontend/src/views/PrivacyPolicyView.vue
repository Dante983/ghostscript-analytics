<template>
  <div class="min-h-screen">
    <!-- Animated Background Elements -->
    <div class="absolute inset-0 pointer-events-none">
      <div class="absolute -top-40 -right-40 w-96 h-96 gradient-secondary rounded-full opacity-10 blur-3xl animate-pulse"></div>
      <div class="absolute -bottom-40 -left-40 w-80 h-80 gradient-primary rounded-full opacity-5 blur-3xl animate-pulse" style="animation-delay: 2s;"></div>
    </div>

    <!-- Main Content -->
    <main class="relative z-10 max-w-4xl mx-auto px-4 sm:px-6 lg:px-8 py-12">
      <!-- Header Section -->
      <div class="text-center mb-12 fade-in-up">
        <h1 class="text-4xl font-bold gradient-text mb-6">
          Privacy Policy
        </h1>
        <p class="text-xl text-slate-600 dark:text-slate-400 max-w-2xl mx-auto">
          Your privacy is important to us. Here's how we handle your data.
        </p>
        <div class="mt-6 inline-flex items-center px-4 py-2 bg-slate-100 dark:bg-slate-800 rounded-full text-sm text-slate-600 dark:text-slate-400">
          <span class="w-2 h-2 bg-green-500 rounded-full mr-2 animate-pulse"></span>
          Last Updated: {{ lastUpdated }}
        </div>
      </div>

      <!-- Privacy Policy Content -->
      <div class="glass dark:glass-dark rounded-2xl p-8 shadow-large fade-in-up">
        <div class="prose prose-slate dark:prose-invert max-w-none">
          
          <!-- Introduction -->
          <div class="mb-8 p-6 bg-gradient-to-r from-blue-50/50 to-indigo-50/50 dark:from-slate-800/50 dark:to-slate-700/50 rounded-xl border border-blue-200/50 dark:border-blue-800/50">
            <h2 class="text-2xl font-bold text-slate-900 dark:text-white mb-4 flex items-center">
              <div class="w-8 h-8 bg-blue-500/20 rounded-lg flex items-center justify-center mr-3">
                <span class="text-blue-600 dark:text-blue-400 text-lg">📜</span>
              </div>
              Introduction
            </h2>
            <p class="text-slate-700 dark:text-slate-300 leading-relaxed">
              Welcome to <strong>Ghostscript Analytics</strong>. We are committed to protecting your privacy and handling your data in an open and transparent manner. This Privacy Policy ("Policy") explains how we collect, use, disclose, and safeguard your information when you use our website and services (collectively, the "Platform").
            </p>
            <p class="text-slate-700 dark:text-slate-300 leading-relaxed mt-4">
              By using our Platform, you consent to the data practices described in this Policy. If you do not agree with the terms of this Policy, please do not access or use our Service.
            </p>
          </div>

          <!-- Information We Collect -->
          <div class="mb-8 p-6 bg-gradient-to-r from-green-50/50 to-emerald-50/50 dark:from-slate-800/50 dark:to-slate-700/50 rounded-xl border border-green-200/50 dark:border-green-800/50">
            <h2 class="text-2xl font-bold text-slate-900 dark:text-white mb-4 flex items-center">
              <div class="w-8 h-8 bg-green-500/20 rounded-lg flex items-center justify-center mr-3">
                <span class="text-green-600 dark:text-green-400 text-lg">📦</span>
              </div>
              Information We Collect
            </h2>
            <p class="text-slate-700 dark:text-slate-300 leading-relaxed">
              We collect information that you provide directly to us and information that is automatically collected when you use our Service.
            </p>
            <h3 class="text-lg font-semibold text-slate-800 dark:text-slate-200 mt-4">Personal Data You Provide:</h3>
            <ul class="mt-2 space-y-2 text-slate-700 dark:text-slate-300">
              <li class="flex items-start">
                <span class="w-2 h-2 bg-green-500 rounded-full mt-2 mr-3 flex-shrink-0"></span>
                <strong>Account Information:</strong> When you register, we collect your name, email address, and password.
              </li>
              <li class="flex items-start">
                <span class="w-2 h-2 bg-green-500 rounded-full mt-2 mr-3 flex-shrink-0"></span>
                <strong>Billing Information:</strong> For paid plans, we collect payment details through our secure payment processor (Paddle).
              </li>
            </ul>
            <h3 class="text-lg font-semibold text-slate-800 dark:text-slate-200 mt-4">Data We Collect Automatically:</h3>
            <ul class="mt-2 space-y-2 text-slate-700 dark:text-slate-300">
              <li class="flex items-start">
                <span class="w-2 h-2 bg-green-500 rounded-full mt-2 mr-3 flex-shrink-0"></span>
                <strong>Usage Data:</strong> We collect metadata, log files, and other usage data when you interact with our Platform.
              </li>
              <li class="flex items-start">
                <span class="w-2 h-2 bg-green-500 rounded-full mt-2 mr-3 flex-shrink-0"></span>
                <strong>Cookies and Tracking:</strong> We use cookies to operate and administer our site and improve your experience.
              </li>
            </ul>
          </div>

          <!-- How We Use Your Information -->
          <div class="mb-8 p-6 bg-gradient-to-r from-purple-50/50 to-pink-50/50 dark:from-slate-800/50 dark:to-slate-700/50 rounded-xl border border-purple-200/50 dark:border-purple-800/50">
            <h2 class="text-2xl font-bold text-slate-900 dark:text-white mb-4 flex items-center">
              <div class="w-8 h-8 bg-purple-500/20 rounded-lg flex items-center justify-center mr-3">
                <span class="text-purple-600 dark:text-purple-400 text-lg">⚙️</span>
              </div>
              How We Use Your Information
            </h2>
            <p class="text-slate-700 dark:text-slate-300 leading-relaxed">
              We use the information we collect for various purposes, including to:
            </p>
            <ul class="mt-4 space-y-2 text-slate-700 dark:text-slate-300">
              <li class="flex items-start">
                <span class="w-2 h-2 bg-purple-500 rounded-full mt-2 mr-3 flex-shrink-0"></span>
                Provide, operate, and maintain our Service
              </li>
              <li class="flex items-start">
                <span class="w-2 h-2 bg-purple-500 rounded-full mt-2 mr-3 flex-shrink-0"></span>
                Process and manage payments and subscriptions
              </li>
              <li class="flex items-start">
                <span class="w-2 h-2 bg-purple-500 rounded-full mt-2 mr-3 flex-shrink-0"></span>
                Improve, personalize, and expand our Service
              </li>
              <li class="flex items-start">
                <span class="w-2 h-2 bg-purple-500 rounded-full mt-2 mr-3 flex-shrink-0"></span>
                Communicate with you, including for customer service and marketing
              </li>
               <li class="flex items-start">
                <span class="w-2 h-2 bg-purple-500 rounded-full mt-2 mr-3 flex-shrink-0"></span>
                Enforce our terms, conditions, and policies
              </li>
            </ul>
          </div>

          <!-- Data Sharing and Disclosure -->
          <div class="mb-8 p-6 bg-gradient-to-r from-orange-50/50 to-amber-50/50 dark:from-slate-800/50 dark:to-slate-700/50 rounded-xl border border-orange-200/50 dark:border-orange-800/50">
            <h2 class="text-2xl font-bold text-slate-900 dark:text-white mb-4 flex items-center">
              <div class="w-8 h-8 bg-orange-500/20 rounded-lg flex items-center justify-center mr-3">
                <span class="text-orange-600 dark:text-orange-400 text-lg">🤝</span>
              </div>
              Data Sharing and Disclosure
            </h2>
            <p class="text-slate-700 dark:text-slate-300 leading-relaxed">
              We do not sell your personal data. We may share your information in the following situations:
            </p>
            <ul class="mt-4 space-y-2 text-slate-700 dark:text-slate-300">
              <li class="flex items-start">
                <span class="w-2 h-2 bg-orange-500 rounded-full mt-2 mr-3 flex-shrink-0"></span>
                <strong>Service Providers:</strong> With third-party vendors who perform services for us, such as payment processing and hosting.
              </li>
              <li class="flex items-start">
                <span class="w-2 h-2 bg-orange-500 rounded-full mt-2 mr-3 flex-shrink-0"></span>
                <strong>Legal Compliance:</strong> If required by law or in response to valid requests by public authorities.
              </li>
              <li class="flex items-start">
                <span class="w-2 h-2 bg-orange-500 rounded-full mt-2 mr-3 flex-shrink-0"></span>
                <strong>Business Transfers:</strong> In connection with any merger, sale of company assets, or acquisition.
              </li>
            </ul>
          </div>

          <!-- Data Security -->
          <div class="mb-8 p-6 bg-gradient-to-r from-indigo-50/50 to-blue-50/50 dark:from-slate-800/50 dark:to-slate-700/50 rounded-xl border border-indigo-200/50 dark:border-indigo-800/50">
            <h2 class="text-2xl font-bold text-slate-900 dark:text-white mb-4 flex items-center">
              <div class="w-8 h-8 bg-indigo-500/20 rounded-lg flex items-center justify-center mr-3">
                <span class="text-indigo-600 dark:text-indigo-400 text-lg">🛡️</span>
              </div>
              Data Security
            </h2>
            <p class="text-slate-700 dark:text-slate-300 leading-relaxed">
              We implement a variety of security measures to maintain the safety of your personal information. All sensitive information you supply is encrypted via Transport Layer Security (TLS) technology. However, no method of transmission over the Internet is 100% secure.
            </p>
          </div>

          <!-- Your Data Protection Rights -->
          <div class="mb-8 p-6 bg-gradient-to-r from-emerald-50/50 to-teal-50/50 dark:from-slate-800/50 dark:to-slate-700/50 rounded-xl border border-emerald-200/50 dark:border-emerald-800/50">
            <h2 class="text-2xl font-bold text-slate-900 dark:text-white mb-4 flex items-center">
              <div class="w-8 h-8 bg-emerald-500/20 rounded-lg flex items-center justify-center mr-3">
                <span class="text-emerald-600 dark:text-emerald-400 text-lg">🌍</span>
              </div>
              Your Data Protection Rights (GDPR & CCPA)
            </h2>
            <p class="text-slate-700 dark:text-slate-300 leading-relaxed">
              Depending on your location, you may have the following rights regarding your personal data:
            </p>
            <ul class="mt-4 space-y-2 text-slate-700 dark:text-slate-300">
              <li class="flex items-start">
                <span class="w-2 h-2 bg-emerald-500 rounded-full mt-2 mr-3 flex-shrink-0"></span>
                The right to access, update, or delete the information we have on you.
              </li>
              <li class="flex items-start">
                <span class="w-2 h-2 bg-emerald-500 rounded-full mt-2 mr-3 flex-shrink-0"></span>
                The right of rectification.
              </li>
              <li class="flex items-start">
                <span class="w-2 h-2 bg-emerald-500 rounded-full mt-2 mr-3 flex-shrink-0"></span>
                The right to object to processing.
              </li>
              <li class="flex items-start">
                <span class="w-2 h-2 bg-emerald-500 rounded-full mt-2 mr-3 flex-shrink-0"></span>
                The right to data portability.
              </li>
            </ul>
          </div>

          <!-- Changes to This Policy -->
          <div class="mb-8 p-6 bg-gradient-to-r from-amber-50/50 to-yellow-50/50 dark:from-slate-800/50 dark:to-slate-700/50 rounded-xl border border-amber-200/50 dark:border-amber-800/50">
            <h2 class="text-2xl font-bold text-slate-900 dark:text-white mb-4 flex items-center">
              <div class="w-8 h-8 bg-amber-500/20 rounded-lg flex items-center justify-center mr-3">
                <span class="text-amber-600 dark:text-amber-400 text-lg">🔄</span>
              </div>
              Changes to This Privacy Policy
            </h2>
            <p class="text-slate-700 dark:text-slate-300 leading-relaxed">
              We may update our Privacy Policy from time to time. We will notify you of any changes by posting the new Privacy Policy on this page and updating the "Last Updated" date. You are advised to review this Privacy Policy periodically for any changes.
            </p>
          </div>

          <!-- Contact Information -->
          <div class="p-6 bg-gradient-to-r from-blue-50/50 to-indigo-50/50 dark:from-slate-800/50 dark:to-slate-700/50 rounded-xl border border-blue-200/50 dark:border-blue-800/50">
            <h2 class="text-2xl font-bold text-slate-900 dark:text-white mb-4 flex items-center">
              <div class="w-8 h-8 bg-blue-500/20 rounded-lg flex items-center justify-center mr-3">
                <span class="text-blue-600 dark:text-blue-400 text-lg">✉️</span>
              </div>
              Contact Us
            </h2>
            <p class="text-slate-700 dark:text-slate-300 leading-relaxed mb-4">
              If you have any questions about this Privacy Policy, please contact us:
            </p>
            <div class="p-4 bg-white/50 dark:bg-slate-800/50 rounded-lg border border-blue-200/50 dark:border-blue-800/50">
              <h3 class="font-semibold text-slate-900 dark:text-white mb-2">Email Support</h3>
              <p class="text-blue-600 dark:text-blue-400">privacy@ghostscript.com</p>
            </div>
          </div>

        </div>
      </div>

      <!-- Footer Note -->
      <div class="text-center mt-8 fade-in-up">
        <p class="text-slate-500 dark:text-slate-400 text-sm">
          Your continued use of our service signifies your acceptance of this Privacy Policy.
        </p>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'

const lastUpdated = ref('August 31, 2025')
</script>

<style scoped>
/* Enhanced prose styling for better readability */
.prose {
  color: var(--color-text-primary);
}

.prose h2 {
  color: var(--color-text-primary);
  font-weight: 700;
  margin-top: 2rem;
  margin-bottom: 1rem;
}

.prose p {
  margin-bottom: 1rem;
  line-height: 1.7;
}

.prose ul {
  margin-bottom: 1rem;
}

.prose li {
  margin-bottom: 0.5rem;
}

/* Custom animations */
.fade-in-up {
  animation: fadeInUp 0.8s ease-out forwards;
}

@keyframes fadeInUp {
  from {
    opacity: 0;
    transform: translateY(30px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

/* Enhanced glass morphism */
.glass {
  background: rgba(255, 255, 255, 0.7);
  backdrop-filter: blur(20px);
  border: 1px solid rgba(255, 255, 255, 0.3);
}

.dark .glass-dark {
  background: rgba(15, 23, 42, 0.8);
  backdrop-filter: blur(20px);
  border: 1px solid rgba(255, 255, 255, 0.1);
}

/* Responsive design */
@media (max-width: 768px) {
  .prose h2 {
    font-size: 1.5rem;
  }
  
  .prose p {
    font-size: 0.95rem;
  }
}
</style>
