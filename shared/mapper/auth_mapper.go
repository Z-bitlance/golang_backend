package mapper

import (
	"golang_backend/data/entity"
	"golang_backend/domain/auth/model"
)

// AuthMapper 认证映射器
type AuthMapper struct{}

// NewAuthMapper 创建认证映射器
func NewAuthMapper() *AuthMapper {
	return &AuthMapper{}
}

// RefreshTokenEntityToModel 刷新令牌实体转业务模型
func (m *AuthMapper) RefreshTokenEntityToModel(entity *entity.RefreshToken) *model.RefreshTokenInfo {
	return &model.RefreshTokenInfo{
		Token:     entity.Token,
		UserID:    entity.UserID,
		ExpiresAt: entity.ExpiresAt,
		CreatedAt: entity.CreatedAt,
	}
}

// RefreshTokenModelToEntity 刷新令牌业务模型转实体
func (m *AuthMapper) RefreshTokenModelToEntity(model *model.RefreshTokenInfo) *entity.RefreshToken {
	return &entity.RefreshToken{
		UserID:    model.UserID,
		Token:     model.Token,
		ExpiresAt: model.ExpiresAt,
	}
}

// LoginAttemptEntityToModel 登录尝试实体转业务模型
func (m *AuthMapper) LoginAttemptEntityToModel(entity *entity.LoginAttempt) *model.LoginAttempt {
	return &model.LoginAttempt{
		ID:        entity.ID,
		UserID:    entity.UserID,
		IPAddress: entity.IPAddress,
		UserAgent: entity.UserAgent,
		Success:   entity.Success,
		CreatedAt: entity.CreatedAt,
	}
}

// LoginAttemptModelToEntity 登录尝试业务模型转实体
func (m *AuthMapper) LoginAttemptModelToEntity(model *model.LoginAttempt) *entity.LoginAttempt {
	return &entity.LoginAttempt{
		UserID:    model.UserID,
		IPAddress: model.IPAddress,
		UserAgent: model.UserAgent,
		Success:   model.Success,
	}
}

// PasswordResetEntityToModel 密码重置实体转业务模型
func (m *AuthMapper) PasswordResetEntityToModel(entity *entity.PasswordReset) *model.PasswordReset {
	return &model.PasswordReset{
		ID:        entity.ID,
		UserID:    entity.UserID,
		Token:     entity.Token,
		ExpiresAt: entity.ExpiresAt,
		Used:      entity.Used,
		CreatedAt: entity.CreatedAt,
		UsedAt:    entity.UsedAt,
	}
}

// PasswordResetModelToEntity 密码重置业务模型转实体
func (m *AuthMapper) PasswordResetModelToEntity(model *model.PasswordReset) *entity.PasswordReset {
	return &entity.PasswordReset{
		UserID:    model.UserID,
		Token:     model.Token,
		ExpiresAt: model.ExpiresAt,
		Used:      model.Used,
		UsedAt:    model.UsedAt,
	}
}

// LoginAttemptEntitiesToModels 登录尝试实体列表转业务模型列表
func (m *AuthMapper) LoginAttemptEntitiesToModels(entities []entity.LoginAttempt) []*model.LoginAttempt {
	models := make([]*model.LoginAttempt, len(entities))
	for i, entity := range entities {
		models[i] = m.LoginAttemptEntityToModel(&entity)
	}
	return models
}

// RefreshTokenEntitiesToModels 刷新令牌实体列表转业务模型列表
func (m *AuthMapper) RefreshTokenEntitiesToModels(entities []entity.RefreshToken) []*model.RefreshTokenInfo {
	models := make([]*model.RefreshTokenInfo, len(entities))
	for i, entity := range entities {
		models[i] = m.RefreshTokenEntityToModel(&entity)
	}
	return models
}

// PasswordResetEntitiesToModels 密码重置实体列表转业务模型列表
func (m *AuthMapper) PasswordResetEntitiesToModels(entities []entity.PasswordReset) []*model.PasswordReset {
	models := make([]*model.PasswordReset, len(entities))
	for i, entity := range entities {
		models[i] = m.PasswordResetEntityToModel(&entity)
	}
	return models
}
