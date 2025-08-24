import { defineStore } from 'pinia'
import { ref, watch } from 'vue'

export type ThemeMode = 'light' | 'dark' | 'system'

export const useThemeStore = defineStore('theme', () => {
  const mode = ref<ThemeMode>('system')
  const isDark = ref(false)

  // Initialize theme from localStorage or system preference
  const initializeTheme = () => {
    const savedMode = localStorage.getItem('theme-mode') as ThemeMode || 'system'
    mode.value = savedMode
    updateTheme()
  }

  // Update theme based on mode
  const updateTheme = () => {
    if (mode.value === 'system') {
      isDark.value = window.matchMedia('(prefers-color-scheme: dark)').matches
    } else {
      isDark.value = mode.value === 'dark'
    }

    // Apply theme to document
    if (isDark.value) {
      document.documentElement.classList.add('dark')
      document.documentElement.style.colorScheme = 'dark'
    } else {
      document.documentElement.classList.remove('dark')
      document.documentElement.style.colorScheme = 'light'
    }
  }

  // Set theme mode
  const setMode = (newMode: ThemeMode) => {
    mode.value = newMode
    localStorage.setItem('theme-mode', newMode)
    updateTheme()
  }

  // Toggle between light and dark
  const toggle = () => {
    setMode(isDark.value ? 'light' : 'dark')
  }

  // Watch for system theme changes
  const mediaQuery = window.matchMedia('(prefers-color-scheme: dark)')
  mediaQuery.addEventListener('change', () => {
    if (mode.value === 'system') {
      updateTheme()
    }
  })

  // Watch mode changes
  watch(mode, updateTheme)

  return {
    mode,
    isDark,
    initializeTheme,
    setMode,
    toggle,
    updateTheme
  }
})
