<template>
  <div class="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
    <div class="mb-6">
      <h3 class="text-lg font-semibold text-gray-900">Privacy Settings</h3>
      <p class="text-sm text-gray-600 mt-1">
        Configure how your website handles user privacy and data collection
      </p>
    </div>

    <!-- Loading State -->
    <div v-if="privacyStore.loading" class="text-center py-8">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600 mx-auto"></div>
      <p class="mt-2 text-gray-600">Loading privacy settings...</p>
    </div>

    <!-- Error State -->
    <div v-else-if="privacyStore.error" class="bg-red-50 border border-red-200 rounded-lg p-4 mb-6">
      <div class="flex">
        <ExclamationTriangleIcon class="h-5 w-5 text-red-400" />
        <div class="ml-3">
          <h3 class="text-sm font-medium text-red-800">Error loading privacy settings</h3>
          <p class="mt-1 text-sm text-red-700">{{ privacyStore.error }}</p>
        </div>
      </div>
    </div>

    <!-- Privacy Settings Form -->
    <form v-else-if="privacyStore.settings" @submit.prevent="saveSettings" class="space-y-6">
      <!-- Cookie Banner Settings -->
      <div class="border border-gray-200 rounded-lg p-4">
        <h4 class="text-md font-medium text-gray-900 mb-4">Cookie Banner Settings</h4>
        
        <div class="space-y-4">
          <div class="flex items-center justify-between">
            <div>
              <label class="text-sm font-medium text-gray-700">Show Cookie Banner</label>
              <p class="text-xs text-gray-500">Display a cookie consent banner to visitors</p>
            </div>
            <Switch
              v-model="form.show_cookie_banner"
              :class="[
                form.show_cookie_banner ? 'bg-blue-600' : 'bg-gray-200',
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

          <div class="flex items-center justify-between">
            <div>
              <label class="text-sm font-medium text-gray-700">Require Explicit Consent</label>
              <p class="text-xs text-gray-500">Visitors must actively consent before tracking begins</p>
            </div>
            <Switch
              v-model="form.require_explicit_consent"
              :class="[
                form.require_explicit_consent ? 'bg-blue-600' : 'bg-gray-200',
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

          <div class="flex items-center justify-between">
            <div>
              <label class="text-sm font-medium text-gray-700">Allow Reject All</label>
              <p class="text-xs text-gray-500">Visitors can reject all non-essential cookies</p>
            </div>
            <Switch
              v-model="form.allow_reject_all"
              :class="[
                form.allow_reject_all ? 'bg-blue-600' : 'bg-gray-200',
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
      <div class="border border-gray-200 rounded-lg p-4">
        <h4 class="text-md font-medium text-gray-900 mb-4">Data Collection Settings</h4>
        
        <div class="space-y-4">
          <div class="flex items-center justify-between">
            <div>
              <label class="text-sm font-medium text-gray-700">Collect IP Address</label>
              <p class="text-xs text-gray-500">Store visitor IP addresses (anonymized after 90 days)</p>
            </div>
            <Switch
              v-model="form.collect_ip_address"
              :class="[
                form.collect_ip_address ? 'bg-blue-600' : 'bg-gray-200',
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

          <div class="flex items-center justify-between">
            <div>
              <label class="text-sm font-medium text-gray-700">Collect User Agent</label>
              <p class="text-xs text-gray-500">Store browser and device information</p>
            </div>
            <Switch
              v-model="form.collect_user_agent"
              :class="[
                form.collect_user_agent ? 'bg-blue-600' : 'bg-gray-200',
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

          <div class="flex items-center justify-between">
            <div>
              <label class="text-sm font-medium text-gray-700">Collect Location</label>
              <p class="text-xs text-gray-500">Store country/region information from IP</p>
            </div>
            <Switch
              v-model="form.collect_location"
              :class="[
                form.collect_location ? 'bg-blue-600' : 'bg-gray-200',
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

          <div class="flex items-center justify-between">
            <div>
              <label class="text-sm font-medium text-gray-700">Collect Device Info</label>
              <p class="text-xs text-gray-500">Store screen resolution and device type</p>
            </div>
            <Switch
              v-model="form.collect_device_info"
              :class="[
                form.collect_device_info ? 'bg-blue-600' : 'bg-gray-200',
                'relative inline-flex h-6 w-11 items-center rounded-full transition-colors'
              ]"
            >
              <span
                :class="[
                  form.collect_device_info ? 'translate-x-6' : 'translate-x-1',
                  'inline-block h-4 w-4 transform rounded-full bg-white transition-transform'
                ]"
              />
            </Switch>
          </div>
        </div>
      </div>

      <!-- Banner Customization -->
      <div class="border border-gray-200 rounded-lg p-4">
        <h4 class="text-md font-medium text-gray-900 mb-4">Banner Customization</h4>
        
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">Banner Title</label>
            <input
              v-model="form.banner_title"
              type="text"
              class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
              placeholder="We use cookies to enhance your experience"
            />
          </div>

          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">Accept Button Text</label>
            <input
              v-model="form.accept_button_text"
              type="text"
              class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
              placeholder="Accept All"
            />
          </div>

          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">Reject Button Text</label>
            <input
              v-model="form.reject_button_text"
              type="text"
              class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
              placeholder="Reject All"
            />
          </div>

          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">Settings Button Text</label>
            <input
              v-model="form.settings_button_text"
              type="text"
              class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
              placeholder="Cookie Settings"
            />
          </div>
        </div>

        <div class="mt-4">
          <label class="block text-sm font-medium text-gray-700 mb-2">Banner Message</label>
          <textarea
            v-model="form.banner_message"
            rows="3"
            class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
            placeholder="This website uses cookies to analyze traffic and personalize content..."
          ></textarea>
        </div>
      </div>

      <!-- Contact Information -->
      <div class="border border-gray-200 rounded-lg p-4">
        <h4 class="text-md font-medium text-gray-900 mb-4">Contact Information</h4>
        
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">Contact Email</label>
            <input
              v-model="form.contact_email"
              type="email"
              class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
              placeholder="privacy@yourwebsite.com"
            />
          </div>

          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">Privacy Policy URL</label>
            <input
              v-model="form.privacy_policy_url"
              type="url"
              class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
              placeholder="https://yourwebsite.com/privacy"
            />
          </div>

          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">Terms of Service URL</label>
            <input
              v-model="form.terms_of_service_url"
              type="url"
              class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
              placeholder="https://yourwebsite.com/terms"
            />
          </div>
        </div>
      </div>

      <!-- Save Button -->
      <div class="flex justify-end space-x-3">
        <button
          type="button"
          @click="resetForm"
          class="px-4 py-2 border border-gray-300 rounded-md text-sm font-medium text-gray-700 hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
        >
          Reset
        </button>
        <button
          type="submit"
          :disabled="saving"
          class="px-4 py-2 bg-blue-600 border border-transparent rounded-md text-sm font-medium text-white hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50 disabled:cursor-not-allowed"
        >
          <span v-if="saving" class="flex items-center">
            <div class="animate-spin rounded-full h-4 w-4 border-b-2 border-white mr-2"></div>
            Saving...
          </span>
          <span v-else>Save Settings</span>
        </button>
      </div>
    </form>

    <!-- No Settings State -->
    <div v-else class="text-center py-8">
      <div class="text-gray-400 mb-4">
        <svg class="h-12 w-12 mx-auto" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" 
                d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z" />
        </svg>
      </div>
      <h3 class="text-lg font-medium text-gray-900 mb-2">No Privacy Settings Found</h3>
      <p class="text-gray-600 mb-4">Privacy settings for this website could not be loaded.</p>
      <button
        @click="loadSettings"
        class="bg-blue-600 text-white px-4 py-2 rounded-md hover:bg-blue-700 transition-colors"
      >
        Try Again
      </button>
    </div>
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
