package postgres

import (
	"context"
	"fmt"

	"golang_backend/data/entity"
	"golang_backend/domain/user/model"
	"golang_backend/domain/user/repository"
	"golang_backend/shared/mapper"

	"gorm.io/gorm"
)

// userRepository PostgreSQL用户仓储实现
type userRepository struct {
	db     *gorm.DB
	mapper *mapper.UserMapper
}

// NewUserRepository 创建PostgreSQL用户仓储
func NewUserRepository(db *gorm.DB) repository.UserRepository {
	return &userRepository{
		db:     db,
		mapper: mapper.NewUserMapper(),
	}
}

// Create 创建用户
func (r *userRepository) Create(ctx context.Context, user *model.UserWithPassword) (*model.User, error) {
	entity := r.mapper.ModelToEntityWithPassword(user)

	if err := r.db.WithContext(ctx).Create(entity).Error; err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return r.mapper.EntityToModel(entity), nil
}

// GetByID 根据ID获取用户
func (r *userRepository) GetByID(ctx context.Context, id uint) (*model.User, error) {
	var entity entity.User

	if err := r.db.WithContext(ctx).First(&entity, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user by ID: %w", err)
	}

	return r.mapper.EntityToModel(&entity), nil
}

// GetByUsername 根据用户名获取用户（包含密码）
func (r *userRepository) GetByUsername(ctx context.Context, username string) (*model.UserWithPassword, error) {
	var entity entity.User

	if err := r.db.WithContext(ctx).Where("username = ?", username).First(&entity).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user by username: %w", err)
	}

	return r.mapper.EntityToModelWithPassword(&entity), nil
}

// GetByEmail 根据邮箱获取用户
func (r *userRepository) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	var entity entity.User

	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&entity).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}

	return r.mapper.EntityToModel(&entity), nil
}

// Update 更新用户
func (r *userRepository) Update(ctx context.Context, id uint, updateData *model.UpdateUserRequest) (*model.User, error) {
	var entity entity.User

	// 先获取现有用户
	if err := r.db.WithContext(ctx).First(&entity, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user for update: %w", err)
	}

	// 更新字段
	updates := make(map[string]interface{})
	if updateData.Username != nil {
		updates["username"] = *updateData.Username
	}
	if updateData.Email != nil {
		updates["email"] = *updateData.Email
	}
	if updateData.FirstName != nil {
		updates["first_name"] = *updateData.FirstName
	}
	if updateData.LastName != nil {
		updates["last_name"] = *updateData.LastName
	}
	if updateData.Avatar != nil {
		updates["avatar"] = *updateData.Avatar
	}
	if updateData.IsActive != nil {
		updates["is_active"] = *updateData.IsActive
	}

	if err := r.db.WithContext(ctx).Model(&entity).Updates(updates).Error; err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	// 重新获取更新后的用户
	if err := r.db.WithContext(ctx).First(&entity, id).Error; err != nil {
		return nil, fmt.Errorf("failed to get updated user: %w", err)
	}

	return r.mapper.EntityToModel(&entity), nil
}

// Delete 删除用户（软删除）
func (r *userRepository) Delete(ctx context.Context, id uint) error {
	if err := r.db.WithContext(ctx).Delete(&entity.User{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	return nil
}

// List 获取用户列表
func (r *userRepository) List(ctx context.Context, page, limit int) (*model.UserListResponse, error) {
	var entities []entity.User
	var total int64

	// 计算偏移量
	offset := (page - 1) * limit

	// 获取总数
	if err := r.db.WithContext(ctx).Model(&entity.User{}).Count(&total).Error; err != nil {
		return nil, fmt.Errorf("failed to count users: %w", err)
	}

	// 获取用户列表
	if err := r.db.WithContext(ctx).
		Offset(offset).
		Limit(limit).
		Order("created_at DESC").
		Find(&entities).Error; err != nil {
		return nil, fmt.Errorf("failed to get users list: %w", err)
	}

	users := r.mapper.EntitiesToModels(entities)

	return &model.UserListResponse{
		Users: users,
		Total: total,
		Page:  page,
		Limit: limit,
	}, nil
}

// ExistsByUsername 检查用户名是否存在
func (r *userRepository) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	var count int64

	if err := r.db.WithContext(ctx).Model(&entity.User{}).Where("username = ?", username).Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check username existence: %w", err)
	}

	return count > 0, nil
}

// ExistsByEmail 检查邮箱是否存在
func (r *userRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	var count int64

	if err := r.db.WithContext(ctx).Model(&entity.User{}).Where("email = ?", email).Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check email existence: %w", err)
	}

	return count > 0, nil
}

// UpdatePassword 更新密码
func (r *userRepository) UpdatePassword(ctx context.Context, id uint, hashedPassword string) error {
	if err := r.db.WithContext(ctx).Model(&entity.User{}).Where("id = ?", id).Update("password", hashedPassword).Error; err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}
	return nil
}
