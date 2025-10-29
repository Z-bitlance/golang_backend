package entity

import (
	"time"

	"gorm.io/gorm"
)

// RefreshToken 刷新令牌数据库实体
type RefreshToken struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	UserID    uint           `gorm:"not null;index" json:"user_id"`
	Token     string         `gorm:"uniqueIndex;not null;size:500" json:"token"`
	ExpiresAt time.Time      `gorm:"not null" json:"expires_at"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName 指定表名
func (RefreshToken) TableName() string {
	return "refresh_tokens"
}

// BeforeCreate GORM钩子：创建前
func (rt *RefreshToken) BeforeCreate(tx *gorm.DB) error {
	rt.CreatedAt = time.Now()
	rt.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate GORM钩子：更新前
func (rt *RefreshToken) BeforeUpdate(tx *gorm.DB) error {
	rt.UpdatedAt = time.Now()
	return nil
}

// LoginAttempt 登录尝试记录数据库实体
type LoginAttempt struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	UserID    uint           `gorm:"index" json:"user_id"`
	IPAddress string         `gorm:"size:45" json:"ip_address"` // IPv6最大长度
	UserAgent string         `gorm:"size:500" json:"user_agent"`
	Success   bool           `gorm:"not null" json:"success"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName 指定表名
func (LoginAttempt) TableName() string {
	return "login_attempts"
}

// BeforeCreate GORM钩子：创建前
func (la *LoginAttempt) BeforeCreate(tx *gorm.DB) error {
	la.CreatedAt = time.Now()
	la.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate GORM钩子：更新前
func (la *LoginAttempt) BeforeUpdate(tx *gorm.DB) error {
	la.UpdatedAt = time.Now()
	return nil
}

// PasswordReset 密码重置数据库实体
type PasswordReset struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	UserID    uint           `gorm:"not null;index" json:"user_id"`
	Token     string         `gorm:"uniqueIndex;not null;size:500" json:"token"`
	ExpiresAt time.Time      `gorm:"not null" json:"expires_at"`
	Used      bool           `gorm:"default:false" json:"used"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	UsedAt    *time.Time     `json:"used_at,omitempty"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName 指定表名
func (PasswordReset) TableName() string {
	return "password_resets"
}

// BeforeCreate GORM钩子：创建前
func (pr *PasswordReset) BeforeCreate(tx *gorm.DB) error {
	pr.CreatedAt = time.Now()
	pr.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate GORM钩子：更新前
func (pr *PasswordReset) BeforeUpdate(tx *gorm.DB) error {
	pr.UpdatedAt = time.Now()
	return nil
}
