import './assets/main.css'

import { createApp } from 'vue'
import { createPinia } from 'pinia'
import axios from 'axios'

import App from './App.vue'
import router from './router'

// Configure axios base URL for development
// API base URL will be set by individual stores using the config

const app = createApp(App)

app.use(createPinia())
app.use(router)

app.mount('#app')
