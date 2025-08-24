<template>
  <div class="chart-container">
    <canvas ref="chartCanvas"></canvas>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, watch, computed } from 'vue'
import {
  Chart as ChartJS,
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  LineController,
  Title,
  Tooltip,
  Legend,
  Filler
} from 'chart.js'
import { useThemeStore } from '@/stores/theme'

ChartJS.register(
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  LineController,
  Title,
  Tooltip,
  Legend,
  Filler
)

interface LineChartData {
  labels: string[]
  datasets: {
    label: string
    data: number[]
    borderColor?: string
    backgroundColor?: string
    fill?: boolean
  }[]
}

interface Props {
  data: LineChartData
  title?: string
  height?: number
  options?: any
}

const props = withDefaults(defineProps<Props>(), {
  title: '',
  height: 300,
  options: () => ({})
})

const chartCanvas = ref<HTMLCanvasElement>()
let chart: ChartJS | null = null
const themeStore = useThemeStore()

// Dynamic theme-aware options
const themeOptions = computed(() => {
  const isDark = themeStore.isDark
  
  return {
    responsive: true,
    maintainAspectRatio: false,
    animation: {
      duration: 1000,
      easing: 'easeInOutQuart'
    },
    plugins: {
      legend: {
        position: 'top' as const,
        labels: {
          font: {
            family: 'Inter, sans-serif',
            size: 12,
            weight: 500
          },
          color: isDark ? '#cbd5e1' : '#64748b',
          usePointStyle: true,
          pointStyle: 'circle',
          padding: 20
        }
      },
      title: {
        display: !!props.title,
        text: props.title,
        font: {
          family: 'Inter, sans-serif',
          size: 18,
          weight: 700
        },
        color: isDark ? '#f8fafc' : '#1e293b',
        padding: 20
      },
      tooltip: {
        mode: 'index' as const,
        intersect: false,
        backgroundColor: isDark ? 'rgba(15, 23, 42, 0.95)' : 'rgba(248, 250, 252, 0.95)',
        titleColor: isDark ? '#f1f5f9' : '#1e293b',
        bodyColor: isDark ? '#e2e8f0' : '#475569',
        borderColor: '#3b82f6',
        borderWidth: 2,
        cornerRadius: 12,
        displayColors: true,
        padding: 12,
        titleFont: {
          family: 'Inter, sans-serif',
          size: 14,
          weight: 600
        },
        bodyFont: {
          family: 'Inter, sans-serif',
          size: 13,
          weight: 400
        },
        boxPadding: 6,
        usePointStyle: true
      }
    },
    scales: {
      x: {
        display: true,
        grid: {
          display: false,
          drawBorder: false
        },
        ticks: {
          color: isDark ? '#94a3b8' : '#64748b',
          font: {
            family: 'Inter, sans-serif',
            size: 11,
            weight: 500
          },
          padding: 8
        }
      },
      y: {
        display: true,
        beginAtZero: true,
        grid: {
          color: isDark ? 'rgba(71, 85, 105, 0.2)' : 'rgba(148, 163, 184, 0.1)',
          drawBorder: false,
          lineWidth: 1
        },
        ticks: {
          color: isDark ? '#94a3b8' : '#64748b',
          font: {
            family: 'Inter, sans-serif',
            size: 11,
            weight: 500
          },
          padding: 8,
          callback: function(value: any) {
            if (typeof value === 'number') {
              return value.toLocaleString()
            }
            return value
          }
        }
      }
    },
    interaction: {
      mode: 'nearest' as const,
      axis: 'x' as const,
      intersect: false
    },
    elements: {
      point: {
        radius: 4,
        hoverRadius: 8,
        backgroundColor: '#3b82f6',
        borderColor: isDark ? '#0f172a' : '#ffffff',
        borderWidth: 2,
        hoverBorderWidth: 3
      },
      line: {
        borderWidth: 3,
        borderCapStyle: 'round',
        borderJoinStyle: 'round',
        tension: 0.4
      }
    }
  }
})

const createChart = () => {
  if (!chartCanvas.value) return

  console.log('Creating LineChart with data:', props.data)

  const mergedOptions = {
    ...themeOptions.value,
    ...props.options
  }

  try {
    chart = new ChartJS(chartCanvas.value, {
      type: 'line',
      data: props.data,
      options: mergedOptions
    })
    console.log('LineChart created successfully')
  } catch (error) {
    console.error('Error creating LineChart:', error)
  }
}

const updateChartTheme = () => {
  if (chart) {
    const mergedOptions = {
      ...themeOptions.value,
      ...props.options
    }
    chart.options = mergedOptions
    chart.update('none')
  }
}

const updateChart = () => {
  if (chart) {
    chart.data = props.data
    chart.update('none')
  }
}

// Watch for data changes
watch(() => props.data, updateChart, { deep: true })

// Watch for theme changes
watch(() => themeStore.isDark, updateChartTheme)

onMounted(() => {
  createChart()
})

onUnmounted(() => {
  if (chart) {
    chart.destroy()
  }
})
</script>

<style scoped>
.chart-container {
  position: relative;
  height: 300px;
  width: 100%;
  background: rgba(255, 255, 255, 0.5);
  border-radius: 16px;
  padding: 16px;
  backdrop-filter: blur(8px);
  border: 1px solid rgba(255, 255, 255, 0.2);
  transition: all 0.3s ease;
}

.chart-container:hover {
  background: rgba(255, 255, 255, 0.7);
  transform: translateY(-2px);
  box-shadow: 0 10px 25px -5px rgba(0, 0, 0, 0.1), 0 10px 10px -5px rgba(0, 0, 0, 0.04);
}

:global(.dark) .chart-container {
  background: rgba(0, 0, 0, 0.2);
  border: 1px solid rgba(255, 255, 255, 0.1);
}

:global(.dark) .chart-container:hover {
  background: rgba(0, 0, 0, 0.3);
  box-shadow: 0 10px 25px -5px rgba(0, 0, 0, 0.3), 0 10px 10px -5px rgba(0, 0, 0, 0.1);
}
</style>
