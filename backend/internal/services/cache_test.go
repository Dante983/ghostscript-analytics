package services

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCacheService_KeyGeneration(t *testing.T) {
	cacheService := &CacheService{
		prefix: "gs:",
	}

	tests := []struct {
		name     string
		format   string
		args     []interface{}
		expected string
	}{
		{
			name:     "simple key",
			format:   "test_key",
			args:     nil,
			expected: "gs:test_key",
		},
		{
			name:     "formatted key with single arg",
			format:   "user:%d",
			args:     []interface{}{123},
			expected: "gs:user:123",
		},
		{
			name:     "formatted key with multiple args",
			format:   "analytics:%s:%s",
			args:     []interface{}{"website1", "30d"},
			expected: "gs:analytics:website1:30d",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := cacheService.key(tt.format, tt.args...)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestCacheService_Constants(t *testing.T) {
	// Test cache TTL constants
	assert.Equal(t, 30*time.Second, TTLRealtime)
	assert.Equal(t, 5*time.Minute, TTLShort)
	assert.Equal(t, 30*time.Minute, TTLMedium)
	assert.Equal(t, 2*time.Hour, TTLLong)
	assert.Equal(t, 24*time.Hour, TTLVeryLong)
	assert.Equal(t, 1*time.Hour, TTLSubscription)
	assert.Equal(t, 15*time.Minute, TTLUsage)
}

func TestCacheService_IsCacheMiss(t *testing.T) {
	assert.True(t, IsCacheMiss(ErrCacheNotFound))
	assert.False(t, IsCacheMiss(assert.AnError))
	assert.False(t, IsCacheMiss(nil))
}

// Simple cache service creation test
func TestNewCacheService(t *testing.T) {
	service := NewCacheService()
	assert.NotNil(t, service)
	assert.Equal(t, "gs:", service.prefix)
}
