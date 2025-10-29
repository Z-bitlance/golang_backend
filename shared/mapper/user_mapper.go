package mapper

import (
	"golang_backend/api/dto"
	"golang_backend/data/entity"
	"golang_backend/domain/user/model"
)

// UserMapper 用户映射器
type UserMapper struct{}

// NewUserMapper 创建用户映射器
func NewUserMapper() *UserMapper {
	return &UserMapper{}
}

// EntityToModel 实体转业务模型
func (m *UserMapper) EntityToModel(entity *entity.User) *model.User {
	return &model.User{
		ID:        entity.ID,
		Username:  entity.Username,
		Email:     entity.Email,
		FirstName: entity.FirstName,
		LastName:  entity.LastName,
		Avatar:    entity.Avatar,
		IsActive:  entity.IsActive,
		CreatedAt: entity.CreatedAt,
		UpdatedAt: entity.UpdatedAt,
	}
}

// ModelToEntity 业务模型转实体
func (m *UserMapper) ModelToEntity(model *model.User) *entity.User {
	return &entity.User{
		ID:        model.ID,
		Username:  model.Username,
		Email:     model.Email,
		FirstName: model.FirstName,
		LastName:  model.LastName,
		Avatar:    model.Avatar,
		IsActive:  model.IsActive,
		CreatedAt: model.CreatedAt,
		UpdatedAt: model.UpdatedAt,
	}
}

// ModelToEntityWithPassword 带密码的业务模型转实体
func (m *UserMapper) ModelToEntityWithPassword(model *model.UserWithPassword) *entity.User {
	return &entity.User{
		ID:        model.ID,
		Username:  model.Username,
		Email:     model.Email,
		Password:  model.Password,
		FirstName: model.FirstName,
		LastName:  model.LastName,
		Avatar:    model.Avatar,
		IsActive:  model.IsActive,
		CreatedAt: model.CreatedAt,
		UpdatedAt: model.UpdatedAt,
	}
}

// EntityToModelWithPassword 实体转带密码的业务模型
func (m *UserMapper) EntityToModelWithPassword(entity *entity.User) *model.UserWithPassword {
	return &model.UserWithPassword{
		User: model.User{
			ID:        entity.ID,
			Username:  entity.Username,
			Email:     entity.Email,
			FirstName: entity.FirstName,
			LastName:  entity.LastName,
			Avatar:    entity.Avatar,
			IsActive:  entity.IsActive,
			CreatedAt: entity.CreatedAt,
			UpdatedAt: entity.UpdatedAt,
		},
		Password: entity.Password,
	}
}

// DTOToModel DTO转业务模型
func (m *UserMapper) DTOToModel(dto *dto.CreateUserDTO) *model.CreateUserRequest {
	return &model.CreateUserRequest{
		Username:  dto.Username,
		Email:     dto.Email,
		Password:  dto.Password,
		FirstName: dto.FirstName,
		LastName:  dto.LastName,
		Avatar:    dto.Avatar,
	}
}

// UpdateDTOToModel 更新DTO转业务模型
func (m *UserMapper) UpdateDTOToModel(dto *dto.UpdateUserDTO) *model.UpdateUserRequest {
	return &model.UpdateUserRequest{
		Username:  dto.Username,
		Email:     dto.Email,
		FirstName: dto.FirstName,
		LastName:  dto.LastName,
		Avatar:    dto.Avatar,
		IsActive:  dto.IsActive,
	}
}

// ModelToDTO 业务模型转DTO
func (m *UserMapper) ModelToDTO(model *model.User) *dto.UserDTO {
	return &dto.UserDTO{
		ID:        model.ID,
		Username:  model.Username,
		Email:     model.Email,
		FirstName: model.FirstName,
		LastName:  model.LastName,
		Avatar:    model.Avatar,
		IsActive:  model.IsActive,
		CreatedAt: model.CreatedAt,
		UpdatedAt: model.UpdatedAt,
	}
}

// ModelsToDTOs 业务模型列表转DTO列表
func (m *UserMapper) ModelsToDTOs(models []model.User) []dto.UserDTO {
	dtos := make([]dto.UserDTO, len(models))
	for i, model := range models {
		dtos[i] = *m.ModelToDTO(&model)
	}
	return dtos
}

// EntitiesToModels 实体列表转业务模型列表
func (m *UserMapper) EntitiesToModels(entities []entity.User) []model.User {
	models := make([]model.User, len(entities))
	for i, entity := range entities {
		models[i] = *m.EntityToModel(&entity)
	}
	return models
}

// EntitiesToDTOs 实体列表转DTO列表
func (m *UserMapper) EntitiesToDTOs(entities []entity.User) []dto.UserDTO {
	models := m.EntitiesToModels(entities)
	return m.ModelsToDTOs(models)
}

// RegisterDTOToModel 注册DTO转业务模型
func (m *UserMapper) RegisterDTOToModel(dto *dto.RegisterRequestDTO) *model.CreateUserRequest {
	return &model.CreateUserRequest{
		Username:  dto.Username,
		Email:     dto.Email,
		Password:  dto.Password,
		FirstName: dto.FirstName,
		LastName:  dto.LastName,
	}
}

// ModelToAuthResponseDTO 业务模型转认证响应DTO
func (m *UserMapper) ModelToAuthResponseDTO(model *model.User, accessToken, refreshToken string, expiresIn int64) *dto.AuthResponseDTO {
	return &dto.AuthResponseDTO{
		User:         *m.ModelToDTO(model),
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    expiresIn,
	}
}
