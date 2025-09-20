<template>
  <div class="space-y-6">
    <!-- Header -->
    <div class="text-center">
      <div class="w-16 h-16 gradient-primary rounded-full flex items-center justify-center mx-auto mb-4">
        <CodeBracketIcon class="h-8 w-8 text-white" />
      </div>
      <h3 class="text-2xl font-bold text-slate-900 dark:text-white mb-2">
        {{ title }}
      </h3>
      <p class="text-slate-600 dark:text-slate-400 max-w-2xl mx-auto">
        {{ description }}
      </p>
    </div>

    <!-- Installation Steps -->
    <div class="space-y-6">
      <!-- Step 1: Add Script -->
      <div class="glass dark:glass-dark rounded-xl p-6 border border-slate-200/50 dark:border-slate-700/50">
        <div class="flex items-start space-x-4 mb-4">
          <div class="w-8 h-8 bg-blue-500 text-white rounded-full flex items-center justify-center text-sm font-bold flex-shrink-0">
            1
          </div>
          <div class="flex-1">
            <h4 class="text-lg font-semibold text-slate-900 dark:text-white mb-2">
              Add the tracking script to your website
            </h4>
            <p class="text-slate-600 dark:text-slate-400 mb-4">
              Copy and paste this code before the closing <code class="bg-slate-100 dark:bg-slate-800 px-2 py-1 rounded text-sm">&lt;/head&gt;</code> tag in your HTML:
            </p>
          </div>
        </div>

        <!-- Script Code Block -->
        <div class="relative">
          <div class="bg-slate-900 dark:bg-slate-950 rounded-lg p-4 overflow-x-auto">
            <pre class="text-sm text-slate-300"><code v-text="displayScriptCode"></code></pre>
          </div>
          <button
            @click="copyScript"
            class="absolute top-3 right-3 p-2 bg-slate-700 hover:bg-slate-600 text-white rounded-lg transition-colors duration-200 group"
            :class="{ 'bg-green-600 hover:bg-green-600': copied }"
          >
            <CheckIcon v-if="copied" class="h-4 w-4" />
            <ClipboardDocumentIcon v-else class="h-4 w-4 group-hover:scale-110 transition-transform duration-200" />
          </button>
        </div>

        <!-- Copy Success Message -->
        <Transition name="fade">
          <div v-if="copied" class="mt-3 flex items-center space-x-2 text-green-600 dark:text-green-400">
            <CheckIcon class="h-4 w-4" />
            <span class="text-sm font-medium">Script copied to clipboard!</span>
          </div>
        </Transition>
      </div>

      <!-- Step 2: Verify Installation -->
      <div class="glass dark:glass-dark rounded-xl p-6 border border-slate-200/50 dark:border-slate-700/50">
        <div class="flex items-start space-x-4 mb-4">
          <div class="w-8 h-8 bg-green-500 text-white rounded-full flex items-center justify-center text-sm font-bold flex-shrink-0">
            2
          </div>
          <div class="flex-1">
            <h4 class="text-lg font-semibold text-slate-900 dark:text-white mb-2">
              Verify installation
            </h4>
            <p class="text-slate-600 dark:text-slate-400 mb-4">
              After adding the script, visit your website to start collecting data. You should see analytics appear within a few minutes.
            </p>
          </div>
        </div>

        <!-- Verification Tips -->
        <div class="bg-blue-50 dark:bg-blue-900/20 border border-blue-200 dark:border-blue-800 rounded-lg p-4">
          <div class="flex items-start space-x-3">
            <InformationCircleIcon class="h-5 w-5 text-blue-600 dark:text-blue-400 flex-shrink-0 mt-0.5" />
            <div>
              <h5 class="text-sm font-semibold text-blue-900 dark:text-blue-100 mb-2">Verification Tips:</h5>
              <ul class="text-sm text-blue-800 dark:text-blue-200 space-y-1">
                <li>• Open your browser's developer tools (F12) and check the Console tab for any errors</li>
                <li>• Visit your website and then check the Real-time Analytics tab to see live visitors</li>
                <li>• Data may take up to 5 minutes to appear in your dashboard</li>
              </ul>
            </div>
          </div>
        </div>
      </div>

      <!-- Step 3: Advanced Options (Optional) -->
      <div v-if="showAdvanced" class="glass dark:glass-dark rounded-xl p-6 border border-slate-200/50 dark:border-slate-700/50">
        <div class="flex items-start space-x-4 mb-4">
          <div class="w-8 h-8 bg-purple-500 text-white rounded-full flex items-center justify-center text-sm font-bold flex-shrink-0">
            3
          </div>
          <div class="flex-1">
            <h4 class="text-lg font-semibold text-slate-900 dark:text-white mb-2">
              Advanced tracking (Optional)
            </h4>
            <p class="text-slate-600 dark:text-slate-400 mb-4">
              Track custom events and enhance your analytics with additional features:
            </p>
          </div>
        </div>

        <!-- Advanced Code Examples -->
        <div class="space-y-4">
          <div>
            <h5 class="text-sm font-semibold text-slate-900 dark:text-white mb-2">Track custom events:</h5>
            <div class="bg-slate-900 dark:bg-slate-950 rounded-lg p-4 overflow-x-auto">
              <pre class="text-sm text-slate-300"><code>// Track button clicks
gs.track('button_click', 'header_cta');

// Track form submissions
gs.track('form_submit', 'contact_form');

// Track downloads
gs.track('download', 'whitepaper.pdf');</code></pre>
            </div>
          </div>

          <div>
            <h5 class="text-sm font-semibold text-slate-900 dark:text-white mb-2">Enable debug mode:</h5>
            <div class="bg-slate-900 dark:bg-slate-950 rounded-lg p-4 overflow-x-auto">
              <pre class="text-sm text-slate-300"><code v-text="debugScriptCode"></code></pre>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Action Buttons -->
    <div class="flex flex-col sm:flex-row justify-center space-y-3 sm:space-y-0 sm:space-x-4 pt-6">
      <button
        v-if="showViewAnalytics"
        @click="$emit('view-analytics')"
        class="btn-modern px-6 py-3 gradient-primary text-white rounded-xl hover:shadow-glow transition-all duration-300 font-semibold hover-lift flex items-center justify-center space-x-2"
      >
        <ChartBarIcon class="h-5 w-5" />
        <span>View Analytics</span>
      </button>
      
      <button
        v-if="!showAdvanced"
        @click="showAdvanced = true"
        class="px-6 py-3 text-slate-700 dark:text-slate-300 bg-slate-100 dark:bg-slate-800 rounded-xl hover:bg-slate-200 dark:hover:bg-slate-700 transition-all duration-200 font-semibold hover-lift"
      >
        Show Advanced Options
      </button>

      <button
        @click="$emit('close')"
        class="px-6 py-3 text-slate-600 dark:text-slate-400 hover:text-slate-700 dark:hover:text-slate-300 transition-colors duration-200 font-medium"
      >
        {{ closeButtonText }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import {
  CodeBracketIcon,
  ClipboardDocumentIcon,
  CheckIcon,
  InformationCircleIcon,
  ChartBarIcon
} from '@heroicons/vue/24/outline'

interface Props {
  trackingId: string
  title?: string
  description?: string
  showViewAnalytics?: boolean
  closeButtonText?: string
}

const props = withDefaults(defineProps<Props>(), {
  title: 'Install Tracking Script',
  description: 'Add this script to your website to start collecting analytics data.',
  showViewAnalytics: true,
  closeButtonText: 'Close'
})

const emit = defineEmits<{
  'view-analytics': []
  'close': []
}>()

const copied = ref(false)
const showAdvanced = ref(false)

// Get API base URL (remove /api/v1 suffix for script URL)
const apiBaseUrl = computed(() => {
  const baseUrl = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8000'
  return baseUrl.replace('/api/v1', '')
})

const scriptCode = computed(() => {
  return `<!-- Ghostscript Analytics -->
<script src="${apiBaseUrl.value}/gs.js"><\/script>
<script>
  gs.init('${props.trackingId}');
<\/script>`
})

const displayScriptCode = computed(() => {
  return `<!-- Ghostscript Analytics -->
<script src="${apiBaseUrl.value}/gs.js"><\/script>
<script>
  gs.init('${props.trackingId}');
<\/script>`
})

const debugScriptCode = computed(() => {
  return `gs.init('${props.trackingId}', { debug: true });`
})

const copyScript = async () => {
  try {
    await navigator.clipboard.writeText(scriptCode.value)
    copied.value = true
    setTimeout(() => {
      copied.value = false
    }, 3000)
  } catch (err) {
    console.error('Failed to copy script:', err)
    // Fallback for older browsers
    const textArea = document.createElement('textarea')
    textArea.value = scriptCode.value
    document.body.appendChild(textArea)
    textArea.select()
    document.execCommand('copy')
    document.body.removeChild(textArea)
    copied.value = true
    setTimeout(() => {
      copied.value = false
    }, 3000)
  }
}
</script>

<style scoped>
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.3s ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}

code {
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
}
</style>
