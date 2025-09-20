<template>
  <div class="min-h-screen">
    <!-- Animated Background Elements -->
    <div class="absolute inset-0 pointer-events-none">
      <div class="absolute -top-40 -right-40 w-96 h-96 gradient-secondary rounded-full opacity-10 blur-3xl animate-pulse"></div>
    </div>

    <!-- Main Content -->
    <main class="relative z-10 space-y-6 sm:space-y-8 px-4 sm:px-6 lg:px-8">
      <!-- Welcome Section -->
      <div class="fade-in-up">
        <div class="text-center mb-8 sm:mb-12">
          <h1 class="text-2xl sm:text-3xl md:text-4xl font-bold gradient-text mb-3 sm:mb-4">
            Welcome back, {{ authStore.user?.first_name }}! 👋
          </h1>
          <p class="text-lg sm:text-xl text-slate-600 dark:text-slate-400 max-w-2xl mx-auto px-4">
            Manage your websites and view analytics from your beautiful dashboard.
          </p>
        </div>
      </div>

      <!-- Stats Cards -->
      <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4 sm:gap-6 lg:gap-8 mb-8 sm:mb-12 slide-in-right">
        <!-- Total Websites Card -->
        <div class="glass dark:glass-dark rounded-xl p-6 sm:p-8 hover-lift interactive-card group overflow-hidden relative">
          <div class="absolute inset-0 gradient-primary opacity-0 group-hover:opacity-5 transition-opacity duration-300"></div>
          <div class="relative z-10">
            <div class="flex items-center justify-between mb-4">
              <div class="p-2 sm:p-3 bg-blue-500/10 dark:bg-blue-400/10 rounded-xl group-hover:shadow-glow-blue transition-all duration-300">
                <GlobeAltIcon class="h-6 w-6 sm:h-8 sm:w-8 text-blue-600 dark:text-blue-400 group-hover:scale-110 transition-transform duration-200" />
              </div>
              <div class="text-right">
                <div class="text-2xl sm:text-3xl font-bold text-slate-900 dark:text-white mb-1 group-hover:scale-105 transition-transform duration-200">
                  {{ websiteStore.websiteCount }}
                </div>
                <div class="text-xs sm:text-sm text-blue-600 dark:text-blue-400 font-medium">+12% this month</div>
              </div>
            </div>
            <h3 class="text-base sm:text-lg font-semibold text-slate-700 dark:text-slate-300 mb-2">Total Websites</h3>
            <p class="text-xs sm:text-sm text-slate-600 dark:text-slate-400">Websites being tracked</p>
          </div>
        </div>

        <!-- Active Sites Card -->
        <div class="glass dark:glass-dark rounded-xl p-6 sm:p-8 hover-lift interactive-card group overflow-hidden relative">
          <div class="absolute inset-0 gradient-success opacity-0 group-hover:opacity-5 transition-opacity duration-300"></div>
          <div class="relative z-10">
            <div class="flex items-center justify-between mb-4">
              <div class="p-2 sm:p-3 bg-green-500/10 dark:bg-green-400/10 rounded-xl group-hover:shadow-glow-green transition-all duration-300">
                <CheckCircleIcon class="h-6 w-6 sm:h-8 sm:w-8 text-green-600 dark:text-green-400 group-hover:scale-110 transition-transform duration-200" />
              </div>
              <div class="text-right">
                <div class="text-2xl sm:text-3xl font-bold text-slate-900 dark:text-white mb-1 group-hover:scale-105 transition-transform duration-200">
                  {{ websiteStore.activeWebsites.length }}
                </div>
                <div class="text-xs sm:text-sm text-green-600 dark:text-green-400 font-medium">All systems online</div>
              </div>
            </div>
            <h3 class="text-base sm:text-lg font-semibold text-slate-700 dark:text-slate-300 mb-2">Active Sites</h3>
            <p class="text-xs sm:text-sm text-slate-600 dark:text-slate-400">Currently monitoring</p>
          </div>
        </div>

        <!-- Plan Card -->
        <div class="glass dark:glass-dark rounded-xl p-6 sm:p-8 hover-lift interactive-card group overflow-hidden relative sm:col-span-2 lg:col-span-1">
          <div class="absolute inset-0 gradient-secondary opacity-0 group-hover:opacity-5 transition-opacity duration-300"></div>
          <div class="relative z-10">
            <div class="flex items-center justify-between mb-4">
              <div class="p-2 sm:p-3 bg-purple-500/10 dark:bg-purple-400/10 rounded-xl group-hover:shadow-glow-purple transition-all duration-300">
                <UserIcon class="h-6 w-6 sm:h-8 sm:w-8 text-purple-600 dark:text-purple-400 group-hover:scale-110 transition-transform duration-200" />
              </div>
              <div class="text-right">
                <div class="text-xl sm:text-2xl font-bold text-slate-900 dark:text-white mb-1 group-hover:scale-105 transition-transform duration-200 capitalize">
                  {{ authStore.user?.plan_type }}
                </div>
                <div class="text-xs sm:text-sm text-purple-600 dark:text-purple-400 font-medium">Current plan</div>
              </div>
            </div>
            <h3 class="text-base sm:text-lg font-semibold text-slate-700 dark:text-slate-300 mb-2">Subscription</h3>
            <p class="text-xs sm:text-sm text-slate-600 dark:text-slate-400">Active plan type</p>
          </div>
        </div>
      </div>

      <!-- Websites Section -->
      <div class="glass dark:glass-dark rounded-2xl overflow-hidden shadow-large fade-in-up">
        <div class="px-4 sm:px-6 lg:px-8 py-4 sm:py-6 border-b border-slate-200/50 dark:border-slate-700/50 bg-gradient-to-r from-slate-50/50 to-blue-50/50 dark:from-slate-800/50 dark:to-slate-700/50">
          <div class="flex flex-col sm:flex-row justify-between items-start sm:items-center space-y-4 sm:space-y-0">
            <div>
              <h3 class="text-xl sm:text-2xl font-bold text-slate-900 dark:text-white mb-2">Your Websites</h3>
              <p class="text-sm sm:text-base text-slate-600 dark:text-slate-400">Manage and monitor your tracked websites</p>
            </div>
            <button
              @click="showCreateModal = true"
              class="btn-modern w-full sm:w-auto px-4 sm:px-6 py-3 gradient-primary text-white rounded-xl hover:shadow-glow transition-all duration-300 text-sm font-semibold flex items-center justify-center space-x-2 hover-lift group"
            >
              <PlusIcon class="h-5 w-5 group-hover:rotate-90 transition-transform duration-200" />
              <span>Add Website</span>
            </button>
          </div>
        </div>

        <!-- Loading State -->
        <div v-if="websiteStore.isLoading" class="p-8 sm:p-16 text-center">
          <div class="relative">
            <div class="w-12 h-12 sm:w-16 sm:h-16 border-4 border-blue-200 dark:border-blue-800 border-t-blue-600 dark:border-t-blue-400 rounded-full animate-spin mx-auto mb-4 sm:mb-6"></div>
            <div class="absolute inset-0 w-12 h-12 sm:w-16 sm:h-16 border-4 border-transparent border-t-purple-400 rounded-full animate-spin mx-auto" style="animation-direction: reverse; animation-duration: 1.5s;"></div>
          </div>
          <h4 class="text-base sm:text-lg font-semibold text-slate-900 dark:text-white mb-2">Loading your websites...</h4>
          <p class="text-sm sm:text-base text-slate-600 dark:text-slate-400">Please wait while we fetch your data</p>
        </div>

        <!-- Empty State -->
        <div v-else-if="websiteStore.websites.length === 0" class="p-8 sm:p-16 text-center">
          <div class="relative mb-6 sm:mb-8">
            <div class="w-20 h-20 sm:w-24 sm:h-24 gradient-primary rounded-full flex items-center justify-center mx-auto mb-4 sm:mb-6 animate-pulse">
              <GlobeAltIcon class="h-10 w-10 sm:h-12 sm:w-12 text-white" />
            </div>
            <div class="absolute inset-0 w-20 h-20 sm:w-24 sm:h-24 gradient-primary rounded-full opacity-20 blur-xl mx-auto"></div>
          </div>
          <h4 class="text-xl sm:text-2xl font-bold text-slate-900 dark:text-white mb-3 sm:mb-4">No websites yet</h4>
          <p class="text-base sm:text-lg text-slate-600 dark:text-slate-400 mb-6 sm:mb-8 max-w-md mx-auto px-4">
            Get started by adding your first website to track analytics and gain valuable insights.
          </p>
          <button
            @click="showCreateModal = true"
            class="btn-modern w-full sm:w-auto px-6 sm:px-8 py-3 sm:py-4 gradient-primary text-white rounded-xl hover:shadow-glow transition-all duration-300 text-sm sm:text-base font-semibold hover-lift"
          >
            Add Your First Website
          </button>
        </div>

        <!-- Websites List -->
        <div v-else class="divide-y divide-slate-200/50 dark:divide-slate-700/50">
          <div
            v-for="(website, index) in websiteStore.websites"
            :key="website.id"
            class="p-4 sm:p-6 lg:p-8 hover:bg-slate-50/50 dark:hover:bg-slate-800/50 transition-all duration-300 hover-lift group"
            :class="{ 'fade-in-up': true }"
            :style="{ 'animation-delay': `${index * 100}ms` }"
          >
            <div class="flex flex-col lg:flex-row lg:items-center lg:justify-between space-y-4 lg:space-y-0">
              <div class="flex-1 space-y-3 sm:space-y-4">
                <div class="flex items-start space-x-3 sm:space-x-4">
                  <div class="w-10 h-10 sm:w-12 sm:h-12 gradient-primary rounded-xl flex items-center justify-center shadow-medium group-hover:shadow-glow transition-all duration-300 flex-shrink-0">
                    <GlobeAltIcon class="w-5 h-5 sm:w-6 sm:h-6 text-white" />
                  </div>
                  <div class="flex-1 min-w-0">
                    <div class="flex flex-col sm:flex-row sm:items-center space-y-2 sm:space-y-0 sm:space-x-3 mb-2">
                      <h4 class="text-lg sm:text-xl font-bold text-slate-900 dark:text-white group-hover:text-blue-600 dark:group-hover:text-blue-400 transition-colors truncate">
                        {{ website.name }}
                      </h4>
                      <span
                        v-if="website.is_active"
                        class="inline-flex items-center px-2 sm:px-3 py-1 rounded-full text-xs font-semibold bg-green-100 dark:bg-green-900/30 text-green-800 dark:text-green-300 animate-pulse w-fit"
                      >
                        <div class="w-2 h-2 bg-green-500 rounded-full mr-2"></div>
                        Active
                      </span>
                      <span
                        v-else
                        class="inline-flex items-center px-2 sm:px-3 py-1 rounded-full text-xs font-semibold bg-red-100 dark:bg-red-900/30 text-red-800 dark:text-red-300 w-fit"
                      >
                        <div class="w-2 h-2 bg-red-500 rounded-full mr-2"></div>
                        Inactive
                      </span>
                    </div>
                    <p class="text-sm sm:text-base text-slate-600 dark:text-slate-400 font-medium mb-2 break-all">{{ website.domain }}</p>
                    <div class="flex flex-col sm:flex-row sm:items-center space-y-1 sm:space-y-0 sm:space-x-2">
                      <span class="text-xs sm:text-sm text-slate-500 dark:text-slate-500">Tracking ID:</span>
                      <code class="bg-slate-100 dark:bg-slate-800 px-2 sm:px-3 py-1 rounded-lg text-xs font-mono text-slate-700 dark:text-slate-300 border border-slate-200 dark:border-slate-700 break-all">
                        {{ website.tracking_id }}
                      </code>
                    </div>
                  </div>
                </div>
              </div>
              <div class="flex flex-col sm:flex-row items-stretch sm:items-center space-y-2 sm:space-y-0 sm:space-x-3">
                <button
                  @click="viewAnalytics(website)"
                  class="px-3 sm:px-4 py-2 text-xs sm:text-sm font-semibold text-blue-600 dark:text-blue-400 hover:text-blue-700 dark:hover:text-blue-300 hover:bg-blue-50 dark:hover:bg-blue-900/20 rounded-lg transition-all duration-200 hover-lift text-center"
                >
                  View Analytics
                </button>
                <button
                  @click="showTrackingScriptModal(website)"
                  class="px-3 sm:px-4 py-2 text-xs sm:text-sm font-semibold text-green-600 dark:text-green-400 hover:text-green-700 dark:hover:text-green-300 hover:bg-green-50 dark:hover:bg-green-900/20 rounded-lg transition-all duration-200 hover-lift text-center flex items-center justify-center space-x-1"
                >
                  <CodeBracketIcon class="h-4 w-4" />
                  <span>Get Script</span>
                </button>
                <button
                  @click="editWebsite(website)"
                  class="px-3 sm:px-4 py-2 text-xs sm:text-sm font-semibold text-slate-600 dark:text-slate-400 hover:text-slate-700 dark:hover:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800 rounded-lg transition-all duration-200 hover-lift text-center"
                >
                  Edit
                </button>
                <button
                  @click="deleteWebsite(website)"
                  class="px-3 sm:px-4 py-2 text-xs sm:text-sm font-semibold text-red-600 dark:text-red-400 hover:text-red-700 dark:hover:text-red-300 hover:bg-red-50 dark:hover:bg-red-900/20 rounded-lg transition-all duration-200 hover-lift text-center"
                >
                  Delete
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Error Message -->
      <div v-if="websiteStore.error" class="glass dark:glass-dark rounded-xl border-l-4 border-red-500 p-6 shadow-large">
        <div class="flex items-center">
          <div class="p-2 bg-red-100 dark:bg-red-900/30 rounded-lg mr-4">
            <ExclamationTriangleIcon class="h-6 w-6 text-red-600 dark:text-red-400" />
          </div>
          <div>
            <h4 class="text-lg font-semibold text-red-800 dark:text-red-300 mb-1">Error</h4>
            <p class="text-red-700 dark:text-red-400">{{ websiteStore.error }}</p>
          </div>
        </div>
      </div>
    </main>

    <!-- Create Website Modal -->
    <Transition name="modal" appear>
      <div v-if="showCreateModal" class="fixed inset-0 bg-black/50 backdrop-blur-sm flex items-center justify-center p-4" style="z-index: 99999 !important;">
        <div class="glass dark:glass-dark rounded-2xl shadow-2xl max-w-lg w-full border border-white/20 dark:border-white/10 overflow-hidden max-h-[90vh] overflow-y-auto">
          <!-- Modal Header -->
          <div class="px-4 sm:px-6 lg:px-8 py-4 sm:py-6 bg-gradient-to-r from-blue-50/80 to-indigo-50/80 dark:from-slate-800/80 dark:to-slate-700/80 border-b border-slate-200/50 dark:border-slate-700/50">
            <h3 class="text-xl sm:text-2xl font-bold text-slate-900 dark:text-white mb-2">Add New Website</h3>
            <p class="text-sm sm:text-base text-slate-600 dark:text-slate-400">Start tracking analytics for your website</p>
          </div>

          <form @submit.prevent="handleCreateWebsite" class="p-4 sm:p-6 lg:p-8 space-y-4 sm:space-y-6">
            <!-- Website Name Input -->
            <div class="space-y-2 sm:space-y-3">
              <label for="name" class="block text-sm font-semibold text-slate-700 dark:text-slate-300">
                Website Name *
              </label>
              <input
                id="name"
                v-model="createForm.name"
                type="text"
                required
                class="w-full px-3 sm:px-4 py-2 sm:py-3 bg-white/50 dark:bg-slate-800/50 border border-slate-300 dark:border-slate-600 rounded-xl focus:ring-2 focus:ring-blue-500 focus:border-blue-500 dark:focus:border-blue-400 transition-all duration-200 text-slate-900 dark:text-white placeholder-slate-500 dark:placeholder-slate-400 text-sm sm:text-base"
                placeholder="My Awesome Website"
              />
            </div>

            <!-- Domain Input -->
            <div class="space-y-2 sm:space-y-3">
              <label for="domain" class="block text-sm font-semibold text-slate-700 dark:text-slate-300">
                Domain *
              </label>
              <input
                id="domain"
                v-model="createForm.domain"
                type="text"
                required
                class="w-full px-3 sm:px-4 py-2 sm:py-3 bg-white/50 dark:bg-slate-800/50 border border-slate-300 dark:border-slate-600 rounded-xl focus:ring-2 focus:ring-blue-500 focus:border-blue-500 dark:focus:border-blue-400 transition-all duration-200 text-slate-900 dark:text-white placeholder-slate-500 dark:placeholder-slate-400 text-sm sm:text-base"
                placeholder="example.com"
              />
            </div>

            <!-- Action Buttons -->
            <div class="flex flex-col sm:flex-row justify-end space-y-3 sm:space-y-0 sm:space-x-4 pt-4 sm:pt-6 border-t border-slate-200/50 dark:border-slate-700/50">
              <button
                type="button"
                @click="showCreateModal = false"
                class="w-full sm:w-auto px-4 sm:px-6 py-2 sm:py-3 text-sm font-semibold text-slate-700 dark:text-slate-300 bg-slate-100 dark:bg-slate-800 rounded-xl hover:bg-slate-200 dark:hover:bg-slate-700 transition-all duration-200 hover-lift"
              >
                Cancel
              </button>
              <button
                type="submit"
                :disabled="websiteStore.isLoading"
                class="btn-modern w-full sm:w-auto px-6 sm:px-8 py-2 sm:py-3 text-sm font-semibold text-white gradient-primary rounded-xl hover:shadow-glow transition-all duration-300 disabled:opacity-50 disabled:cursor-not-allowed hover-lift flex items-center justify-center space-x-2"
              >
                <span>{{ websiteStore.isLoading ? 'Creating...' : 'Create Website' }}</span>
                <div v-if="websiteStore.isLoading" class="w-4 h-4 border-2 border-white/30 border-t-white rounded-full animate-spin"></div>
              </button>
            </div>
          </form>
        </div>
      </div>
    </Transition>

    <!-- Edit Website Modal -->
    <Transition name="modal" appear>
      <div v-if="showEditModal && editingWebsite" class="fixed inset-0 bg-black/50 backdrop-blur-sm flex items-center justify-center p-4" style="z-index: 99999 !important;">
        <div class="glass dark:glass-dark rounded-2xl shadow-2xl max-w-lg w-full border border-white/20 dark:border-white/10 overflow-hidden max-h-[90vh] overflow-y-auto">
          <!-- Modal Header -->
          <div class="px-4 sm:px-6 lg:px-8 py-4 sm:py-6 bg-gradient-to-r from-purple-50/80 to-pink-50/80 dark:from-slate-800/80 dark:to-slate-700/80 border-b border-slate-200/50 dark:border-slate-700/50">
            <h3 class="text-xl sm:text-2xl font-bold text-slate-900 dark:text-white mb-2">Edit Website</h3>
            <p class="text-sm sm:text-base text-slate-600 dark:text-slate-400">Update your website information</p>
          </div>

          <form @submit.prevent="handleUpdateWebsite" class="p-4 sm:p-6 lg:p-8 space-y-4 sm:space-y-6">
            <!-- Website Name Input -->
            <div class="space-y-2 sm:space-y-3">
              <label for="edit-name" class="block text-sm font-semibold text-slate-700 dark:text-slate-300">
                Website Name *
              </label>
              <input
                id="edit-name"
                v-model="editForm.name"
                type="text"
                required
                class="w-full px-3 sm:px-4 py-2 sm:py-3 bg-white/50 dark:bg-slate-800/50 border border-slate-300 dark:border-slate-600 rounded-xl focus:ring-2 focus:ring-purple-500 focus:border-purple-500 dark:focus:border-purple-400 transition-all duration-200 text-slate-900 dark:text-white placeholder-slate-500 dark:placeholder-slate-400 text-sm sm:text-base"
              />
            </div>

            <!-- Domain Input -->
            <div class="space-y-2 sm:space-y-3">
              <label for="edit-domain" class="block text-sm font-semibold text-slate-700 dark:text-slate-300">
                Domain *
              </label>
              <input
                id="edit-domain"
                v-model="editForm.domain"
                type="text"
                required
                class="w-full px-3 sm:px-4 py-2 sm:py-3 bg-white/50 dark:bg-slate-800/50 border border-slate-300 dark:border-slate-600 rounded-xl focus:ring-2 focus:ring-purple-500 focus:border-purple-500 dark:focus:border-purple-400 transition-all duration-200 text-slate-900 dark:text-white placeholder-slate-500 dark:placeholder-slate-400 text-sm sm:text-base"
              />
            </div>

            <!-- Action Buttons -->
            <div class="flex flex-col sm:flex-row justify-end space-y-3 sm:space-y-0 sm:space-x-4 pt-4 sm:pt-6 border-t border-slate-200/50 dark:border-slate-700/50">
              <button
                type="button"
                @click="showEditModal = false"
                class="w-full sm:w-auto px-4 sm:px-6 py-2 sm:py-3 text-sm font-semibold text-slate-700 dark:text-slate-300 bg-slate-100 dark:bg-slate-800 rounded-xl hover:bg-slate-200 dark:hover:bg-slate-700 transition-all duration-200 hover-lift"
              >
                Cancel
              </button>
              <button
                type="submit"
                :disabled="websiteStore.isLoading"
                class="btn-modern w-full sm:w-auto px-6 sm:px-8 py-2 sm:py-3 text-sm font-semibold text-white gradient-secondary rounded-xl hover:shadow-glow-purple transition-all duration-300 disabled:opacity-50 disabled:cursor-not-allowed hover-lift flex items-center justify-center space-x-2"
              >
                <span>{{ websiteStore.isLoading ? 'Updating...' : 'Update Website' }}</span>
                <div v-if="websiteStore.isLoading" class="w-4 h-4 border-2 border-white/30 border-t-white rounded-full animate-spin"></div>
              </button>
            </div>
          </form>
        </div>
      </div>
    </Transition>

    <!-- Setup Wizard -->
    <Transition name="modal" appear>
      <div v-if="showSetupWizard && newlyCreatedWebsite" style="z-index: 99999 !important;">
        <SetupWizard
          :website="newlyCreatedWebsite"
          @close="closeSetupWizard"
          @finish="finishSetupWizard"
        />
      </div>
    </Transition>

    <!-- Tracking Script Modal -->
    <Transition name="modal" appear>
      <div v-if="showTrackingScript && selectedWebsite" class="fixed inset-0 bg-black/50 backdrop-blur-sm flex items-center justify-center p-4" style="z-index: 99999 !important;">
        <div class="glass dark:glass-dark rounded-2xl shadow-2xl max-w-4xl w-full border border-white/20 dark:border-white/10 overflow-hidden max-h-[95vh] overflow-y-auto">
          <!-- Modal Header -->
          <div class="px-6 lg:px-8 py-6 bg-gradient-to-r from-green-50/80 to-emerald-50/80 dark:from-slate-800/80 dark:to-slate-700/80 border-b border-slate-200/50 dark:border-slate-700/50">
            <div class="flex items-center justify-between">
              <div>
                <h3 class="text-2xl lg:text-3xl font-bold text-slate-900 dark:text-white mb-2">
                  Tracking Script for {{ selectedWebsite.name }}
                </h3>
                <p class="text-slate-600 dark:text-slate-400">
                  Copy and install this script on your website to start collecting analytics.
                </p>
              </div>
              <button
                @click="closeTrackingScript"
                class="p-2 text-slate-400 hover:text-slate-600 dark:hover:text-slate-300 rounded-lg hover:bg-slate-100 dark:hover:bg-slate-800 transition-all duration-200"
              >
                <XMarkIcon class="h-6 w-6" />
              </button>
            </div>
          </div>

          <!-- Modal Content -->
          <div class="p-6 lg:p-8">
            <TrackingScriptDisplay
              :tracking-id="selectedWebsite.tracking_id"
              title=""
              description=""
              :show-view-analytics="true"
              close-button-text="Close"
              @view-analytics="viewAnalytics(selectedWebsite)"
              @close="closeTrackingScript"
            />
          </div>
        </div>
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { useWebsiteStore, type Website, type CreateWebsiteRequest, type UpdateWebsiteRequest } from '../stores/website'
import SetupWizard from '../components/SetupWizard.vue'
import TrackingScriptDisplay from '../components/TrackingScriptDisplay.vue'
import {
  GlobeAltIcon,
  CheckCircleIcon,
  UserIcon,
  PlusIcon,
  ExclamationTriangleIcon,
  CodeBracketIcon,
  XMarkIcon
} from '@heroicons/vue/24/outline'

const router = useRouter()
const authStore = useAuthStore()
const websiteStore = useWebsiteStore()

// Modal states
const showCreateModal = ref(false)
const showEditModal = ref(false)
const showSetupWizard = ref(false)
const showTrackingScript = ref(false)
const editingWebsite = ref<Website | null>(null)
const selectedWebsite = ref<Website | null>(null)
const newlyCreatedWebsite = ref<Website | null>(null)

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
    
    // Show setup wizard for first-time users or if this is their first website
    if (websiteStore.websites.length === 1) {
      newlyCreatedWebsite.value = website
      showSetupWizard.value = true
    }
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

const showTrackingScriptModal = (website: Website) => {
  selectedWebsite.value = website
  showTrackingScript.value = true
}

const closeSetupWizard = () => {
  showSetupWizard.value = false
  newlyCreatedWebsite.value = null
}

const finishSetupWizard = () => {
  showSetupWizard.value = false
  newlyCreatedWebsite.value = null
}

const closeTrackingScript = () => {
  showTrackingScript.value = false
  selectedWebsite.value = null
}

// Initialize
onMounted(async () => {
  await authStore.initialize()
  await websiteStore.fetchWebsites()
})
</script>
