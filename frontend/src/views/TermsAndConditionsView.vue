<template>
  <div class="min-h-screen">
    <!-- Animated Background Elements -->
    <div class="absolute inset-0 pointer-events-none">
      <div class="absolute -top-40 -right-40 w-96 h-96 gradient-secondary rounded-full opacity-10 blur-3xl animate-pulse"></div>
      <div class="absolute -bottom-40 -left-40 w-80 h-80 gradient-primary rounded-full opacity-5 blur-3xl animate-pulse" style="animation-delay: 2s;"></div>
    </div>

    <!-- Main Content -->
    <main class="relative z-10 max-w-4xl mx-auto px-4 sm:px-6 lg:px-8 py-8 sm:py-12">
      <!-- Header Section -->
      <div class="text-center mb-8 sm:mb-12 fade-in-up">
        <h1 class="text-3xl sm:text-4xl font-bold gradient-text mb-4 sm:mb-6">
          Terms and Conditions
        </h1>
        <p class="text-lg sm:text-xl text-slate-600 dark:text-slate-400 max-w-2xl mx-auto px-4">
          Please read these terms carefully before using Clickalytic Analytics
        </p>
        <div class="mt-4 sm:mt-6 inline-flex items-center px-3 sm:px-4 py-2 bg-slate-100 dark:bg-slate-800 rounded-full text-xs sm:text-sm text-slate-600 dark:text-slate-400">
          <span class="w-2 h-2 bg-blue-500 rounded-full mr-2 animate-pulse"></span>
          Last Updated: {{ lastUpdated }}
        </div>
      </div>

      <!-- Terms Content -->
      <div class="glass dark:glass-dark rounded-2xl p-4 sm:p-6 lg:p-8 shadow-large fade-in-up">
        <div class="prose prose-slate dark:prose-invert max-w-none">

          <!-- Introduction -->
          <div class="mb-6 sm:mb-8 p-4 sm:p-6 bg-gradient-to-r from-blue-50/50 to-indigo-50/50 dark:from-slate-800/50 dark:to-slate-700/50 rounded-xl border border-blue-200/50 dark:border-blue-800/50">
            <h2 class="text-xl sm:text-2xl font-bold text-slate-900 dark:text-white mb-3 sm:mb-4 flex items-center">
              <div class="w-6 h-6 sm:w-8 sm:h-8 bg-blue-500/20 rounded-lg flex items-center justify-center mr-2 sm:mr-3">
                <span class="text-blue-600 dark:text-blue-400 text-base sm:text-lg">📋</span>
              </div>
              Agreement to Terms
            </h2>
            <p class="text-sm sm:text-base text-slate-700 dark:text-slate-300 leading-relaxed">
              Welcome to <strong>Clickalytic Analytics</strong> ("Service," "we," "us," or "our"). These Terms and Conditions ("Terms") govern your access to and use of our website analytics and tracking services, including our website at clickalytic.com and any related applications, APIs, and services (collectively, the "Platform").
            </p>
            <p class="text-sm sm:text-base text-slate-700 dark:text-slate-300 leading-relaxed mt-3 sm:mt-4">
              By accessing or using our Platform, you agree to be bound by these Terms. If you disagree with any part of these Terms, you may not access or use our Service. These Terms apply to all visitors, users, and others who access or use the Service.
            </p>
          </div>

          <!-- Service Description -->
          <div class="mb-6 sm:mb-8 p-4 sm:p-6 bg-gradient-to-r from-green-50/50 to-emerald-50/50 dark:from-slate-800/50 dark:to-slate-700/50 rounded-xl border border-green-200/50 dark:border-green-800/50">
            <h2 class="text-xl sm:text-2xl font-bold text-slate-900 dark:text-white mb-3 sm:mb-4 flex items-center">
              <div class="w-6 h-6 sm:w-8 sm:h-8 bg-green-500/20 rounded-lg flex items-center justify-center mr-2 sm:mr-3">
                <span class="text-green-600 dark:text-green-400 text-base sm:text-lg">📊</span>
              </div>
              Service Description
            </h2>
            <p class="text-sm sm:text-base text-slate-700 dark:text-slate-300 leading-relaxed">
              Clickalytic Analytics provides website analytics, user tracking, performance monitoring, and data insights services. Our Platform includes:
            </p>
            <ul class="mt-3 sm:mt-4 space-y-2 text-sm sm:text-base text-slate-700 dark:text-slate-300">
              <li class="flex items-start">
                <span class="w-2 h-2 bg-green-500 rounded-full mt-2 mr-2 sm:mr-3 flex-shrink-0"></span>
                Real-time website analytics and visitor tracking
              </li>
              <li class="flex items-start">
                <span class="w-2 h-2 bg-green-500 rounded-full mt-2 mr-2 sm:mr-3 flex-shrink-0"></span>
                Performance monitoring and optimization insights
              </li>
              <li class="flex items-start">
                <span class="w-2 h-2 bg-green-500 rounded-full mt-2 mr-2 sm:mr-3 flex-shrink-0"></span>
                User behavior analysis and conversion tracking
              </li>
              <li class="flex items-start">
                <span class="w-2 h-2 bg-green-500 rounded-full mt-2 mr-2 sm:mr-3 flex-shrink-0"></span>
                Custom reporting and data visualization tools
              </li>
            </ul>
          </div>

          <!-- User Accounts and Registration -->
          <div class="mb-6 sm:mb-8 p-4 sm:p-6 bg-gradient-to-r from-purple-50/50 to-pink-50/50 dark:from-slate-800/50 dark:to-slate-700/50 rounded-xl border border-purple-200/50 dark:border-purple-800/50">
            <h2 class="text-xl sm:text-2xl font-bold text-slate-900 dark:text-white mb-3 sm:mb-4 flex items-center">
              <div class="w-6 h-6 sm:w-8 sm:h-8 bg-purple-500/20 rounded-lg flex items-center justify-center mr-2 sm:mr-3">
                <span class="text-purple-600 dark:text-purple-400 text-base sm:text-lg">👤</span>
              </div>
              User Accounts and Registration
            </h2>
            <p class="text-sm sm:text-base text-slate-700 dark:text-slate-300 leading-relaxed">
              To access certain features of our Service, you must create an account. You agree to:
            </p>
            <ul class="mt-3 sm:mt-4 space-y-2 text-sm sm:text-base text-slate-700 dark:text-slate-300">
              <li class="flex items-start">
                <span class="w-2 h-2 bg-purple-500 rounded-full mt-2 mr-2 sm:mr-3 flex-shrink-0"></span>
                Provide accurate, current, and complete information during registration
              </li>
              <li class="flex items-start">
                <span class="w-2 h-2 bg-purple-500 rounded-full mt-2 mr-2 sm:mr-3 flex-shrink-0"></span>
                Maintain and promptly update your account information
              </li>
              <li class="flex items-start">
                <span class="w-2 h-2 bg-purple-500 rounded-full mt-2 mr-2 sm:mr-3 flex-shrink-0"></span>
                Maintain the security of your account credentials
              </li>
              <li class="flex items-start">
                <span class="w-2 h-2 bg-purple-500 rounded-full mt-2 mr-2 sm:mr-3 flex-shrink-0"></span>
                Accept responsibility for all activities under your account
              </li>
            </ul>
            <p class="text-sm sm:text-base text-slate-700 dark:text-slate-300 leading-relaxed mt-3 sm:mt-4">
              We reserve the right to suspend or terminate accounts that violate these Terms or engage in fraudulent or abusive behavior.
            </p>
          </div>

          <!-- Acceptable Use Policy -->
          <div class="mb-6 sm:mb-8 p-4 sm:p-6 bg-gradient-to-r from-orange-50/50 to-amber-50/50 dark:from-slate-800/50 dark:to-slate-700/50 rounded-xl border border-orange-200/50 dark:border-orange-800/50">
            <h2 class="text-xl sm:text-2xl font-bold text-slate-900 dark:text-white mb-3 sm:mb-4 flex items-center">
              <div class="w-6 h-6 sm:w-8 sm:h-8 bg-orange-500/20 rounded-lg flex items-center justify-center mr-2 sm:mr-3">
                <span class="text-orange-600 dark:text-orange-400 text-base sm:text-lg">✅</span>
              </div>
              Acceptable Use Policy
            </h2>
            <p class="text-sm sm:text-base text-slate-700 dark:text-slate-300 leading-relaxed">
              You agree to use our Service only for lawful purposes and in accordance with these Terms. You agree NOT to:
            </p>
            <ul class="mt-3 sm:mt-4 space-y-2 text-sm sm:text-base text-slate-700 dark:text-slate-300">
              <li class="flex items-start">
                <span class="w-2 h-2 bg-red-500 rounded-full mt-2 mr-2 sm:mr-3 flex-shrink-0"></span>
                Use the Service to track websites without proper consent or legal authority
              </li>
              <li class="flex items-start">
                <span class="w-2 h-2 bg-red-500 rounded-full mt-2 mr-2 sm:mr-3 flex-shrink-0"></span>
                Attempt to reverse engineer, decompile, or disassemble our Platform
              </li>
              <li class="flex items-start">
                <span class="w-2 h-2 bg-red-500 rounded-full mt-2 mr-2 sm:mr-3 flex-shrink-0"></span>
                Introduce viruses, malware, or other harmful code to our systems
              </li>
              <li class="flex items-start">
                <span class="w-2 h-2 bg-red-500 rounded-full mt-2 mr-2 sm:mr-3 flex-shrink-0"></span>
                Use automated systems to access our Service in violation of rate limits
              </li>
              <li class="flex items-start">
                <span class="w-2 h-2 bg-red-500 rounded-full mt-2 mr-2 sm:mr-3 flex-shrink-0"></span>
                Collect or store personal data in violation of applicable privacy laws
              </li>
            </ul>
          </div>

          <!-- Data Privacy and Compliance -->
          <div class="mb-6 sm:mb-8 p-4 sm:p-6 bg-gradient-to-r from-indigo-50/50 to-blue-50/50 dark:from-slate-800/50 dark:to-slate-700/50 rounded-xl border border-indigo-200/50 dark:border-indigo-800/50">
            <h2 class="text-xl sm:text-2xl font-bold text-slate-900 dark:text-white mb-3 sm:mb-4 flex items-center">
              <div class="w-6 h-6 sm:w-8 sm:h-8 bg-indigo-500/20 rounded-lg flex items-center justify-center mr-2 sm:mr-3">
                <span class="text-indigo-600 dark:text-indigo-400 text-base sm:text-lg">🔒</span>
              </div>
              Data Privacy and Compliance
            </h2>
            <p class="text-sm sm:text-base text-slate-700 dark:text-slate-300 leading-relaxed">
              As a data analytics service, we are committed to protecting privacy and ensuring compliance with applicable data protection laws:
            </p>
            <ul class="mt-3 sm:mt-4 space-y-2 text-sm sm:text-base text-slate-700 dark:text-slate-300">
              <li class="flex items-start">
                <span class="w-2 h-2 bg-indigo-500 rounded-full mt-2 mr-2 sm:mr-3 flex-shrink-0"></span>
                You must obtain proper consent for any tracking implemented on your websites
              </li>
              <li class="flex items-start">
                <span class="w-2 h-2 bg-indigo-500 rounded-full mt-2 mr-2 sm:mr-3 flex-shrink-0"></span>
                You are responsible for ensuring your use of our Service complies with GDPR, CCPA, and other applicable privacy laws
              </li>
              <li class="flex items-start">
                <span class="w-2 h-2 bg-indigo-500 rounded-full mt-2 mr-2 sm:mr-3 flex-shrink-0"></span>
                We process data in accordance with our Privacy Policy and applicable data protection regulations
              </li>
              <li class="flex items-start">
                <span class="w-2 h-2 bg-indigo-500 rounded-full mt-2 mr-2 sm:mr-3 flex-shrink-0"></span>
                You must provide clear privacy notices to your website visitors about data collection
              </li>
            </ul>
            <p class="text-sm sm:text-base text-slate-700 dark:text-slate-300 leading-relaxed mt-3 sm:mt-4">
              Our Privacy Policy, which is incorporated into these Terms, explains how we collect, use, and protect your data.
            </p>
          </div>

          <!-- Subscription and Billing -->
          <div class="mb-6 sm:mb-8 p-4 sm:p-6 bg-gradient-to-r from-emerald-50/50 to-teal-50/50 dark:from-slate-800/50 dark:to-slate-700/50 rounded-xl border border-emerald-200/50 dark:border-emerald-800/50">
            <h2 class="text-xl sm:text-2xl font-bold text-slate-900 dark:text-white mb-3 sm:mb-4 flex items-center">
              <div class="w-6 h-6 sm:w-8 sm:h-8 bg-emerald-500/20 rounded-lg flex items-center justify-center mr-2 sm:mr-3">
                <span class="text-emerald-600 dark:text-emerald-400 text-base sm:text-lg">💳</span>
              </div>
              Subscription and Billing
            </h2>
            <p class="text-sm sm:text-base text-slate-700 dark:text-slate-300 leading-relaxed">
              Our Service offers various subscription plans with different features and usage limits:
            </p>
            <ul class="mt-3 sm:mt-4 space-y-2 text-sm sm:text-base text-slate-700 dark:text-slate-300">
              <li class="flex items-start">
                <span class="w-2 h-2 bg-emerald-500 rounded-full mt-2 mr-2 sm:mr-3 flex-shrink-0"></span>
                Subscription fees are billed in advance on a recurring basis
              </li>
              <li class="flex items-start">
                <span class="w-2 h-2 bg-emerald-500 rounded-full mt-2 mr-2 sm:mr-3 flex-shrink-0"></span>
                You may upgrade, downgrade, or cancel your subscription at any time
              </li>
              <li class="flex items-start">
                <span class="w-2 h-2 bg-emerald-500 rounded-full mt-2 mr-2 sm:mr-3 flex-shrink-0"></span>
                Refunds are provided in accordance with our refund policy
              </li>
              <li class="flex items-start">
                <span class="w-2 h-2 bg-emerald-500 rounded-full mt-2 mr-2 sm:mr-3 flex-shrink-0"></span>
                We reserve the right to modify pricing with 30 days' notice
              </li>
            </ul>
          </div>

          <!-- Refund Policy -->
          <div class="mb-6 sm:mb-8 p-4 sm:p-6 bg-gradient-to-r from-cyan-50/50 to-blue-50/50 dark:from-slate-800/50 dark:to-slate-700/50 rounded-xl border border-cyan-200/50 dark:border-cyan-800/50">
            <h2 class="text-xl sm:text-2xl font-bold text-slate-900 dark:text-white mb-3 sm:mb-4 flex items-center">
              <div class="w-6 h-6 sm:w-8 sm:h-8 bg-cyan-500/20 rounded-lg flex items-center justify-center mr-2 sm:mr-3">
                <span class="text-cyan-600 dark:text-cyan-400 text-base sm:text-lg">💵</span>
              </div>
              Refund Policy
            </h2>
            <p class="text-sm sm:text-base text-slate-700 dark:text-slate-300 leading-relaxed">
              We offer a 14-day money-back guarantee on all our paid plans. If you are not satisfied
              with our service, you can request a full refund within 14 days of your purchase. To
              request a refund, please contact our support team at billing@clickalytic.com.
            </p>
          </div>

          <!-- Intellectual Property -->
          <div class="mb-6 sm:mb-8 p-4 sm:p-6 bg-gradient-to-r from-rose-50/50 to-pink-50/50 dark:from-slate-800/50 dark:to-slate-700/50 rounded-xl border border-rose-200/50 dark:border-rose-800/50">
            <h2 class="text-xl sm:text-2xl font-bold text-slate-900 dark:text-white mb-3 sm:mb-4 flex items-center">
              <div class="w-6 h-6 sm:w-8 sm:h-8 bg-rose-500/20 rounded-lg flex items-center justify-center mr-2 sm:mr-3">
                <span class="text-rose-600 dark:text-rose-400 text-base sm:text-lg">⚖️</span>
              </div>
              Intellectual Property Rights
            </h2>
            <p class="text-sm sm:text-base text-slate-700 dark:text-slate-300 leading-relaxed">
              The Service and its original content, features, and functionality are owned by Clickalytic Analytics and are protected by international copyright, trademark, patent, trade secret, and other intellectual property laws.
            </p>
            <p class="text-sm sm:text-base text-slate-700 dark:text-slate-300 leading-relaxed mt-3 sm:mt-4">
              You retain ownership of your website content and data. By using our Service, you grant us a limited license to process and analyze your data solely for the purpose of providing our analytics services.
            </p>
          </div>

          <!-- Limitation of Liability -->
          <div class="mb-6 sm:mb-8 p-4 sm:p-6 bg-gradient-to-r from-slate-50/50 to-gray-50/50 dark:from-slate-800/50 dark:to-slate-700/50 rounded-xl border border-slate-200/50 dark:border-slate-700/50">
            <h2 class="text-xl sm:text-2xl font-bold text-slate-900 dark:text-white mb-3 sm:mb-4 flex items-center">
              <div class="w-6 h-6 sm:w-8 sm:h-8 bg-slate-500/20 rounded-lg flex items-center justify-center mr-2 sm:mr-3">
                <span class="text-slate-600 dark:text-slate-400 text-base sm:text-lg">🛡️</span>
              </div>
              Limitation of Liability
            </h2>
            <p class="text-sm sm:text-base text-slate-700 dark:text-slate-300 leading-relaxed">
              To the maximum extent permitted by applicable law, Clickalytic Analytics shall not be liable for any indirect, incidental, special, consequential, or punitive damages, including but not limited to:
            </p>
            <ul class="mt-3 sm:mt-4 space-y-2 text-sm sm:text-base text-slate-700 dark:text-slate-300">
              <li class="flex items-start">
                <span class="w-2 h-2 bg-slate-500 rounded-full mt-2 mr-2 sm:mr-3 flex-shrink-0"></span>
                Loss of profits, revenue, or business opportunities
              </li>
              <li class="flex items-start">
                <span class="w-2 h-2 bg-slate-500 rounded-full mt-2 mr-2 sm:mr-3 flex-shrink-0"></span>
                Data loss or corruption
              </li>
              <li class="flex items-start">
                <span class="w-2 h-2 bg-slate-500 rounded-full mt-2 mr-2 sm:mr-3 flex-shrink-0"></span>
                Service interruptions or downtime
              </li>
              <li class="flex items-start">
                <span class="w-2 h-2 bg-slate-500 rounded-full mt-2 mr-2 sm:mr-3 flex-shrink-0"></span>
                Any damages resulting from your use of the Service
              </li>
            </ul>
            <p class="text-sm sm:text-base text-slate-700 dark:text-slate-300 leading-relaxed mt-3 sm:mt-4">
              Our total liability shall not exceed the amount paid by you for the Service in the 12 months preceding the claim.
            </p>
          </div>

          <!-- Termination -->
          <div class="mb-6 sm:mb-8 p-4 sm:p-6 bg-gradient-to-r from-cyan-50/50 to-blue-50/50 dark:from-slate-800/50 dark:to-slate-700/50 rounded-xl border border-cyan-200/50 dark:border-cyan-800/50">
            <h2 class="text-xl sm:text-2xl font-bold text-slate-900 dark:text-white mb-3 sm:mb-4 flex items-center">
              <div class="w-6 h-6 sm:w-8 sm:h-8 bg-cyan-500/20 rounded-lg flex items-center justify-center mr-2 sm:mr-3">
                <span class="text-cyan-600 dark:text-cyan-400 text-base sm:text-lg">🚪</span>
              </div>
              Termination
            </h2>
            <p class="text-sm sm:text-base text-slate-700 dark:text-slate-300 leading-relaxed">
              Either party may terminate these Terms at any time:
            </p>
            <ul class="mt-3 sm:mt-4 space-y-2 text-sm sm:text-base text-slate-700 dark:text-slate-300">
              <li class="flex items-start">
                <span class="w-2 h-2 bg-cyan-500 rounded-full mt-2 mr-2 sm:mr-3 flex-shrink-0"></span>
                You may cancel your account at any time through your account settings
              </li>
              <li class="flex items-start">
                <span class="w-2 h-2 bg-cyan-500 rounded-full mt-2 mr-2 sm:mr-3 flex-shrink-0"></span>
                We may terminate your account for violations of these Terms
              </li>
              <li class="flex items-start">
                <span class="w-2 h-2 bg-cyan-500 rounded-full mt-2 mr-2 sm:mr-3 flex-shrink-0"></span>
                Upon termination, your access to the Service will cease immediately
              </li>
              <li class="flex items-start">
                <span class="w-2 h-2 bg-cyan-500 rounded-full mt-2 mr-2 sm:mr-3 flex-shrink-0"></span>
                We will retain your data for 30 days after termination, then delete it permanently
              </li>
            </ul>
          </div>

          <!-- Governing Law and Disputes -->
          <div class="mb-6 sm:mb-8 p-4 sm:p-6 bg-gradient-to-r from-violet-50/50 to-purple-50/50 dark:from-slate-800/50 dark:to-slate-700/50 rounded-xl border border-violet-200/50 dark:border-violet-800/50">
            <h2 class="text-xl sm:text-2xl font-bold text-slate-900 dark:text-white mb-3 sm:mb-4 flex items-center">
              <div class="w-6 h-6 sm:w-8 sm:h-8 bg-violet-500/20 rounded-lg flex items-center justify-center mr-2 sm:mr-3">
                <span class="text-violet-600 dark:text-violet-400 text-base sm:text-lg">⚖️</span>
              </div>
              Governing Law and Disputes
            </h2>
            <p class="text-sm sm:text-base text-slate-700 dark:text-slate-300 leading-relaxed">
              These Terms shall be governed by and construed in accordance with the laws of the jurisdiction in which Clickalytic Analytics operates, without regard to conflict of law principles.
            </p>
            <p class="text-sm sm:text-base text-slate-700 dark:text-slate-300 leading-relaxed mt-3 sm:mt-4">
              Any disputes arising from these Terms shall be resolved through binding arbitration in accordance with the rules of the American Arbitration Association, except where prohibited by law.
            </p>
          </div>

          <!-- Changes to Terms -->
          <div class="mb-6 sm:mb-8 p-4 sm:p-6 bg-gradient-to-r from-amber-50/50 to-yellow-50/50 dark:from-slate-800/50 dark:to-slate-700/50 rounded-xl border border-amber-200/50 dark:border-amber-800/50">
            <h2 class="text-xl sm:text-2xl font-bold text-slate-900 dark:text-white mb-3 sm:mb-4 flex items-center">
              <div class="w-6 h-6 sm:w-8 sm:h-8 bg-amber-500/20 rounded-lg flex items-center justify-center mr-2 sm:mr-3">
                <span class="text-amber-600 dark:text-amber-400 text-base sm:text-lg">📝</span>
              </div>
              Changes to Terms
            </h2>
            <p class="text-sm sm:text-base text-slate-700 dark:text-slate-300 leading-relaxed">
              We reserve the right to modify these Terms at any time. When we make changes:
            </p>
            <ul class="mt-3 sm:mt-4 space-y-2 text-sm sm:text-base text-slate-700 dark:text-slate-300">
              <li class="flex items-start">
                <span class="w-2 h-2 bg-amber-500 rounded-full mt-2 mr-2 sm:mr-3 flex-shrink-0"></span>
                We will notify you via email or through the Service
              </li>
              <li class="flex items-start">
                <span class="w-2 h-2 bg-amber-500 rounded-full mt-2 mr-2 sm:mr-3 flex-shrink-0"></span>
                Changes will be effective 30 days after notification
              </li>
              <li class="flex items-start">
                <span class="w-2 h-2 bg-amber-500 rounded-full mt-2 mr-2 sm:mr-3 flex-shrink-0"></span>
                Continued use of the Service constitutes acceptance of new Terms
              </li>
              <li class="flex items-start">
                <span class="w-2 h-2 bg-amber-500 rounded-full mt-2 mr-2 sm:mr-3 flex-shrink-0"></span>
                You may terminate your account if you disagree with the changes
              </li>
            </ul>
          </div>

          <!-- Contact Information -->
          <div class="p-4 sm:p-6 bg-gradient-to-r from-blue-50/50 to-indigo-50/50 dark:from-slate-800/50 dark:to-slate-700/50 rounded-xl border border-blue-200/50 dark:border-blue-800/50">
            <h2 class="text-xl sm:text-2xl font-bold text-slate-900 dark:text-white mb-3 sm:mb-4 flex items-center">
              <div class="w-6 h-6 sm:w-8 sm:h-8 bg-blue-500/20 rounded-lg flex items-center justify-center mr-2 sm:mr-3">
                <span class="text-blue-600 dark:text-blue-400 text-base sm:text-lg">📞</span>
              </div>
              Contact Information
            </h2>
            <p class="text-sm sm:text-base text-slate-700 dark:text-slate-300 leading-relaxed mb-3 sm:mb-4">
              If you have any questions about these Terms and Conditions, please contact us:
            </p>
            <div class="grid grid-cols-1 md:grid-cols-2 gap-3 sm:gap-4">
              <div class="p-3 sm:p-4 bg-white/50 dark:bg-slate-800/50 rounded-lg border border-blue-200/50 dark:border-blue-800/50">
                <h3 class="font-semibold text-slate-900 dark:text-white mb-2 text-sm sm:text-base">Email Support</h3>
                <p class="text-blue-600 dark:text-blue-400 text-sm
                  sm:text-base">support@clickalytic.com</p>
              </div>
              <div class="p-3 sm:p-4 bg-white/50 dark:bg-slate-800/50 rounded-lg border border-blue-200/50 dark:border-blue-800/50">
                <h3 class="font-semibold text-slate-900 dark:text-white mb-2 text-sm sm:text-base">Business Inquiries</h3>
                <p class="text-blue-600 dark:text-blue-400 text-sm
                  sm:text-base">nikola@clickalytic.com</p>
              </div>
            </div>
          </div>

        </div>
      </div>

      <!-- Footer Note -->
      <div class="text-center mt-6 sm:mt-8 fade-in-up">
        <p class="text-xs sm:text-sm text-slate-500 dark:text-slate-400 px-4">
          By using Clickalytic Analytics, you acknowledge that you have read, understood, and agree to be bound by these Terms and Conditions.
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
