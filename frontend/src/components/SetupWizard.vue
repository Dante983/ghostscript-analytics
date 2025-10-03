<template>
  <div class="fixed inset-0 bg-black/60 backdrop-blur-sm flex items-center justify-center p-4" style="z-index: 99999 !important;">
    <div class="glass dark:glass-dark rounded-2xl shadow-2xl max-w-4xl w-full border border-white/20 dark:border-white/10 overflow-hidden max-h-[95vh] overflow-y-auto">
      <!-- Wizard Header -->
      <div class="px-6 lg:px-8 py-6 bg-gradient-to-r from-blue-50/80 to-indigo-50/80 dark:from-slate-800/80 dark:to-slate-700/80 border-b border-slate-200/50 dark:border-slate-700/50">
        <div class="flex items-center justify-between">
          <div>
            <h2 class="text-2xl lg:text-3xl font-bold text-slate-900 dark:text-white mb-2">
              🎉 Welcome to Clickalytic Analytics!
            </h2>
            <p class="text-slate-600 dark:text-slate-400">
              Let's get your website set up with privacy-first analytics in just a few steps.
            </p>
          </div>
          <button
            @click="$emit('close')"
            class="p-2 text-slate-400 hover:text-slate-600 dark:hover:text-slate-300 rounded-lg hover:bg-slate-100 dark:hover:bg-slate-800 transition-all duration-200"
          >
            <XMarkIcon class="h-6 w-6" />
          </button>
        </div>
        
        <!-- Progress Bar -->
        <div class="mt-6">
          <div class="flex items-center justify-between mb-2">
            <span class="text-sm font-medium text-slate-700 dark:text-slate-300">
              Step {{ currentStep }} of {{ totalSteps }}
            </span>
            <span class="text-sm text-slate-500 dark:text-slate-400">
              {{ Math.round((currentStep / totalSteps) * 100) }}% Complete
            </span>
          </div>
          <div class="w-full bg-slate-200 dark:bg-slate-700 rounded-full h-2">
            <div 
              class="gradient-primary h-2 rounded-full transition-all duration-500 ease-out"
              :style="{ width: `${(currentStep / totalSteps) * 100}%` }"
            ></div>
          </div>
        </div>
      </div>

      <!-- Wizard Content -->
      <div class="p-6 lg:p-8">
        <!-- Step 1: Website Created -->
        <div v-if="currentStep === 1" class="text-center space-y-6 fade-in-up">
          <div class="w-20 h-20 gradient-success rounded-full flex items-center justify-center mx-auto animate-pulse">
            <CheckIcon class="h-10 w-10 text-white" />
          </div>
          
          <div>
            <h3 class="text-2xl font-bold text-slate-900 dark:text-white mb-3">
              Website Created Successfully! 🚀
            </h3>
            <p class="text-lg text-slate-600 dark:text-slate-400 max-w-2xl mx-auto">
              Great! We've created your website profile and generated a unique tracking ID.
            </p>
          </div>

          <!-- Website Info Card -->
          <div class="glass dark:glass-dark rounded-xl p-6 max-w-md mx-auto border border-slate-200/50 dark:border-slate-700/50">
            <div class="flex items-center space-x-4 mb-4">
              <div class="w-12 h-12 gradient-primary rounded-xl flex items-center justify-center">
                <GlobeAltIcon class="h-6 w-6 text-white" />
              </div>
              <div class="text-left">
                <h4 class="text-lg font-bold text-slate-900 dark:text-white">{{ website?.name }}</h4>
                <p class="text-slate-600 dark:text-slate-400">{{ website?.domain }}</p>
              </div>
            </div>
            <div class="text-left">
              <span class="text-sm text-slate-500 dark:text-slate-500">Tracking ID:</span>
              <code class="block bg-slate-100 dark:bg-slate-800 px-3 py-2 rounded-lg text-sm font-mono text-slate-700 dark:text-slate-300 border border-slate-200 dark:border-slate-700 mt-1">
                {{ website?.tracking_id }}
              </code>
            </div>
          </div>
        </div>

        <!-- Step 2: Install Script -->
        <div v-else-if="currentStep === 2" class="fade-in-up">
          <TrackingScriptDisplay
            v-if="website"
            :tracking-id="website.tracking_id"
            title="Install Your Tracking Script"
            description="Copy and paste this code into your website to start collecting analytics data."
            :show-view-analytics="false"
            close-button-text=""
            @close="() => {}"
          />
        </div>

        <!-- Step 3: What's Next -->
        <div v-else-if="currentStep === 3" class="text-center space-y-8 fade-in-up">
          <div class="w-20 h-20 gradient-secondary rounded-full flex items-center justify-center mx-auto">
            <RocketLaunchIcon class="h-10 w-10 text-white" />
          </div>
          
          <div>
            <h3 class="text-2xl font-bold text-slate-900 dark:text-white mb-3">
              You're All Set! 🎯
            </h3>
            <p class="text-lg text-slate-600 dark:text-slate-400 max-w-2xl mx-auto">
              Your tracking script is ready to go. Here's what you can expect next:
            </p>
          </div>

          <!-- Features Grid -->
          <div class="grid grid-cols-1 md:grid-cols-2 gap-6 max-w-4xl mx-auto">
            <div class="glass dark:glass-dark rounded-xl p-6 text-left border border-slate-200/50 dark:border-slate-700/50 hover-lift">
              <div class="w-12 h-12 bg-blue-500/10 dark:bg-blue-400/10 rounded-xl flex items-center justify-center mb-4">
                <EyeIcon class="h-6 w-6 text-blue-600 dark:text-blue-400" />
              </div>
              <h4 class="text-lg font-semibold text-slate-900 dark:text-white mb-2">Real-time Analytics</h4>
              <p class="text-slate-600 dark:text-slate-400 text-sm">
                See visitors browsing your site in real-time with live page views and user activity.
              </p>
            </div>

            <div class="glass dark:glass-dark rounded-xl p-6 text-left border border-slate-200/50 dark:border-slate-700/50 hover-lift">
              <div class="w-12 h-12 bg-green-500/10 dark:bg-green-400/10 rounded-xl flex items-center justify-center mb-4">
                <ShieldCheckIcon class="h-6 w-6 text-green-600 dark:text-green-400" />
              </div>
              <h4 class="text-lg font-semibold text-slate-900 dark:text-white mb-2">Privacy-First</h4>
              <p class="text-slate-600 dark:text-slate-400 text-sm">
                GDPR compliant tracking without cookies or personal data collection.
              </p>
            </div>

            <div class="glass dark:glass-dark rounded-xl p-6 text-left border border-slate-200/50 dark:border-slate-700/50 hover-lift">
              <div class="w-12 h-12 bg-purple-500/10 dark:bg-purple-400/10 rounded-xl flex items-center justify-center mb-4">
                <ChartBarIcon class="h-6 w-6 text-purple-600 dark:text-purple-400" />
              </div>
              <h4 class="text-lg font-semibold text-slate-900 dark:text-white mb-2">Detailed Reports</h4>
              <p class="text-slate-600 dark:text-slate-400 text-sm">
                Comprehensive analytics with page views, traffic sources, and device breakdowns.
              </p>
            </div>

            <div class="glass dark:glass-dark rounded-xl p-6 text-left border border-slate-200/50 dark:border-slate-700/50 hover-lift">
              <div class="w-12 h-12 bg-yellow-500/10 dark:bg-yellow-400/10 rounded-xl flex items-center justify-center mb-4">
                <BoltIcon class="h-6 w-6 text-yellow-600 dark:text-yellow-400" />
              </div>
              <h4 class="text-lg font-semibold text-slate-900 dark:text-white mb-2">Lightning Fast</h4>
              <p class="text-slate-600 dark:text-slate-400 text-sm">
                Lightweight script that won't slow down your website performance.
              </p>
            </div>
          </div>

          <!-- Next Steps -->
          <div class="bg-gradient-to-r from-blue-50 to-indigo-50 dark:from-slate-800/50 dark:to-slate-700/50 rounded-xl p-6 border border-blue-200/50 dark:border-slate-600/50">
            <h4 class="text-lg font-semibold text-slate-900 dark:text-white mb-3">What happens next?</h4>
            <div class="text-left space-y-2 text-slate-700 dark:text-slate-300">
              <div class="flex items-center space-x-3">
                <div class="w-2 h-2 bg-blue-500 rounded-full"></div>
                <span class="text-sm">Visit your website to generate your first page view</span>
              </div>
              <div class="flex items-center space-x-3">
                <div class="w-2 h-2 bg-blue-500 rounded-full"></div>
                <span class="text-sm">Check the Real-time tab to see live visitor activity</span>
              </div>
              <div class="flex items-center space-x-3">
                <div class="w-2 h-2 bg-blue-500 rounded-full"></div>
                <span class="text-sm">Analytics data will appear in your dashboard within 5 minutes</span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Wizard Footer -->
      <div class="px-6 lg:px-8 py-6 bg-slate-50/50 dark:bg-slate-800/50 border-t border-slate-200/50 dark:border-slate-700/50">
        <div class="flex justify-between items-center">
          <button
            v-if="currentStep > 1"
            @click="previousStep"
            class="px-6 py-3 text-slate-600 dark:text-slate-400 hover:text-slate-700 dark:hover:text-slate-300 transition-colors duration-200 font-medium flex items-center space-x-2"
          >
            <ChevronLeftIcon class="h-5 w-5" />
            <span>Previous</span>
          </button>
          <div v-else></div>

          <div class="flex space-x-4">
            <button
              v-if="currentStep < totalSteps"
              @click="nextStep"
              class="btn-modern px-8 py-3 gradient-primary text-white rounded-xl hover:shadow-glow transition-all duration-300 font-semibold hover-lift flex items-center space-x-2"
            >
              <span>{{ currentStep === 1 ? 'Get Started' : 'Continue' }}</span>
              <ChevronRightIcon class="h-5 w-5" />
            </button>
            
            <button
              v-else
              @click="finishSetup"
              class="btn-modern px-8 py-3 gradient-success text-white rounded-xl hover:shadow-glow-green transition-all duration-300 font-semibold hover-lift flex items-center space-x-2"
            >
              <span>View Analytics</span>
              <ChartBarIcon class="h-5 w-5" />
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import TrackingScriptDisplay from './TrackingScriptDisplay.vue'
import type { Website } from '@/stores/website'
import {
  XMarkIcon,
  CheckIcon,
  GlobeAltIcon,
  RocketLaunchIcon,
  EyeIcon,
  ShieldCheckIcon,
  ChartBarIcon,
  BoltIcon,
  ChevronLeftIcon,
  ChevronRightIcon
} from '@heroicons/vue/24/outline'

interface Props {
  website: Website
}

const props = defineProps<Props>()

const emit = defineEmits<{
  'close': []
  'finish': []
}>()

const router = useRouter()

const currentStep = ref(1)
const totalSteps = 3

const nextStep = () => {
  if (currentStep.value < totalSteps) {
    currentStep.value++
  }
}

const previousStep = () => {
  if (currentStep.value > 1) {
    currentStep.value--
  }
}

const finishSetup = () => {
  emit('finish')
  router.push(`/analytics/${props.website.tracking_id}`)
}
</script>

<style scoped>
.fade-in-up {
  animation: fadeInUp 0.6s ease-out;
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
</style>
