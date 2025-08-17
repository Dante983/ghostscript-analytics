<template>
  <div class="min-h-screen bg-gray-50">
    <!-- Header -->
    <header class="bg-white shadow-sm border-b border-gray-200">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="flex justify-between items-center h-16">
          <!-- Logo and Navigation -->
          <div class="flex items-center">
            <h1 class="text-xl font-semibold text-gray-900">Dashboard</h1>
          </div>

          <!-- User Menu -->
          <div class="flex items-center space-x-4">
            <span class="text-sm text-gray-700">{{ authStore.userName }}</span>
            <button
              @click="handleLogout"
              class="bg-red-600 text-white px-4 py-2 rounded-lg hover:bg-red-700 transition-colors text-sm font-medium"
            >
              Logout
            </button>
          </div>
        </div>
      </div>
    </header>

    <!-- Main Content -->
    <main class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <!-- Welcome Section -->
      <div class="mb-8">
        <h2 class="text-2xl font-bold text-gray-900 mb-2">
          Welcome back, {{ authStore.user?.first_name }}!
        </h2>
        <p class="text-gray-600">
          Manage your websites and view analytics from your dashboard.
        </p>
      </div>

      <!-- Stats Cards -->
      <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
        <div class="bg-white rounded-lg shadow p-6">
          <div class="flex items-center">
            <div class="p-2 bg-blue-100 rounded-lg">
              <GlobeAltIcon class="h-6 w-6 text-blue-600" />
            </div>
            <div class="ml-4">
              <h3 class="text-sm font-medium text-gray-900">Total Websites</h3>
              <p class="text-2xl font-bold text-gray-900">{{ websiteStore.websiteCount }}</p>
            </div>
          </div>
        </div>

        <div class="bg-white rounded-lg shadow p-6">
          <div class="flex items-center">
            <div class="p-2 bg-green-100 rounded-lg">
              <CheckCircleIcon class="h-6 w-6 text-green-600" />
            </div>
            <div class="ml-4">
              <h3 class="text-sm font-medium text-gray-900">Active Sites</h3>
              <p class="text-2xl font-bold text-gray-900">{{ websiteStore.activeWebsites.length }}</p>
            </div>
          </div>
        </div>

        <div class="bg-white rounded-lg shadow p-6">
          <div class="flex items-center">
            <div class="p-2 bg-purple-100 rounded-lg">
              <UserIcon class="h-6 w-6 text-purple-600" />
            </div>
            <div class="ml-4">
              <h3 class="text-sm font-medium text-gray-900">Plan</h3>
              <p class="text-2xl font-bold text-gray-900 capitalize">{{ authStore.user?.plan_type }}</p>
            </div>
          </div>
        </div>
      </div>

      <!-- Websites Section -->
      <div class="bg-white rounded-lg shadow">
        <div class="px-6 py-4 border-b border-gray-200">
          <div class="flex justify-between items-center">
            <h3 class="text-lg font-medium text-gray-900">Your Websites</h3>
            <button
              @click="showCreateModal = true"
              class="bg-blue-600 text-white px-4 py-2 rounded-lg hover:bg-blue-700 transition-colors text-sm font-medium flex items-center"
            >
              <PlusIcon class="h-4 w-4 mr-2" />
              Add Website
            </button>
          </div>
        </div>

        <!-- Loading State -->
        <div v-if="websiteStore.isLoading" class="p-8 text-center">
          <div class="w-8 h-8 border-2 border-blue-600 border-t-transparent rounded-full animate-spin mx-auto mb-4"></div>
          <p class="text-gray-600">Loading websites...</p>
        </div>

        <!-- Empty State -->
        <div v-else-if="websiteStore.websites.length === 0" class="p-8 text-center">
          <GlobeAltIcon class="h-12 w-12 text-gray-400 mx-auto mb-4" />
          <h4 class="text-lg font-medium text-gray-900 mb-2">No websites yet</h4>
          <p class="text-gray-600 mb-4">Get started by adding your first website to track analytics.</p>
          <button
            @click="showCreateModal = true"
            class="bg-blue-600 text-white px-6 py-2 rounded-lg hover:bg-blue-700 transition-colors font-medium"
          >
            Add Your First Website
          </button>
        </div>

        <!-- Websites List -->
        <div v-else class="divide-y divide-gray-200">
          <div
            v-for="website in websiteStore.websites"
            :key="website.id"
            class="p-6 hover:bg-gray-50 transition-colors"
          >
            <div class="flex items-center justify-between">
              <div class="flex-1">
                <div class="flex items-center">
                  <h4 class="text-lg font-medium text-gray-900">{{ website.name }}</h4>
                  <span
                    v-if="website.is_active"
                    class="ml-3 inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-green-100 text-green-800"
                  >
                    Active
                  </span>
                  <span
                    v-else
                    class="ml-3 inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-red-100 text-red-800"
                  >
                    Inactive
                  </span>
                </div>
                <p class="text-gray-600 mt-1">{{ website.domain }}</p>
                <p class="text-sm text-gray-500 mt-1">
                  Tracking ID: <code class="bg-gray-100 px-2 py-1 rounded text-xs">{{ website.tracking_id }}</code>
                </p>
              </div>
              <div class="flex items-center space-x-3">
                <button
                  @click="viewAnalytics(website)"
                  class="text-blue-600 hover:text-blue-700 font-medium text-sm"
                >
                  View Analytics
                </button>
                <button
                  @click="editWebsite(website)"
                  class="text-gray-600 hover:text-gray-700 font-medium text-sm"
                >
                  Edit
                </button>
                <button
                  @click="deleteWebsite(website)"
                  class="text-red-600 hover:text-red-700 font-medium text-sm"
                >
                  Delete
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Error Message -->
      <div v-if="websiteStore.error" class="mt-4 bg-red-50 border border-red-200 rounded-lg p-4">
        <div class="flex items-center">
          <ExclamationTriangleIcon class="h-5 w-5 text-red-400 mr-2" />
          <p class="text-red-700 text-sm">{{ websiteStore.error }}</p>
        </div>
      </div>
    </main>

    <!-- Create Website Modal -->
    <div v-if="showCreateModal" class="fixed inset-0 bg-gray-600 bg-opacity-50 flex items-center justify-center p-4 z-50">
      <div class="bg-white rounded-lg shadow-xl max-w-md w-full">
        <div class="px-6 py-4 border-b border-gray-200">
          <h3 class="text-lg font-medium text-gray-900">Add New Website</h3>
        </div>
        <form @submit.prevent="handleCreateWebsite" class="p-6 space-y-4">
          <div>
            <label for="name" class="block text-sm font-medium text-gray-700 mb-2">
              Website Name
            </label>
            <input
              id="name"
              v-model="createForm.name"
              type="text"
              required
              class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
              placeholder="My Awesome Website"
            />
          </div>
          <div>
            <label for="domain" class="block text-sm font-medium text-gray-700 mb-2">
              Domain
            </label>
            <input
              id="domain"
              v-model="createForm.domain"
              type="text"
              required
              class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
              placeholder="example.com"
            />
          </div>
          <div class="flex justify-end space-x-3 pt-4">
            <button
              type="button"
              @click="showCreateModal = false"
              class="px-4 py-2 text-sm font-medium text-gray-700 bg-gray-100 rounded-lg hover:bg-gray-200 transition-colors"
            >
              Cancel
            </button>
            <button
              type="submit"
              :disabled="websiteStore.isLoading"
              class="px-4 py-2 text-sm font-medium text-white bg-blue-600 rounded-lg hover:bg-blue-700 transition-colors disabled:bg-gray-300"
            >
              {{ websiteStore.isLoading ? 'Creating...' : 'Create Website' }}
            </button>
          </div>
        </form>
      </div>
    </div>

    <!-- Edit Website Modal -->
    <div v-if="showEditModal && editingWebsite" class="fixed inset-0 bg-gray-600 bg-opacity-50 flex items-center justify-center p-4 z-50">
      <div class="bg-white rounded-lg shadow-xl max-w-md w-full">
        <div class="px-6 py-4 border-b border-gray-200">
          <h3 class="text-lg font-medium text-gray-900">Edit Website</h3>
        </div>
        <form @submit.prevent="handleUpdateWebsite" class="p-6 space-y-4">
          <div>
            <label for="edit-name" class="block text-sm font-medium text-gray-700 mb-2">
              Website Name
            </label>
            <input
              id="edit-name"
              v-model="editForm.name"
              type="text"
              required
              class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
            />
          </div>
          <div>
            <label for="edit-domain" class="block text-sm font-medium text-gray-700 mb-2">
              Domain
            </label>
            <input
              id="edit-domain"
              v-model="editForm.domain"
              type="text"
              required
              class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
            />
          </div>
          <div class="flex justify-end space-x-3 pt-4">
            <button
              type="button"
              @click="showEditModal = false"
              class="px-4 py-2 text-sm font-medium text-gray-700 bg-gray-100 rounded-lg hover:bg-gray-200 transition-colors"
            >
              Cancel
            </button>
            <button
              type="submit"
              :disabled="websiteStore.isLoading"
              class="px-4 py-2 text-sm font-medium text-white bg-blue-600 rounded-lg hover:bg-blue-700 transition-colors disabled:bg-gray-300"
            >
              {{ websiteStore.isLoading ? 'Updating...' : 'Update Website' }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { useWebsiteStore, type Website, type CreateWebsiteRequest, type UpdateWebsiteRequest } from '../stores/website'
import {
  GlobeAltIcon,
  CheckCircleIcon,
  UserIcon,
  PlusIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'

const router = useRouter()
const authStore = useAuthStore()
const websiteStore = useWebsiteStore()

// Modal states
const showCreateModal = ref(false)
const showEditModal = ref(false)
const editingWebsite = ref<Website | null>(null)

// Form data
const createForm = ref<CreateWebsiteRequest>({
  name: '',
  domain: ''
})

const editForm = ref<UpdateWebsiteRequest>({
  name: '',
  domain: ''
})

// Actions
const handleLogout = () => {
  authStore.logout()
  router.push('/login')
}

const handleCreateWebsite = async () => {
  const website = await websiteStore.createWebsite(createForm.value)
  if (website) {
    showCreateModal.value = false
    createForm.value = { name: '', domain: '' }
  }
}

const editWebsite = (website: Website) => {
  editingWebsite.value = website
  editForm.value = {
    name: website.name,
    domain: website.domain
  }
  showEditModal.value = true
}

const handleUpdateWebsite = async () => {
  if (!editingWebsite.value) return
  
  const updated = await websiteStore.updateWebsite(editingWebsite.value.id, editForm.value)
  if (updated) {
    showEditModal.value = false
    editingWebsite.value = null
  }
}

const deleteWebsite = async (website: Website) => {
  if (confirm(`Are you sure you want to delete "${website.name}"? This action cannot be undone.`)) {
    await websiteStore.deleteWebsite(website.id)
  }
}

const viewAnalytics = (website: Website) => {
  websiteStore.setCurrentWebsite(website)
  router.push(`/analytics/${website.tracking_id}`)
}

// Initialize
onMounted(async () => {
  await authStore.initialize()
  await websiteStore.fetchWebsites()
})
</script>
