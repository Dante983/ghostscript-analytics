import { ref, computed } from 'vue'
import { defineStore } from 'pinia'
import axios from 'axios'

export interface Website {
  id: number
  user_id: number
  name: string
  domain: string
  tracking_id: string
  is_active: boolean
  created_at: string
  updated_at: string
}

export interface CreateWebsiteRequest {
  name: string
  domain: string
}

export interface UpdateWebsiteRequest {
  name: string
  domain: string
}

export interface WebsitesResponse {
  websites: Website[]
}

export interface WebsiteResponse {
  website: Website
}

export const useWebsiteStore = defineStore('website', () => {
  const websites = ref<Website[]>([])
  const currentWebsite = ref<Website | null>(null)
  const isLoading = ref(false)
  const error = ref<string | null>(null)

  // Computed
  const activeWebsites = computed(() => 
    websites.value.filter(website => website.is_active)
  )
  
  const websiteCount = computed(() => websites.value.length)

  // Actions
  const setError = (message: string) => {
    error.value = message
    setTimeout(() => {
      error.value = null
    }, 5000)
  }

  const fetchWebsites = async (): Promise<void> => {
    try {
      isLoading.value = true
      error.value = null

      const response = await axios.get<WebsitesResponse>(
        'http://localhost:8000/api/v1/websites'
      )

      websites.value = response.data.websites || []
    } catch (err: any) {
      const message = err.response?.data?.error || 'Failed to fetch websites'
      setError(message)
    } finally {
      isLoading.value = false
    }
  }

  const createWebsite = async (data: CreateWebsiteRequest): Promise<Website | null> => {
    try {
      isLoading.value = true
      error.value = null

      const response = await axios.post<WebsiteResponse>(
        'http://localhost:8000/api/v1/websites',
        data
      )

      const newWebsite = response.data.website
      websites.value.push(newWebsite)
      
      return newWebsite
    } catch (err: any) {
      const message = err.response?.data?.error || 'Failed to create website'
      setError(message)
      return null
    } finally {
      isLoading.value = false
    }
  }

  const updateWebsite = async (id: number, data: UpdateWebsiteRequest): Promise<Website | null> => {
    try {
      isLoading.value = true
      error.value = null

      const response = await axios.put<WebsiteResponse>(
        `http://localhost:8000/api/v1/websites/${id}`,
        data
      )

      const updatedWebsite = response.data.website
      
      // Update in local array
      const index = websites.value.findIndex(w => w.id === id)
      if (index !== -1) {
        websites.value[index] = updatedWebsite
      }
      
      return updatedWebsite
    } catch (err: any) {
      const message = err.response?.data?.error || 'Failed to update website'
      setError(message)
      return null
    } finally {
      isLoading.value = false
    }
  }

  const deleteWebsite = async (id: number): Promise<boolean> => {
    try {
      isLoading.value = true
      error.value = null

      await axios.delete(`http://localhost:8000/api/v1/websites/${id}`)
      
      // Remove from local array
      websites.value = websites.value.filter(w => w.id !== id)
      
      return true
    } catch (err: any) {
      const message = err.response?.data?.error || 'Failed to delete website'
      setError(message)
      return false
    } finally {
      isLoading.value = false
    }
  }

  const getWebsiteById = (id: number): Website | undefined => {
    return websites.value.find(website => website.id === id)
  }

  const setCurrentWebsite = (website: Website | null) => {
    currentWebsite.value = website
  }

  return {
    // State
    websites,
    currentWebsite,
    isLoading,
    error,
    
    // Computed
    activeWebsites,
    websiteCount,
    
    // Actions
    fetchWebsites,
    createWebsite,
    updateWebsite,
    deleteWebsite,
    getWebsiteById,
    setCurrentWebsite,
    setError
  }
})
