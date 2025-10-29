package repository

import (
	"context"
	"time"

	"golang_backend/domain/auth/model"
)

// AuthRepository 认证仓储接口
type AuthRepository interface {
	// Token相关操作
	SaveRefreshToken(ctx context.Context, userID uint, token string, expiresAt int64) error
	GetRefreshToken(ctx context.Context, token string) (*model.RefreshTokenInfo, error)
	DeleteRefreshToken(ctx context.Context, token string) error
	DeleteUserRefreshTokens(ctx context.Context, userID uint) error

	// 登录尝试记录
	SaveLoginAttempt(ctx context.Context, attempt *model.LoginAttempt) error
	GetUserLoginAttempts(ctx context.Context, userID uint, limit int) ([]*model.LoginAttempt, error)
	GetFailedLoginAttempts(ctx context.Context, userID uint, since time.Time) (int, error)

	// 密码重置
	SavePasswordReset(ctx context.Context, reset *model.PasswordReset) error
	GetPasswordReset(ctx context.Context, token string) (*model.PasswordReset, error)
	MarkPasswordResetUsed(ctx context.Context, token string) error
	DeleteExpiredPasswordResets(ctx context.Context) error
}
