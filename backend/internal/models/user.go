package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID         uint           `json:"id" gorm:"primarykey"`
	Email      string         `json:"email" gorm:"type:varchar(255);uniqueIndex;not null"`
	Password   string         `json:"-" gorm:"type:varchar(255);not null"`
	FirstName  string         `json:"first_name" gorm:"type:varchar(100)"`
	LastName   string         `json:"last_name" gorm:"type:varchar(100)"`
	IsActive   bool           `json:"is_active" gorm:"default:true"`
	IsVerified bool           `json:"is_verified" gorm:"default:false"`
	PlanType   string         `json:"plan_type" gorm:"type:varchar(50);default:free"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"`

	// Email confirmation
	EmailConfirmationToken   *string    `json:"-" gorm:"type:varchar(255);uniqueIndex"`
	EmailConfirmationExpires *time.Time `json:"-"`

	// Intended plan selected during registration (cleared after subscription created)
	IntendedPlan *string `json:"intended_plan,omitempty" gorm:"type:varchar(50)"`

	// Paddle integration
	PaddleCustomerID string `json:"paddle_customer_id,omitempty" gorm:"type:varchar(255)"`

	// Relationships
	Websites []Website `json:"websites,omitempty"`
	APIKeys  []APIKey  `json:"api_keys,omitempty"`
}

type Website struct {
	ID         uint           `json:"id" gorm:"primarykey"`
	UserID     uint           `json:"user_id" gorm:"not null"`
	Name       string         `json:"name" gorm:"type:varchar(255);not null"`
	Domain     string         `json:"domain" gorm:"type:varchar(255);not null"`
	TrackingID string         `json:"tracking_id" gorm:"type:varchar(100);uniqueIndex;not null"`
	IsActive   bool           `json:"is_active" gorm:"default:true"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"`

	// Relationships
	User User `json:"user,omitempty"`
}

type APIKey struct {
	ID         uint           `json:"id" gorm:"primarykey"`
	UserID     uint           `json:"user_id" gorm:"not null"`
	Name       string         `json:"name" gorm:"type:varchar(100);not null"`
	KeyHash    string         `json:"-" gorm:"column:key_hash;type:varchar(255);uniqueIndex;not null"`
	KeyPrefix  string         `json:"key_prefix" gorm:"type:varchar(20);not null"`
	Key        string         `json:"key,omitempty" gorm:"-"` // Only populated on creation, not stored in DB
	ExpiresAt  *time.Time     `json:"expires_at"`
	LastUsedAt *time.Time     `json:"last_used_at"`
	IsActive   bool           `json:"is_active" gorm:"default:true"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"`

	// Relationships
	User User `json:"user,omitempty" gorm:"foreignKey:UserID"`
}

// Plan types
const (
	PlanTypeFree       = "free"
	PlanTypePro        = "pro"
	PlanTypeEnterprise = "enterprise"
)
