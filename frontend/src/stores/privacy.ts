import { defineStore } from 'pinia'
import axios from 'axios'
import { getApiUrl } from '@/config/api'

// Privacy Settings Interface
export interface PrivacySettings {
  id?: number
  website_id: string
  show_cookie_banner: boolean
  require_explicit_consent: boolean
  allow_reject_all: boolean
  collect_ip_address: boolean
  collect_user_agent: boolean
  collect_location: boolean
  collect_device_info: boolean
  privacy_policy_url: string
  terms_of_service_url: string
  contact_email: string
  banner_title: string
  banner_message: string
  accept_button_text: string
  reject_button_text: string
  settings_button_text: string
  created_at?: string
  updated_at?: string
}

// Consent Request Interface
export interface ConsentRequest {
  website_id: string
  visitor_id: string
  session_id: string
  analytics_consent: boolean
  marketing_consent: boolean
  preferences_consent: boolean
}

// Consent Response Interface
export interface ConsentResponse {
  success: boolean
  message: string
  consent_id?: number
  tracking_allowed: boolean
}

// Data Deletion Request Interface
export interface DataDeletionRequest {
  website_id: string
  visitor_id: string
  email: string
  reason?: string
}

// Privacy Audit Log Interface
export interface PrivacyAuditLog {
  id: number
  website_id: string
  user_id?: number
  visitor_id: string
  action: string
  action_type: string
  description: string
  ip_address: string
  user_agent: string
  request_data: string
  timestamp: string
  created_at: string
}

// Privacy Policy Interface
export interface PrivacyPolicy {
  title: string
  last_updated: string
  website_id: string
  sections: Array<{
    title: string
    content: string
    items: string[]
  }>
}

// Privacy State Interface
interface PrivacyState {
  settings: PrivacySettings | null
  auditLogs: PrivacyAuditLog[]
  privacyPolicy: PrivacyPolicy | null
  loading: boolean
  error: string | null
}

export const usePrivacyStore = defineStore('privacy', {
  state: (): PrivacyState => ({
    settings: null,
    auditLogs: [],
    privacyPolicy: null,
    loading: false,
    error: null
  }),

  getters: {
    hasSettings: (state) => !!state.settings,
    isConsentRequired: (state) => state.settings?.require_explicit_consent ?? true,
    canCollectData: (state) => {
      if (!state.settings) return true
      return state.settings.collect_ip_address || 
             state.settings.collect_user_agent || 
             state.settings.collect_location || 
             state.settings.collect_device_info
    }
  },

  actions: {
    // Set error message
    setError(message: string) {
      this.error = message
      setTimeout(() => {
        this.error = null
      }, 5000)
    },

    // Clear error
    clearError() {
      this.error = null
    },

    // Fetch privacy settings for a website
    async fetchPrivacySettings(websiteId: string) {
      try {
        this.loading = true
        this.error = null

        const response = await axios.get<PrivacySettings>(
          getApiUrl(`/privacy/settings/${websiteId}`)
        )

        this.settings = response.data
      } catch (err: any) {
        this.setError(err.response?.data?.error || 'Failed to fetch privacy settings')
        throw err
      } finally {
        this.loading = false
      }
    },

    // Update privacy settings
    async updatePrivacySettings(websiteId: string, settings: Partial<PrivacySettings>) {
      try {
        this.loading = true
        this.error = null

        const response = await axios.put(
          getApiUrl(`/privacy/settings/${websiteId}`),
          settings
        )

        // Refresh settings after update
        await this.fetchPrivacySettings(websiteId)
        
        return response.data
      } catch (err: any) {
        this.setError(err.response?.data?.error || 'Failed to update privacy settings')
        throw err
      } finally {
        this.loading = false
      }
    },

    // Process visitor consent
    async processConsent(consentRequest: ConsentRequest): Promise<ConsentResponse> {
      try {
        this.error = null

        const response = await axios.post<ConsentResponse>(
          getApiUrl('/privacy/consent'),
          consentRequest
        )

        return response.data
      } catch (err: any) {
        this.setError(err.response?.data?.error || 'Failed to process consent')
        throw err
      }
    },

    // Request data deletion
    async requestDataDeletion(deletionRequest: DataDeletionRequest) {
      try {
        this.error = null

        const response = await axios.post(
          getApiUrl('/privacy/deletion-request'),
          deletionRequest
        )

        return response.data
      } catch (err: any) {
        this.setError(err.response?.data?.error || 'Failed to request data deletion')
        throw err
      }
    },

    // Check tracking permission
    async checkTrackingPermission(websiteId: string, visitorId: string): Promise<boolean> {
      try {
        this.error = null

        const response = await axios.get(
          getApiUrl('/privacy/tracking-permission'),
          {
            params: { website_id: websiteId, visitor_id: visitorId }
          }
        )

        return response.data.tracking_allowed
      } catch (err: any) {
        this.setError(err.response?.data?.error || 'Failed to check tracking permission')
        // Default to allowing tracking if check fails
        return true
      }
    },

    // Fetch privacy policy
    async fetchPrivacyPolicy(websiteId: string) {
      try {
        this.loading = true
        this.error = null

        const response = await axios.get<{privacy_policy: PrivacyPolicy}>(
          getApiUrl(`/privacy/policy/${websiteId}`)
        )

        this.privacyPolicy = response.data.privacy_policy
      } catch (err: any) {
        this.setError(err.response?.data?.error || 'Failed to fetch privacy policy')
        throw err
      } finally {
        this.loading = false
      }
      },

    // Fetch privacy audit logs
    async fetchAuditLogs(websiteId: string, limit: number = 100) {
      try {
        this.loading = true
        this.error = null

        const response = await axios.get<{logs: PrivacyAuditLog[]}>(
          getApiUrl(`/privacy/audit/${websiteId}`),
          {
            params: { limit }
          }
        )

        this.auditLogs = response.data.logs
      } catch (err: any) {
        this.setError(err.response?.data?.error || 'Failed to fetch audit logs')
        throw err
      } finally {
        this.loading = false
      }
    },

    // Generate default privacy settings for a new website
    generateDefaultSettings(websiteId: string): PrivacySettings {
      return {
        website_id: websiteId,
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
      }
    },

    // Reset store state
    reset() {
      this.settings = null
      this.auditLogs = []
      this.privacyPolicy = null
      this.loading = false
      this.error = null
    }
  }
})
