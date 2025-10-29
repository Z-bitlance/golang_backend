package repository

import (
	"context"
	"golang_backend/domain/user/model"
)

// UserRepository 用户仓储接口
type UserRepository interface {
	// Create 创建用户
	Create(ctx context.Context, user *model.UserWithPassword) (*model.User, error)

	// GetByID 根据ID获取用户
	GetByID(ctx context.Context, id uint) (*model.User, error)

	// GetByUsername 根据用户名获取用户（包含密码）
	GetByUsername(ctx context.Context, username string) (*model.UserWithPassword, error)

	// GetByEmail 根据邮箱获取用户
	GetByEmail(ctx context.Context, email string) (*model.User, error)

	// Update 更新用户
	Update(ctx context.Context, id uint, user *model.UpdateUserRequest) (*model.User, error)

	// Delete 删除用户（软删除）
	Delete(ctx context.Context, id uint) error

	// List 获取用户列表
	List(ctx context.Context, page, limit int) (*model.UserListResponse, error)

	// ExistsByUsername 检查用户名是否存在
	ExistsByUsername(ctx context.Context, username string) (bool, error)

	// ExistsByEmail 检查邮箱是否存在
	ExistsByEmail(ctx context.Context, email string) (bool, error)

	// UpdatePassword 更新密码
	UpdatePassword(ctx context.Context, id uint, hashedPassword string) error
}
