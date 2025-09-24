import { ref, computed } from 'vue'
import { defineStore } from 'pinia'
import axios from 'axios'
import { getApiUrl } from '@/config/api'

export interface User {
  id: number
  email: string
  first_name: string
  last_name: string
  is_active: boolean
  is_verified: boolean
  plan_type: string
  created_at: string
  updated_at: string
}

export interface LoginCredentials {
  email: string
  password: string
}

export interface RegisterCredentials {
  email: string
  password: string
  first_name: string
  last_name: string
  intended_plan?: string
}

export interface AuthResponse {
  token: string
  user: User
}

export interface RegisterResponse {
  message: string
  user: User
  requires_confirmation?: boolean
  token?: string
}

export const useAuthStore = defineStore('auth', () => {
  const user = ref<User | null>(null)
  const token = ref<string | null>(localStorage.getItem('auth_token'))
  const isLoading = ref(false)
  const error = ref<string | null>(null)

  // Computed
  const isAuthenticated = computed(() => !!token.value && !!user.value)
  const userName = computed(() => 
    user.value ? `${user.value.first_name} ${user.value.last_name}` : ''
  )

  // Configure axios with token
  const setAuthHeader = (authToken: string | null) => {
    if (authToken) {
      axios.defaults.headers.common['Authorization'] = `Bearer ${authToken}`
    } else {
      delete axios.defaults.headers.common['Authorization']
    }
  }

  // Initialize auth header if token exists
  if (token.value) {
    setAuthHeader(token.value)
  }

  // Actions
  const setError = (message: string) => {
    error.value = message
    setTimeout(() => {
      error.value = null
    }, 5000)
  }

  const setUser = (userData: User) => {
    user.value = userData
  }

  const setToken = (authToken: string) => {
    token.value = authToken
    localStorage.setItem('auth_token', authToken)
    setAuthHeader(authToken)
  }

  const clearAuth = () => {
    user.value = null
    token.value = null
    localStorage.removeItem('auth_token')
    setAuthHeader(null)
  }

  const register = async (credentials: RegisterCredentials): Promise<{ success: boolean; requiresConfirmation?: boolean }> => {
    try {
      isLoading.value = true
      error.value = null

      // Include intended plan from localStorage if not already provided
      const registrationData = {
        ...credentials,
        intended_plan: credentials.intended_plan || localStorage.getItem('intended_plan') || undefined
      }

      const response = await axios.post<RegisterResponse>(
        getApiUrl('/auth/register'),
        registrationData
      )

      // Check if email confirmation is required
      if (response.data.requires_confirmation) {
        setUser(response.data.user)
        return { success: true, requiresConfirmation: true }
      }

      // If no confirmation required, set token and user
      if (response.data.token) {
        setToken(response.data.token)
      }
      setUser(response.data.user)
      
      return { success: true, requiresConfirmation: false }
    } catch (err: any) {
      const message = err.response?.data?.error || 'Registration failed'
      setError(message)
      return { success: false, requiresConfirmation: false }
    } finally {
      isLoading.value = false
    }
  }

  const login = async (credentials: LoginCredentials): Promise<boolean> => {
    try {
      isLoading.value = true
      error.value = null

      const response = await axios.post<AuthResponse>(
        getApiUrl('/auth/login'),
        credentials
      )

      setToken(response.data.token)
      setUser(response.data.user)
      
      return true
    } catch (err: any) {
      const message = err.response?.data?.error || 'Login failed'
      setError(message)
      return false
    } finally {
      isLoading.value = false
    }
  }

  const logout = () => {
    clearAuth()
  }

  const fetchProfile = async (): Promise<void> => {
    try {
      const response = await axios.get<User>(getApiUrl('/user/profile'))
      setUser(response.data)
    } catch (err: any) {
      console.error('Failed to fetch profile:', err)
      // If profile fetch fails, token might be invalid
      if (err.response?.status === 401) {
        clearAuth()
      }
    }
  }

  const updateProfile = async (data: Partial<User>): Promise<boolean> => {
    try {
      isLoading.value = true
      error.value = null

      const response = await axios.put<User>(
        getApiUrl('/user/profile'),
        data
      )

      setUser(response.data)
      return true
    } catch (err: any) {
      const message = err.response?.data?.error || 'Profile update failed'
      setError(message)
      return false
    } finally {
      isLoading.value = false
    }
  }

  const resendConfirmationEmail = async (email: string): Promise<boolean> => {
    try {
      isLoading.value = true
      error.value = null

      await axios.post(
        getApiUrl('/auth/resend-confirmation'),
        { email }
      )

      return true
    } catch (err: any) {
      const message = err.response?.data?.error || 'Failed to resend confirmation email'
      setError(message)
      return false
    } finally {
      isLoading.value = false
    }
  }

  // Initialize user if token exists
  const initialize = async () => {
    if (token.value && !user.value) {
      await fetchProfile()
    }
  }

  return {
    // State
    user,
    token,
    isLoading,
    error,
    
    // Computed
    isAuthenticated,
    userName,
    
    // Actions
    register,
    login,
    logout,
    fetchProfile,
    updateProfile,
    resendConfirmationEmail,
    initialize,
    setError,
    setUser,
    setToken,
    clearAuth
  }
})
