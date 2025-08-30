<template>
  <div v-if="showWarnings" class="space-y-4">
    <!-- Page Views Warning -->
    <div 
      v-if="pageViewStatus && (pageViewStatus.is_near_limit || pageViewStatus.is_over_limit)"
      :class="[
        'glass dark:glass-dark rounded-xl p-6 border shadow-large',
        pageViewStatus.is_over_limit 
          ? 'border-red-500/50 bg-red-50/50 dark:bg-red-900/20' 
          : 'border-yellow-500/50 bg-yellow-50/50 dark:bg-yellow-900/20'
      ]"
    >
      <div class="flex items-start">
        <div 
          :class="[
            'p-3 rounded-xl mr-4 flex-shrink-0',
            pageViewStatus.is_over_limit 
              ? 'bg-red-100 dark:bg-red-900/30' 
              : 'bg-yellow-100 dark:bg-yellow-900/30'
          ]"
        >
          <ExclamationTriangleIcon 
            :class="[
              'h-6 w-6',
              pageViewStatus.is_over_limit ? 'text-red-600 dark:text-red-400' : 'text-yellow-600 dark:text-yellow-400'
            ]" 
          />
        </div>
        <div class="flex-1">
          <h3 class="text-lg font-semibold text-slate-900 dark:text-white">
            {{ pageViewStatus.is_over_limit ? 'Page View Limit Exceeded' : 'Page View Limit Warning' }}
          </h3>
          <p class="mt-2 text-slate-700 dark:text-slate-300">{{ pageViewStatus.message }}</p>
          <div class="mt-4 flex flex-col sm:flex-row gap-3">
            <button
              v-if="pageViewStatus.suggested_action === 'upgrade_plan'"
              @click="$emit('upgrade-plan')"
              :class="[
                'btn-modern px-6 py-3 rounded-xl text-sm font-semibold transition-all duration-300 hover-lift',
                pageViewStatus.is_over_limit 
                  ? 'gradient-danger text-white hover:shadow-glow' 
                  : 'gradient-warning text-white hover:shadow-glow'
              ]"
            >
              Upgrade Plan
            </button>
            <button
              v-else-if="pageViewStatus.suggested_action === 'consider_upgrade'"
              @click="$emit('upgrade-plan')"
              class="btn-modern px-6 py-3 gradient-warning text-white rounded-xl text-sm font-semibold transition-all duration-300 hover-lift hover:shadow-glow"
            >
              Consider Upgrading
            </button>
            <button
              @click="hidePageViewWarning"
              :class="[
                'px-6 py-3 rounded-xl text-sm font-semibold transition-all duration-200 hover-lift',
                pageViewStatus.is_over_limit 
                  ? 'bg-red-100 dark:bg-red-900/30 hover:bg-red-200 dark:hover:bg-red-800/40 text-red-800 dark:text-red-200' 
                  : 'bg-yellow-100 dark:bg-yellow-900/30 hover:bg-yellow-200 dark:hover:bg-yellow-800/40 text-yellow-800 dark:text-yellow-200'
              ]"
            >
              Dismiss
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Website Limit Warning -->
    <div 
      v-if="websiteStatus && (websiteStatus.is_near_limit || websiteStatus.is_over_limit)"
      :class="[
        'glass dark:glass-dark rounded-xl p-6 border shadow-large',
        websiteStatus.is_over_limit 
          ? 'border-red-500/50 bg-red-50/50 dark:bg-red-900/20' 
          : 'border-yellow-500/50 bg-yellow-50/50 dark:bg-yellow-900/20'
      ]"
    >
      <div class="flex items-start">
        <div 
          :class="[
            'p-3 rounded-xl mr-4 flex-shrink-0',
            websiteStatus.is_over_limit 
              ? 'bg-red-100 dark:bg-red-900/30' 
              : 'bg-yellow-100 dark:bg-yellow-900/30'
          ]"
        >
          <ExclamationTriangleIcon 
            :class="[
              'h-6 w-6',
              websiteStatus.is_over_limit ? 'text-red-600 dark:text-red-400' : 'text-yellow-600 dark:text-yellow-400'
            ]" 
          />
        </div>
        <div class="flex-1">
          <h3 class="text-lg font-semibold text-slate-900 dark:text-white">
            {{ websiteStatus.is_over_limit ? 'Website Limit Reached' : 'Website Limit Warning' }}
          </h3>
          <p class="mt-2 text-slate-700 dark:text-slate-300">{{ websiteStatus.message }}</p>
          <div class="mt-4 flex flex-col sm:flex-row gap-3">
            <button
              v-if="websiteStatus.suggested_action === 'upgrade_plan'"
              @click="$emit('upgrade-plan')"
              :class="[
                'btn-modern px-6 py-3 rounded-xl text-sm font-semibold transition-all duration-300 hover-lift',
                websiteStatus.is_over_limit 
                  ? 'gradient-danger text-white hover:shadow-glow' 
                  : 'gradient-warning text-white hover:shadow-glow'
              ]"
            >
              Upgrade Plan
            </button>
            <button
              v-else-if="websiteStatus.suggested_action === 'consider_upgrade'"
              @click="$emit('upgrade-plan')"
              class="btn-modern px-6 py-3 gradient-warning text-white rounded-xl text-sm font-semibold transition-all duration-300 hover-lift hover:shadow-glow"
            >
              Consider Upgrading
            </button>
            <button
              @click="hideWebsiteWarning"
              :class="[
                'px-6 py-3 rounded-xl text-sm font-semibold transition-all duration-200 hover-lift',
                websiteStatus.is_over_limit 
                  ? 'bg-red-100 dark:bg-red-900/30 hover:bg-red-200 dark:hover:bg-red-800/40 text-red-800 dark:text-red-200' 
                  : 'bg-yellow-100 dark:bg-yellow-900/30 hover:bg-yellow-200 dark:hover:bg-yellow-800/40 text-yellow-800 dark:text-yellow-200'
              ]"
            >
              Dismiss
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Storage Warning -->
    <div 
      v-if="storageStatus && (storageStatus.is_near_limit || storageStatus.is_over_limit)"
      :class="[
        'glass dark:glass-dark rounded-xl p-6 border shadow-large',
        storageStatus.is_over_limit 
          ? 'border-red-500/50 bg-red-50/50 dark:bg-red-900/20' 
          : 'border-yellow-500/50 bg-yellow-50/50 dark:bg-yellow-900/20'
      ]"
    >
      <div class="flex items-start">
        <div 
          :class="[
            'p-3 rounded-xl mr-4 flex-shrink-0',
            storageStatus.is_over_limit 
              ? 'bg-red-100 dark:bg-red-900/30' 
              : 'bg-yellow-100 dark:bg-yellow-900/30'
          ]"
        >
          <ExclamationTriangleIcon 
            :class="[
              'h-6 w-6',
              storageStatus.is_over_limit ? 'text-red-600 dark:text-red-400' : 'text-yellow-600 dark:text-yellow-400'
            ]" 
          />
        </div>
        <div class="flex-1">
          <h3 class="text-lg font-semibold text-slate-900 dark:text-white">
            {{ storageStatus.is_over_limit ? 'Storage Limit Reached' : 'Storage Limit Warning' }}
          </h3>
          <p class="mt-2 text-slate-700 dark:text-slate-300">{{ storageStatus.message }}</p>
          <div class="mt-4 flex flex-col sm:flex-row gap-3">
            <button
              v-if="storageStatus.suggested_action === 'upgrade_plan'"
              @click="$emit('upgrade-plan')"
              :class="[
                'btn-modern px-6 py-3 rounded-xl text-sm font-semibold transition-all duration-300 hover-lift',
                storageStatus.is_over_limit 
                  ? 'gradient-danger text-white hover:shadow-glow' 
                  : 'gradient-warning text-white hover:shadow-glow'
              ]"
            >
              Upgrade Plan
            </button>
            <button
              v-else-if="storageStatus.suggested_action === 'consider_upgrade'"
              @click="$emit('upgrade-plan')"
              class="btn-modern px-6 py-3 gradient-warning text-white rounded-xl text-sm font-semibold transition-all duration-300 hover-lift hover:shadow-glow"
            >
              Consider Upgrading
            </button>
            <button
              @click="hideStorageWarning"
              :class="[
                'px-6 py-3 rounded-xl text-sm font-semibold transition-all duration-200 hover-lift',
                storageStatus.is_over_limit 
                  ? 'bg-red-100 dark:bg-red-900/30 hover:bg-red-200 dark:hover:bg-red-800/40 text-red-800 dark:text-red-200' 
                  : 'bg-yellow-100 dark:bg-yellow-900/30 hover:bg-yellow-200 dark:hover:bg-yellow-800/40 text-yellow-800 dark:text-yellow-200'
              ]"
            >
              Dismiss
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, readonly } from 'vue'
import { useBillingStore } from '@/stores/billing'
import { 
  ExclamationTriangleIcon, 
  InformationCircleIcon 
} from '@heroicons/vue/24/outline'

// Props
interface Props {
  showUpgradePrompt?: boolean
  autoFetch?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  showUpgradePrompt: false,
  autoFetch: true
})

// Emits
defineEmits<{
  'upgrade-plan': []
}>()

// Store
const billingStore = useBillingStore()

// State
const usageStatus = ref<any>(null)
const pageViewWarningDismissed = ref(false)
const websiteWarningDismissed = ref(false)
const upgradePromptDismissed = ref(false)

// Computed
const pageViewStatus = computed(() => {
  return usageStatus.value?.page_views || null
})

const websiteStatus = computed(() => {
  return usageStatus.value?.websites || null
})

const storageStatus = computed(() => {
  return usageStatus.value?.storage || null
})

const showWarnings = computed(() => {
  return usageStatus.value && (
    (pageViewStatus.value && (pageViewStatus.value.is_near_limit || pageViewStatus.value.is_over_limit) && !pageViewWarningDismissed.value) ||
    (websiteStatus.value && (websiteStatus.value.is_near_limit || websiteStatus.value.is_over_limit) && !websiteWarningDismissed.value) ||
    (storageStatus.value && (storageStatus.value.is_near_limit || storageStatus.value.is_over_limit) && !websiteWarningDismissed.value) || // Assuming storage warning dismisses website warning
    (props.showUpgradePrompt && !upgradePromptDismissed.value)
  )
})

// Methods
const fetchUsageStatus = async () => {
  try {
    usageStatus.value = await billingStore.fetchUsageStatus()
  } catch (error) {
    console.error('Failed to fetch usage status:', error)
  }
}

const hidePageViewWarning = () => {
  pageViewWarningDismissed.value = true
  // Store in localStorage to remember dismissal
  localStorage.setItem('pageview_warning_dismissed', Date.now().toString())
}

const hideWebsiteWarning = () => {
  websiteWarningDismissed.value = true
  // Store in localStorage to remember dismissal
  localStorage.setItem('website_warning_dismissed', Date.now().toString())
}

const hideStorageWarning = () => {
  websiteWarningDismissed.value = true // Dismissing storage warning also dismisses website warning
  // Store in localStorage to remember dismissal
  localStorage.setItem('website_warning_dismissed', Date.now().toString())
}

const hideUpgradePrompt = () => {
  upgradePromptDismissed.value = true
  // Store in localStorage to remember dismissal for 7 days
  const expiryTime = Date.now() + (7 * 24 * 60 * 60 * 1000) // 7 days
  localStorage.setItem('upgrade_prompt_dismissed', expiryTime.toString())
}

const checkDismissalStatus = () => {
  // Check if warnings were previously dismissed
  const pageViewDismissed = localStorage.getItem('pageview_warning_dismissed')
  if (pageViewDismissed) {
    // Auto-reset dismissal after 1 hour for critical warnings
    const dismissedTime = parseInt(pageViewDismissed)
    if (Date.now() - dismissedTime < 60 * 60 * 1000) { // 1 hour
      pageViewWarningDismissed.value = true
    } else {
      localStorage.removeItem('pageview_warning_dismissed')
    }
  }

  const websiteDismissed = localStorage.getItem('website_warning_dismissed')
  if (websiteDismissed) {
    // Auto-reset dismissal after 1 hour for critical warnings
    const dismissedTime = parseInt(websiteDismissed)
    if (Date.now() - dismissedTime < 60 * 60 * 1000) { // 1 hour
      websiteWarningDismissed.value = true
    } else {
      localStorage.removeItem('website_warning_dismissed')
    }
  }

  const storageDismissed = localStorage.getItem('website_warning_dismissed') // Assuming storage warning dismisses website warning
  if (storageDismissed) {
    const dismissedTime = parseInt(storageDismissed)
    if (Date.now() - dismissedTime < 60 * 60 * 1000) { // 1 hour
      websiteWarningDismissed.value = true
    } else {
      localStorage.removeItem('website_warning_dismissed')
    }
  }

  const storedDismissal = localStorage.getItem('upgrade_prompt_dismissed')
  if (storedDismissal) {
    const expiryTime = parseInt(storedDismissal)
    if (Date.now() < expiryTime) {
      upgradePromptDismissed.value = true
    } else {
      localStorage.removeItem('upgrade_prompt_dismissed')
    }
  }
}

// Lifecycle
onMounted(() => {
  checkDismissalStatus()
  if (props.autoFetch) {
    fetchUsageStatus()
  }
})

// Expose methods for parent components
defineExpose({
  fetchUsageStatus,
  usageStatus: readonly(usageStatus)
})
</script>
