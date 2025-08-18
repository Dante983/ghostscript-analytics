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
  PointElement,
  LineElement,
  LineController,
  Title,
  Tooltip,
  Legend,
  Filler
} from 'chart.js'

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

const defaultOptions = {
  responsive: true,
  maintainAspectRatio: false,
  plugins: {
    legend: {
      position: 'top' as const,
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
      mode: 'index' as const,
      intersect: false,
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
        display: false
      },
      ticks: {
        color: '#6b7280'
      }
    },
    y: {
      display: true,
      grid: {
        color: '#f3f4f6'
      },
      ticks: {
        color: '#6b7280',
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
  }
}

const createChart = () => {
  if (!chartCanvas.value) return

  console.log('Creating LineChart with data:', props.data)

  const mergedOptions = {
    ...defaultOptions,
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
