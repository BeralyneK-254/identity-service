package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	UserID                int            `gorm:"primaryKey;autoIncrement" json:"user_id"`
	FullName              string         `gorm:"size:255;not null" json:"full_name"`
	Email                 string         `gorm:"size:255;unique;not null" json:"email"`
	Phone                 string         `gorm:"size:20;unique;not null" json:"phone"`
	Password              string         `gorm:"not null" json:"-"`
	RoleID                int32          `gorm:"not null;default:1;index" json:"role_id"`
	DOB                   time.Time      `gorm:"not null" json:"dob"`
	Gender                string         `gorm:"size:10" json:"gender"`
	EmailVerified         bool           `gorm:"default:false" json:"email_verified"`
	EmailVerificationCode string         `gorm:"size:6" json:"-"`
	PhoneVerified         bool           `gorm:"default:false" json:"phone_verified"`
	PhoneVerificationCode string         `gorm:"size:6" json:"-"`
	AccountStatus         int32          `gorm:"default:1" json:"account_status"`
	PassResetCode         string         `gorm:"size:20" json:"-"`
	Location              string         `gorm:"size:255" json:"location"`
	Address               string         `gorm:"size:255" json:"address"`
	IsActive              bool           `gorm:"default:true;index" json:"is_active"`
	CreatedAt             time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt             time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt             gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
	ProfileImage          string         `gorm:"size:255" json:"profile_image"`
	Bio                   string         `gorm:"type:text"`
	Interests             string         `gorm:"type:text"`
	GoogleID              string         `gorm:"size:255;unique" json:"google_id,omitempty"`
	AuthProvider          string         `gorm:"size:20;default:'local';index" json:"auth_provider"`
}

type UserDeletionLog struct {
	ID        uint `gorm:"primaryKey"`
	UserID    int  `gorm:"index"`
	DeletedAt time.Time
	Reason    string `gorm:"size:255"`
}
