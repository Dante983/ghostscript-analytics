<template>
  <div class="relative">
    <button
      @click="handleToggle"
      class="relative flex items-center justify-center w-10 h-10 rounded-full bg-white/10 hover:bg-white/20 dark:bg-black/10 dark:hover:bg-black/20 transition-all duration-300 backdrop-blur-sm border border-white/20 dark:border-white/10 group"
      :title="`Switch to ${isDark ? 'light' : 'dark'} theme`"
    >
      <!-- Sun Icon -->
      <SunIcon
        class="absolute w-5 h-5 text-amber-500 transition-all duration-500 transform"
        :class="isDark ? 'opacity-0 scale-0 rotate-180' : 'opacity-100 scale-100 rotate-0'"
      />
      
      <!-- Moon Icon -->
      <MoonIcon
        class="absolute w-5 h-5 text-blue-400 transition-all duration-500 transform"
        :class="isDark ? 'opacity-100 scale-100 rotate-0' : 'opacity-0 scale-0 -rotate-180'"
      />
      
      <!-- Animated background glow -->
      <div
        class="absolute inset-0 rounded-full opacity-0 group-hover:opacity-100 transition-opacity duration-300"
        :class="isDark ? 'bg-gradient-to-r from-blue-400/20 to-purple-400/20' : 'bg-gradient-to-r from-amber-400/20 to-orange-400/20'"
      ></div>
    </button>

    <!-- Tooltip -->
    <div
      class="absolute bottom-full left-1/2 transform -translate-x-1/2 mb-2 px-3 py-2 text-xs font-medium text-white bg-gray-900 rounded-lg shadow-lg opacity-0 group-hover:opacity-100 transition-opacity duration-200 pointer-events-none whitespace-nowrap"
    >
      {{ isDark ? 'Switch to light mode' : 'Switch to dark mode' }}
      <div class="absolute top-full left-1/2 transform -translate-x-1/2 w-0 h-0 border-l-4 border-r-4 border-t-4 border-transparent border-t-gray-900"></div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { SunIcon, MoonIcon } from '@heroicons/vue/24/outline'
import { useThemeStore } from '@/stores/theme'

const themeStore = useThemeStore()
const { isDark, toggle } = themeStore

const handleToggle = () => {
  // Add a subtle haptic feedback effect
  if ('vibrate' in navigator) {
    navigator.vibrate(50)
  }
  
  toggle()
}
</script>

<style scoped>
/* Additional glow effect for the toggle */
.group:hover {
  box-shadow: 0 0 20px rgba(59, 130, 246, 0.3);
}

.dark .group:hover {
  box-shadow: 0 0 20px rgba(147, 197, 253, 0.3);
}
</style>
