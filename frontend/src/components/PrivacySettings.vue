<template>
  <div class="glass dark:glass-dark rounded-2xl shadow-large border border-white/20 dark:border-white/10 overflow-hidden">
    <div class="px-8 py-6 bg-gradient-to-r from-slate-50/50 to-purple-50/50 dark:from-slate-800/50 dark:to-slate-700/50 border-b border-slate-200/50 dark:border-slate-700/50">
      <h3 class="text-2xl font-bold text-slate-900 dark:text-white">Privacy Settings</h3>
      <p class="text-slate-600 dark:text-slate-400 mt-2">
        Configure how your website handles user privacy and data collection
      </p>
    </div>

    <!-- Loading State -->
    <div v-if="privacyStore.loading" class="p-16 text-center">
      <div class="relative mb-6">
        <div class="w-16 h-16 border-4 border-blue-200 dark:border-blue-800 border-t-blue-600 dark:border-t-blue-400 rounded-full animate-spin mx-auto"></div>
        <div class="absolute inset-0 w-16 h-16 border-4 border-transparent border-t-purple-400 rounded-full animate-spin mx-auto" style="animation-direction: reverse; animation-duration: 1.5s;"></div>
      </div>
      <h4 class="text-lg font-semibold text-slate-900 dark:text-white mb-2">Loading privacy settings...</h4>
      <p class="text-slate-600 dark:text-slate-400">Please wait while we fetch your configuration</p>
    </div>

    <!-- Error State -->
    <div v-else-if="privacyStore.error" class="glass dark:glass-dark rounded-xl border-l-4 border-red-500 p-6 m-6 shadow-large">
      <div class="flex items-center">
        <div class="p-2 bg-red-100 dark:bg-red-900/30 rounded-lg mr-4">
          <ExclamationTriangleIcon class="h-6 w-6 text-red-600 dark:text-red-400" />
        </div>
        <div>
          <h4 class="text-lg font-semibold text-red-800 dark:text-red-300 mb-1">Error loading privacy settings</h4>
          <p class="text-red-700 dark:text-red-400">{{ privacyStore.error }}</p>
        </div>
      </div>
    </div>

    <!-- Privacy Settings Form -->
    <form v-else-if="privacyStore.settings" @submit.prevent="saveSettings" class="p-8 space-y-8">
      <!-- Cookie Banner Settings -->
      <div class="glass dark:glass-dark rounded-xl p-6 border border-white/20 dark:border-white/10">
        <h4 class="text-lg font-semibold text-slate-900 dark:text-white mb-6">Cookie Banner Settings</h4>
        
        <div class="space-y-6">
          <div class="flex items-center justify-between p-4 bg-white/50 dark:bg-slate-800/50 rounded-xl hover:bg-white/70 dark:hover:bg-slate-700/50 transition-all duration-200">
            <div>
              <label class="text-sm font-medium text-slate-700 dark:text-slate-300">Show Cookie Banner</label>
              <p class="text-xs text-slate-500 dark:text-slate-500">Display a cookie consent banner to visitors</p>
            </div>
            <Switch
              v-model="form.show_cookie_banner"
              :class="[
                form.show_cookie_banner ? 'bg-blue-600' : 'bg-slate-200 dark:bg-slate-600',
                'relative inline-flex h-6 w-11 items-center rounded-full transition-colors'
              ]"
            >
              <span
                :class="[
                  form.show_cookie_banner ? 'translate-x-6' : 'translate-x-1',
                  'inline-block h-4 w-4 transform rounded-full bg-white transition-transform'
                ]"
              />
            </Switch>
          </div>

          <div class="flex items-center justify-between p-4 bg-white/50 dark:bg-slate-800/50 rounded-xl hover:bg-white/70 dark:hover:bg-slate-700/50 transition-all duration-200">
            <div>
              <label class="text-sm font-medium text-slate-700 dark:text-slate-300">Require Explicit Consent</label>
              <p class="text-xs text-slate-500 dark:text-slate-500">Visitors must actively consent before tracking begins</p>
            </div>
            <Switch
              v-model="form.require_explicit_consent"
              :class="[
                form.require_explicit_consent ? 'bg-blue-600' : 'bg-slate-200 dark:bg-slate-600',
                'relative inline-flex h-6 w-11 items-center rounded-full transition-colors'
              ]"
            >
              <span
                :class="[
                  form.require_explicit_consent ? 'translate-x-6' : 'translate-x-1',
                  'inline-block h-4 w-4 transform rounded-full bg-white transition-transform'
                ]"
              />
            </Switch>
          </div>

          <div class="flex items-center justify-between p-4 bg-white/50 dark:bg-slate-800/50 rounded-xl hover:bg-white/70 dark:hover:bg-slate-700/50 transition-all duration-200">
            <div>
              <label class="text-sm font-medium text-slate-700 dark:text-slate-300">Allow Reject All</label>
              <p class="text-xs text-slate-500 dark:text-slate-500">Visitors can reject all non-essential cookies</p>
            </div>
            <Switch
              v-model="form.allow_reject_all"
              :class="[
                form.allow_reject_all ? 'bg-blue-600' : 'bg-slate-200 dark:bg-slate-600',
                'relative inline-flex h-6 w-11 items-center rounded-full transition-colors'
              ]"
            >
              <span
                :class="[
                  form.allow_reject_all ? 'translate-x-6' : 'translate-x-1',
                  'inline-block h-4 w-4 transform rounded-full bg-white transition-transform'
                ]"
              />
            </Switch>
          </div>
        </div>
      </div>

      <!-- Data Collection Settings -->
      <div class="glass dark:glass-dark rounded-xl p-6 border border-white/20 dark:border-white/10">
        <h4 class="text-lg font-semibold text-slate-900 dark:text-white mb-6">Data Collection Settings</h4>
        
        <div class="space-y-6">
          <div class="flex items-center justify-between p-4 bg-white/50 dark:bg-slate-800/50 rounded-xl hover:bg-white/70 dark:hover:bg-slate-700/50 transition-all duration-200">
                          <div>
                <label class="text-sm font-medium text-slate-700 dark:text-slate-300">Collect IP Address</label>
                <p class="text-xs text-slate-500 dark:text-slate-500">Store visitor IP addresses for analytics</p>
              </div>
              <Switch
                v-model="form.collect_ip_address"
                :class="[
                  form.collect_ip_address ? 'bg-green-600' : 'bg-slate-200 dark:bg-slate-600',
                  'relative inline-flex h-6 w-11 items-center rounded-full transition-colors'
                ]"
              >
                <span
                  :class="[
                    form.collect_ip_address ? 'translate-x-6' : 'translate-x-1',
                    'inline-block h-4 w-4 transform rounded-full bg-white transition-transform'
                  ]"
                />
              </Switch>
          </div>

          <div class="flex items-center justify-between p-4 bg-white/50 dark:bg-slate-800/50 rounded-xl hover:bg-white/70 dark:hover:bg-slate-700/50 transition-all duration-200">
            <div>
              <label class="text-sm font-medium text-slate-700 dark:text-slate-300">Collect User Agent</label>
              <p class="text-xs text-slate-500 dark:text-slate-500">Store browser and device information</p>
            </div>
            <Switch
              v-model="form.collect_user_agent"
              :class="[
                form.collect_user_agent ? 'bg-green-600' : 'bg-slate-200 dark:bg-slate-600',
                'relative inline-flex h-6 w-11 items-center rounded-full transition-colors'
              ]"
            >
              <span
                :class="[
                  form.collect_user_agent ? 'translate-x-6' : 'translate-x-1',
                  'inline-block h-4 w-4 transform rounded-full bg-white transition-transform'
                ]"
              />
            </Switch>
          </div>

          <div class="flex items-center justify-between p-4 bg-white/50 dark:bg-slate-800/50 rounded-xl hover:bg-white/70 dark:hover:bg-slate-700/50 transition-all duration-200">
                          <div>
                <label class="text-sm font-medium text-slate-700 dark:text-slate-300">Collect Location</label>
                <p class="text-xs text-slate-500 dark:text-slate-500">Store country/region information from IP</p>
              </div>
              <Switch
                v-model="form.collect_location"
                :class="[
                  form.collect_location ? 'bg-green-600' : 'bg-slate-200 dark:bg-slate-600',
                  'relative inline-flex h-6 w-11 items-center rounded-full transition-colors'
                ]"
              >
                <span
                  :class="[
                    form.collect_location ? 'translate-x-6' : 'translate-x-1',
                    'inline-block h-4 w-4 transform rounded-full bg-white transition-transform'
                  ]"
                />
              </Switch>
          </div>
        </div>
      </div>



      <!-- Save Button -->
      <div class="flex justify-end pt-6 border-t border-slate-200/50 dark:border-slate-700/50">
        <button
          type="submit"
          :disabled="privacyStore.loading"
          class="btn-modern px-8 py-3 gradient-primary text-white rounded-xl hover:shadow-glow transition-all duration-300 text-base font-semibold disabled:opacity-50 disabled:cursor-not-allowed hover-lift flex items-center space-x-2"
        >
          <span>{{ privacyStore.loading ? 'Saving...' : 'Save Settings' }}</span>
          <div v-if="privacyStore.loading" class="w-4 h-4 border-2 border-white/30 border-t-white rounded-full animate-spin"></div>
        </button>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, watch } from 'vue'
import { Switch } from '@headlessui/vue'
import { ExclamationTriangleIcon } from '@heroicons/vue/24/outline'
import { usePrivacyStore, type PrivacySettings } from '../stores/privacy'

interface Props {
  websiteId: string
}

const props = defineProps<Props>()
const privacyStore = usePrivacyStore()

const saving = ref(false)

// Form data
const form = reactive<PrivacySettings>({
  website_id: props.websiteId,
  show_cookie_banner: true,
  require_explicit_consent: true,
  allow_reject_all: true,
  collect_ip_address: true,
  collect_user_agent: true,
  collect_location: true,
  collect_device_info: true,
  privacy_policy_url: '',
  terms_of_service_url: '',
  contact_email: '',
  banner_title: 'We use cookies to enhance your experience',
  banner_message: 'This website uses cookies to analyze traffic and personalize content. You can choose which types of cookies to allow.',
  accept_button_text: 'Accept All',
  reject_button_text: 'Reject All',
  settings_button_text: 'Cookie Settings'
})

// Load settings on mount
onMounted(() => {
  loadSettings()
})

// Watch for settings changes and update form
watch(() => privacyStore.settings, (newSettings) => {
  if (newSettings) {
    Object.assign(form, newSettings)
  }
}, { immediate: true })

// Load privacy settings
const loadSettings = async () => {
  try {
    await privacyStore.fetchPrivacySettings(props.websiteId)
  } catch (error) {
    console.error('Failed to load privacy settings:', error)
  }
}

// Save settings
const saveSettings = async () => {
  try {
    saving.value = true
    await privacyStore.updatePrivacySettings(props.websiteId, form)
    
    // Show success message (you could add a toast notification here)
    console.log('Privacy settings saved successfully')
  } catch (error) {
    console.error('Failed to save privacy settings:', error)
  } finally {
    saving.value = false
  }
}

// Reset form to original values
const resetForm = () => {
  if (privacyStore.settings) {
    Object.assign(form, privacyStore.settings)
  }
}
</script>
