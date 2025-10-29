package postgres

import (
	"context"
	"fmt"
	"time"

	"golang_backend/data/entity"
	"golang_backend/domain/auth/model"
	"golang_backend/domain/auth/repository"

	"gorm.io/gorm"
)

// authRepository PostgreSQL认证仓储实现
type authRepository struct {
	db *gorm.DB
}

// NewAuthRepository 创建PostgreSQL认证仓储
func NewAuthRepository(db *gorm.DB) repository.AuthRepository {
	return &authRepository{
		db: db,
	}
}

// SaveRefreshToken 保存刷新令牌
func (r *authRepository) SaveRefreshToken(ctx context.Context, userID uint, token string, expiresAt int64) error {
	refreshToken := &entity.RefreshToken{
		UserID:    userID,
		Token:     token,
		ExpiresAt: time.Unix(expiresAt, 0),
	}

	if err := r.db.WithContext(ctx).Create(refreshToken).Error; err != nil {
		return fmt.Errorf("failed to save refresh token: %w", err)
	}

	return nil
}

// GetRefreshToken 获取刷新令牌信息
func (r *authRepository) GetRefreshToken(ctx context.Context, token string) (*model.RefreshTokenInfo, error) {
	var entity entity.RefreshToken

	if err := r.db.WithContext(ctx).Where("token = ? AND expires_at > ?", token, time.Now()).First(&entity).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("refresh token not found or expired")
		}
		return nil, fmt.Errorf("failed to get refresh token: %w", err)
	}

	return &model.RefreshTokenInfo{
		Token:     entity.Token,
		UserID:    entity.UserID,
		ExpiresAt: entity.ExpiresAt,
		CreatedAt: entity.CreatedAt,
	}, nil
}

// DeleteRefreshToken 删除刷新令牌
func (r *authRepository) DeleteRefreshToken(ctx context.Context, token string) error {
	if err := r.db.WithContext(ctx).Where("token = ?", token).Delete(&entity.RefreshToken{}).Error; err != nil {
		return fmt.Errorf("failed to delete refresh token: %w", err)
	}

	return nil
}

// DeleteUserRefreshTokens 删除用户的所有刷新令牌
func (r *authRepository) DeleteUserRefreshTokens(ctx context.Context, userID uint) error {
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&entity.RefreshToken{}).Error; err != nil {
		return fmt.Errorf("failed to delete user refresh tokens: %w", err)
	}

	return nil
}

// SaveLoginAttempt 保存登录尝试记录
func (r *authRepository) SaveLoginAttempt(ctx context.Context, attempt *model.LoginAttempt) error {
	entity := &entity.LoginAttempt{
		UserID:    attempt.UserID,
		IPAddress: attempt.IPAddress,
		UserAgent: attempt.UserAgent,
		Success:   attempt.Success,
	}

	if err := r.db.WithContext(ctx).Create(entity).Error; err != nil {
		return fmt.Errorf("failed to save login attempt: %w", err)
	}

	return nil
}

// GetUserLoginAttempts 获取用户登录尝试记录
func (r *authRepository) GetUserLoginAttempts(ctx context.Context, userID uint, limit int) ([]*model.LoginAttempt, error) {
	var entities []entity.LoginAttempt

	query := r.db.WithContext(ctx).Where("user_id = ?", userID)
	if limit > 0 {
		query = query.Limit(limit)
	}

	if err := query.Order("created_at DESC").Find(&entities).Error; err != nil {
		return nil, fmt.Errorf("failed to get user login attempts: %w", err)
	}

	attempts := make([]*model.LoginAttempt, len(entities))
	for i, entity := range entities {
		attempts[i] = &model.LoginAttempt{
			ID:        entity.ID,
			UserID:    entity.UserID,
			IPAddress: entity.IPAddress,
			UserAgent: entity.UserAgent,
			Success:   entity.Success,
			CreatedAt: entity.CreatedAt,
		}
	}

	return attempts, nil
}

// GetFailedLoginAttempts 获取用户失败登录尝试次数
func (r *authRepository) GetFailedLoginAttempts(ctx context.Context, userID uint, since time.Time) (int, error) {
	var count int64

	if err := r.db.WithContext(ctx).Model(&entity.LoginAttempt{}).
		Where("user_id = ? AND success = false AND created_at > ?", userID, since).
		Count(&count).Error; err != nil {
		return 0, fmt.Errorf("failed to get failed login attempts: %w", err)
	}

	return int(count), nil
}

// SavePasswordReset 保存密码重置记录
func (r *authRepository) SavePasswordReset(ctx context.Context, reset *model.PasswordReset) error {
	entity := &entity.PasswordReset{
		UserID:    reset.UserID,
		Token:     reset.Token,
		ExpiresAt: reset.ExpiresAt,
		Used:      reset.Used,
	}

	if err := r.db.WithContext(ctx).Create(entity).Error; err != nil {
		return fmt.Errorf("failed to save password reset: %w", err)
	}

	return nil
}

// GetPasswordReset 获取密码重置记录
func (r *authRepository) GetPasswordReset(ctx context.Context, token string) (*model.PasswordReset, error) {
	var entity entity.PasswordReset

	if err := r.db.WithContext(ctx).Where("token = ? AND expires_at > ? AND used = false", token, time.Now()).First(&entity).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("password reset token not found or expired")
		}
		return nil, fmt.Errorf("failed to get password reset: %w", err)
	}

	return &model.PasswordReset{
		ID:        entity.ID,
		UserID:    entity.UserID,
		Token:     entity.Token,
		ExpiresAt: entity.ExpiresAt,
		Used:      entity.Used,
		CreatedAt: entity.CreatedAt,
		UsedAt:    entity.UsedAt,
	}, nil
}

// MarkPasswordResetUsed 标记密码重置令牌为已使用
func (r *authRepository) MarkPasswordResetUsed(ctx context.Context, token string) error {
	now := time.Now()
	if err := r.db.WithContext(ctx).Model(&entity.PasswordReset{}).
		Where("token = ?", token).
		Updates(map[string]interface{}{
			"used":       true,
			"used_at":    &now,
			"updated_at": now,
		}).Error; err != nil {
		return fmt.Errorf("failed to mark password reset as used: %w", err)
	}

	return nil
}

// DeleteExpiredPasswordResets 删除过期的密码重置记录
func (r *authRepository) DeleteExpiredPasswordResets(ctx context.Context) error {
	if err := r.db.WithContext(ctx).Where("expires_at < ?", time.Now()).Delete(&entity.PasswordReset{}).Error; err != nil {
		return fmt.Errorf("failed to delete expired password resets: %w", err)
	}

	return nil
}
