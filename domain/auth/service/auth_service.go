package service

import (
	"context"
	"fmt"
	"time"

	"golang_backend/api/dto"
	authModel "golang_backend/domain/auth/model"
	"golang_backend/domain/auth/repository"
	userModel "golang_backend/domain/user/model"
	userRepository "golang_backend/domain/user/repository"
	"golang_backend/shared/config"
	"golang_backend/shared/mapper"
	"golang_backend/shared/pkg/jwt"
	"golang_backend/shared/pkg/redis"
	"golang_backend/shared/pkg/validator"

	"golang.org/x/crypto/bcrypt"
)

// AuthService 认证服务
type AuthService struct {
	userRepo   userRepository.UserRepository
	authRepo   repository.AuthRepository
	jwtManager *jwt.Manager
	redis      *redis.Client
	validator  *validator.Validator
	userMapper *mapper.UserMapper
	authMapper *mapper.AuthMapper
	config     *config.Config
}

// NewAuthService 创建认证服务
func NewAuthService(userRepo userRepository.UserRepository, authRepo repository.AuthRepository, jwtManager *jwt.Manager, redis *redis.Client, config *config.Config) *AuthService {
	return &AuthService{
		userRepo:   userRepo,
		authRepo:   authRepo,
		jwtManager: jwtManager,
		redis:      redis,
		validator:  validator.NewValidator(),
		userMapper: mapper.NewUserMapper(),
		authMapper: mapper.NewAuthMapper(),
		config:     config,
	}
}

// Register 用户注册
func (s *AuthService) Register(ctx context.Context, req *dto.RegisterRequestDTO) (*dto.AuthResponseDTO, error) {
	// 验证请求数据
	if err := s.validator.Validate(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// 检查用户名是否已存在
	exists, err := s.userRepo.ExistsByUsername(ctx, req.Username)
	if err != nil {
		return nil, fmt.Errorf("failed to check username existence: %w", err)
	}
	if exists {
		return nil, fmt.Errorf("username already exists")
	}

	// 检查邮箱是否已存在
	exists, err = s.userRepo.ExistsByEmail(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("failed to check email existence: %w", err)
	}
	if exists {
		return nil, fmt.Errorf("email already exists")
	}

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// 创建用户模型
	userWithPassword := &userModel.UserWithPassword{
		User: userModel.User{
			Username:  req.Username,
			Email:     req.Email,
			FirstName: req.FirstName,
			LastName:  req.LastName,
			IsActive:  true,
		},
		Password: string(hashedPassword),
	}

	// 保存到数据库
	user, err := s.userRepo.Create(ctx, userWithPassword)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// 生成JWT令牌
	tokenPair, err := s.jwtManager.GenerateTokenPair(user.ID, user.Username, user.Email)
	if err != nil {
		return nil, fmt.Errorf("failed to generate tokens: %w", err)
	}

	// 将刷新令牌存储到数据库
	expiresAt := time.Now().Add(s.config.JWT.RefreshTokenExpireDuration)
	if err := s.authRepo.SaveRefreshToken(ctx, user.ID, tokenPair.RefreshToken, expiresAt.Unix()); err != nil {
		return nil, fmt.Errorf("failed to save refresh token: %w", err)
	}

	// 将刷新令牌也存储到Redis（用于快速验证）
	refreshKey := fmt.Sprintf("refresh_token:%d", user.ID)
	if s.redis != nil {
		if err := s.redis.Set(ctx, refreshKey, tokenPair.RefreshToken, s.config.JWT.RefreshTokenExpireDuration); err != nil {
			// Redis失败不影响主流程，只记录日志
			fmt.Printf("Warning: failed to store refresh token in Redis: %v\n", err)
		}
	}

	return s.userMapper.ModelToAuthResponseDTO(user, tokenPair.AccessToken, tokenPair.RefreshToken, tokenPair.ExpiresIn), nil
}

// Login 用户登录
func (s *AuthService) Login(ctx context.Context, req *dto.LoginRequestDTO) (*dto.AuthResponseDTO, error) {
	// 验证请求数据
	if err := s.validator.Validate(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// 获取用户（包含密码）
	user, err := s.userRepo.GetByUsername(ctx, req.Username)
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	// 检查用户是否激活
	if !user.IsActive {
		return nil, fmt.Errorf("account is deactivated")
	}

	// 生成JWT令牌
	tokenPair, err := s.jwtManager.GenerateTokenPair(user.ID, user.Username, user.Email)
	if err != nil {
		return nil, fmt.Errorf("failed to generate tokens: %w", err)
	}

	// 将刷新令牌存储到数据库
	expiresAt := time.Now().Add(s.config.JWT.RefreshTokenExpireDuration)
	if err := s.authRepo.SaveRefreshToken(ctx, user.ID, tokenPair.RefreshToken, expiresAt.Unix()); err != nil {
		return nil, fmt.Errorf("failed to save refresh token: %w", err)
	}

	// 将刷新令牌也存储到Redis（用于快速验证）
	refreshKey := fmt.Sprintf("refresh_token:%d", user.ID)
	if s.redis != nil {
		if err := s.redis.Set(ctx, refreshKey, tokenPair.RefreshToken, s.config.JWT.RefreshTokenExpireDuration); err != nil {
			// Redis失败不影响主流程，只记录日志
			fmt.Printf("Warning: failed to store refresh token in Redis: %v\n", err)
		}
	}

	// 记录登录尝试
	loginAttempt := &authModel.LoginAttempt{
		UserID:    user.ID,
		IPAddress: "", // 这里可以从context中获取
		UserAgent: "", // 这里可以从context中获取
		Success:   true,
	}
	if err := s.authRepo.SaveLoginAttempt(ctx, loginAttempt); err != nil {
		// 登录尝试记录失败不影响主流程
		fmt.Printf("Warning: failed to save login attempt: %v\n", err)
	}

	return s.userMapper.ModelToAuthResponseDTO(&user.User, tokenPair.AccessToken, tokenPair.RefreshToken, tokenPair.ExpiresIn), nil
}

// RefreshToken 刷新令牌
func (s *AuthService) RefreshToken(ctx context.Context, req *dto.RefreshTokenRequestDTO) (*dto.AuthResponseDTO, error) {
	// 验证请求数据
	if err := s.validator.Validate(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// 验证刷新令牌
	claims, err := s.jwtManager.ValidateToken(req.RefreshToken)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token: %w", err)
	}

	// 从数据库获取刷新令牌信息
	refreshTokenInfo, err := s.authRepo.GetRefreshToken(ctx, req.RefreshToken)
	if err != nil {
		return nil, fmt.Errorf("refresh token not found or expired: %w", err)
	}

	// 验证令牌是否属于该用户
	if refreshTokenInfo.UserID != claims.UserID {
		return nil, fmt.Errorf("invalid refresh token")
	}

	// 获取用户信息
	user, err := s.userRepo.GetByID(ctx, claims.UserID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	// 检查用户是否激活
	if !user.IsActive {
		return nil, fmt.Errorf("account is deactivated")
	}

	// 生成新的令牌对
	tokenPair, err := s.jwtManager.GenerateTokenPair(user.ID, user.Username, user.Email)
	if err != nil {
		return nil, fmt.Errorf("failed to generate new tokens: %w", err)
	}

	// 删除旧的刷新令牌
	if err := s.authRepo.DeleteRefreshToken(ctx, req.RefreshToken); err != nil {
		return nil, fmt.Errorf("failed to delete old refresh token: %w", err)
	}

	// 保存新的刷新令牌到数据库
	expiresAt := time.Now().Add(s.config.JWT.RefreshTokenExpireDuration)
	if err := s.authRepo.SaveRefreshToken(ctx, user.ID, tokenPair.RefreshToken, expiresAt.Unix()); err != nil {
		return nil, fmt.Errorf("failed to save new refresh token: %w", err)
	}

	// 更新Redis中的刷新令牌
	refreshKey := fmt.Sprintf("refresh_token:%d", user.ID)
	if s.redis != nil {
		if err := s.redis.Set(ctx, refreshKey, tokenPair.RefreshToken, s.config.JWT.RefreshTokenExpireDuration); err != nil {
			// Redis失败不影响主流程，只记录日志
			fmt.Printf("Warning: failed to update refresh token in Redis: %v\n", err)
		}
	}

	return s.userMapper.ModelToAuthResponseDTO(user, tokenPair.AccessToken, tokenPair.RefreshToken, tokenPair.ExpiresIn), nil
}

// Logout 用户登出
func (s *AuthService) Logout(ctx context.Context, userID uint) error {
	// 从数据库中删除用户的所有刷新令牌
	if err := s.authRepo.DeleteUserRefreshTokens(ctx, userID); err != nil {
		return fmt.Errorf("failed to delete user refresh tokens: %w", err)
	}

	// 从Redis中删除刷新令牌
	refreshKey := fmt.Sprintf("refresh_token:%d", userID)
	if s.redis != nil {
		if err := s.redis.Del(ctx, refreshKey); err != nil {
			// Redis失败不影响主流程，只记录日志
			fmt.Printf("Warning: failed to remove refresh token from Redis: %v\n", err)
		}
	}

	return nil
}

// ValidateToken 验证访问令牌
func (s *AuthService) ValidateToken(tokenString string) (*jwt.Claims, error) {
	return s.jwtManager.ValidateToken(tokenString)
}

// GetUserFromToken 从令牌中获取用户信息
func (s *AuthService) GetUserFromToken(ctx context.Context, tokenString string) (*userModel.User, error) {
	claims, err := s.jwtManager.ValidateToken(tokenString)
	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	user, err := s.userRepo.GetByID(ctx, claims.UserID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	return user, nil
}

// GetUserByID 根据用户ID获取用户信息
func (s *AuthService) GetUserByID(ctx context.Context, userID uint) (*userModel.User, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	return user, nil
}

// RequestPasswordReset 请求密码重置
func (s *AuthService) RequestPasswordReset(ctx context.Context, email string) error {
	// 获取用户信息
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		// 为了安全，不暴露用户是否存在
		return nil
	}

	// 生成重置令牌
	resetToken := fmt.Sprintf("reset_%d_%d", user.ID, time.Now().Unix())
	expiresAt := time.Now().Add(24 * time.Hour) // 24小时过期

	// 保存密码重置记录
	passwordReset := &authModel.PasswordReset{
		UserID:    user.ID,
		Token:     resetToken,
		ExpiresAt: expiresAt,
		Used:      false,
	}

	if err := s.authRepo.SavePasswordReset(ctx, passwordReset); err != nil {
		return fmt.Errorf("failed to save password reset: %w", err)
	}

	// 这里应该发送邮件，暂时只记录日志
	fmt.Printf("Password reset token for user %s: %s\n", user.Email, resetToken)

	return nil
}

// ResetPassword 重置密码
func (s *AuthService) ResetPassword(ctx context.Context, token, newPassword string) error {
	// 获取密码重置记录
	passwordReset, err := s.authRepo.GetPasswordReset(ctx, token)
	if err != nil {
		return fmt.Errorf("invalid or expired reset token: %w", err)
	}

	// 加密新密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	// 更新用户密码
	if err := s.userRepo.UpdatePassword(ctx, passwordReset.UserID, string(hashedPassword)); err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	// 标记重置令牌为已使用
	if err := s.authRepo.MarkPasswordResetUsed(ctx, token); err != nil {
		return fmt.Errorf("failed to mark reset token as used: %w", err)
	}

	// 删除用户的所有刷新令牌（强制重新登录）
	if err := s.authRepo.DeleteUserRefreshTokens(ctx, passwordReset.UserID); err != nil {
		fmt.Printf("Warning: failed to delete user refresh tokens: %v\n", err)
	}

	return nil
}

// GetUserLoginAttempts 获取用户登录尝试记录
func (s *AuthService) GetUserLoginAttempts(ctx context.Context, userID uint, limit int) ([]*authModel.LoginAttempt, error) {
	return s.authRepo.GetUserLoginAttempts(ctx, userID, limit)
}

// GetFailedLoginAttempts 获取用户失败登录次数
func (s *AuthService) GetFailedLoginAttempts(ctx context.Context, userID uint, since time.Time) (int, error) {
	return s.authRepo.GetFailedLoginAttempts(ctx, userID, since)
}
