<template>
  <div v-if="showWarnings" class="space-y-4">
    <!-- Page Views Warning -->
    <div 
      v-if="pageViewStatus && (pageViewStatus.is_near_limit || pageViewStatus.is_over_limit)"
      :class="[
        'p-4 rounded-lg border',
        pageViewStatus.is_over_limit 
          ? 'bg-red-50 border-red-200 text-red-800' 
          : 'bg-yellow-50 border-yellow-200 text-yellow-800'
      ]"
    >
      <div class="flex items-start">
        <ExclamationTriangleIcon 
          :class="[
            'h-5 w-5 mt-0.5 mr-3 flex-shrink-0',
            pageViewStatus.is_over_limit ? 'text-red-500' : 'text-yellow-500'
          ]" 
        />
        <div class="flex-1">
          <h3 class="text-sm font-medium">
            {{ pageViewStatus.is_over_limit ? 'Page View Limit Exceeded' : 'Page View Limit Warning' }}
          </h3>
          <p class="mt-1 text-sm">{{ pageViewStatus.message }}</p>
          <div class="mt-3 flex flex-col sm:flex-row gap-2">
            <button
              v-if="pageViewStatus.suggested_action === 'upgrade_plan'"
              @click="$emit('upgrade-plan')"
              :class="[
                'px-4 py-2 rounded text-sm font-medium transition-colors',
                pageViewStatus.is_over_limit 
                  ? 'bg-red-600 hover:bg-red-700 text-white' 
                  : 'bg-yellow-600 hover:bg-yellow-700 text-white'
              ]"
            >
              Upgrade Plan
            </button>
            <button
              v-else-if="pageViewStatus.suggested_action === 'consider_upgrade'"
              @click="$emit('upgrade-plan')"
              class="bg-yellow-600 hover:bg-yellow-700 text-white px-4 py-2 rounded text-sm font-medium transition-colors"
            >
              Consider Upgrading
            </button>
            <button
              @click="hidePageViewWarning"
              :class="[
                'px-4 py-2 rounded text-sm font-medium transition-colors',
                pageViewStatus.is_over_limit 
                  ? 'bg-red-100 hover:bg-red-200 text-red-800' 
                  : 'bg-yellow-100 hover:bg-yellow-200 text-yellow-800'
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
        'p-4 rounded-lg border',
        websiteStatus.is_over_limit 
          ? 'bg-red-50 border-red-200 text-red-800' 
          : 'bg-yellow-50 border-yellow-200 text-yellow-800'
      ]"
    >
      <div class="flex items-start">
        <ExclamationTriangleIcon 
          :class="[
            'h-5 w-5 mt-0.5 mr-3 flex-shrink-0',
            websiteStatus.is_over_limit ? 'text-red-500' : 'text-yellow-500'
          ]" 
        />
        <div class="flex-1">
          <h3 class="text-sm font-medium">
            {{ websiteStatus.is_over_limit ? 'Website Limit Reached' : 'Website Limit Warning' }}
          </h3>
          <p class="mt-1 text-sm">{{ websiteStatus.message }}</p>
          <div class="mt-3 flex flex-col sm:flex-row gap-2">
            <button
              v-if="websiteStatus.suggested_action === 'upgrade_plan'"
              @click="$emit('upgrade-plan')"
              :class="[
                'px-4 py-2 rounded text-sm font-medium transition-colors',
                websiteStatus.is_over_limit 
                  ? 'bg-red-600 hover:bg-red-700 text-white' 
                  : 'bg-yellow-600 hover:bg-yellow-700 text-white'
              ]"
            >
              Upgrade Plan
            </button>
            <button
              v-else-if="websiteStatus.suggested_action === 'consider_upgrade'"
              @click="$emit('upgrade-plan')"
              class="bg-yellow-600 hover:bg-yellow-700 text-white px-4 py-2 rounded text-sm font-medium transition-colors"
            >
              Consider Upgrading
            </button>
            <button
              @click="hideWebsiteWarning"
              :class="[
                'px-4 py-2 rounded text-sm font-medium transition-colors',
                websiteStatus.is_over_limit 
                  ? 'bg-red-100 hover:bg-red-200 text-red-800' 
                  : 'bg-yellow-100 hover:bg-yellow-200 text-yellow-800'
              ]"
            >
              Dismiss
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- General Upgrade Prompt for Free Users -->
    <div 
      v-if="showUpgradePrompt && !pageViewStatus?.is_over_limit && !websiteStatus?.is_over_limit"
      class="bg-blue-50 border border-blue-200 text-blue-800 p-4 rounded-lg"
    >
      <div class="flex items-start">
        <InformationCircleIcon class="h-5 w-5 mt-0.5 mr-3 flex-shrink-0 text-blue-500" />
        <div class="flex-1">
          <h3 class="text-sm font-medium">Unlock More with Pro</h3>
          <p class="mt-1 text-sm">
            Get 10x more page views, multiple websites, and advanced features with our Pro plan.
          </p>
          <div class="mt-3 flex flex-col sm:flex-row gap-2">
            <button
              @click="$emit('upgrade-plan')"
              class="bg-blue-600 hover:bg-blue-700 text-white px-4 py-2 rounded text-sm font-medium transition-colors"
            >
              View Plans
            </button>
            <button
              @click="hideUpgradePrompt"
              class="bg-blue-100 hover:bg-blue-200 text-blue-800 px-4 py-2 rounded text-sm font-medium transition-colors"
            >
              Maybe Later
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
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

const showWarnings = computed(() => {
  return usageStatus.value && (
    (pageViewStatus.value && (pageViewStatus.value.is_near_limit || pageViewStatus.value.is_over_limit) && !pageViewWarningDismissed.value) ||
    (websiteStatus.value && (websiteStatus.value.is_near_limit || websiteStatus.value.is_over_limit) && !websiteWarningDismissed.value) ||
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

  const upgradePromptDismissed = localStorage.getItem('upgrade_prompt_dismissed')
  if (upgradePromptDismissed) {
    const expiryTime = parseInt(upgradePromptDismissed)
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
