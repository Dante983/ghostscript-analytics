<template>
  <div class="chart-container">
    <canvas ref="chartCanvas"></canvas>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, watch } from 'vue'
import {
  Chart as ChartJS,
  CategoryScale,
  LinearScale,
  BarElement,
  BarController,
  Title,
  Tooltip,
  Legend
} from 'chart.js'

ChartJS.register(
  CategoryScale,
  LinearScale,
  BarElement,
  BarController,
  Title,
  Tooltip,
  Legend
)

interface BarChartData {
  labels: string[]
  datasets: {
    label: string
    data: number[]
    backgroundColor?: string | string[]
    borderColor?: string | string[]
    borderWidth?: number
  }[]
}

interface Props {
  data: BarChartData
  title?: string
  height?: number
  horizontal?: boolean
  options?: any
}

const props = withDefaults(defineProps<Props>(), {
  title: '',
  height: 300,
  horizontal: false,
  options: () => ({})
})

const chartCanvas = ref<HTMLCanvasElement>()
let chart: ChartJS | null = null

const defaultOptions = {
  responsive: true,
  maintainAspectRatio: false,
  indexAxis: props.horizontal ? 'y' as const : 'x' as const,
  plugins: {
    legend: {
      position: 'top' as const,
      display: false
    },
    title: {
      display: !!props.title,
      text: props.title,
      font: {
        size: 16,
        weight: 600
      }
    },
    tooltip: {
      backgroundColor: 'rgba(17, 24, 39, 0.9)',
      titleColor: '#fff',
      bodyColor: '#fff',
      borderColor: '#4f46e5',
      borderWidth: 1,
      cornerRadius: 8,
      displayColors: false,
    }
  },
  scales: {
    x: {
      display: true,
      grid: {
        display: !props.horizontal,
        color: '#f3f4f6'
      },
      ticks: {
        color: '#6b7280',
        callback: function(value: any) {
          if (typeof value === 'number' && !props.horizontal) {
            return value.toLocaleString()
          }
          return value
        }
      }
    },
    y: {
      display: true,
      grid: {
        display: props.horizontal,
        color: '#f3f4f6'
      },
      ticks: {
        color: '#6b7280',
        callback: function(value: any) {
          if (typeof value === 'number' && props.horizontal) {
            return value.toLocaleString()
          }
          return value
        }
      }
    }
  }
}

const createChart = () => {
  if (!chartCanvas.value) return

  console.log('Creating BarChart with data:', props.data)

  const mergedOptions = {
    ...defaultOptions,
    ...props.options
  }

  try {
    chart = new ChartJS(chartCanvas.value, {
      type: 'bar',
      data: props.data,
      options: mergedOptions
    })
    console.log('BarChart created successfully')
  } catch (error) {
    console.error('Error creating BarChart:', error)
  }
}

const updateChart = () => {
  if (chart) {
    chart.data = props.data
    chart.update('none')
  }
}

watch(() => props.data, updateChart, { deep: true })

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
}
</style>
