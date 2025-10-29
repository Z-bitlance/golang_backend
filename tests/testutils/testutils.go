package testutils

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"golang_backend/shared/config"
	"golang_backend/shared/pkg/database"
	"golang_backend/shared/pkg/redis"

	"gorm.io/gorm"
)

// TestConfig 测试配置
type TestConfig struct {
	DB          *gorm.DB
	RedisClient *redis.Client
	Config      *config.Config
}

// SetupTestEnvironment 设置测试环境
func SetupTestEnvironment(t *testing.T) *TestConfig {
	// 设置测试环境变量
	os.Setenv("ENV", "testing")

	// 创建测试配置
	envConfig := config.NewEnvironmentConfig()
	cfg, err := envConfig.LoadEnvironment(config.Testing)
	if err != nil {
		t.Fatalf("Failed to load test config: %v", err)
	}

	// 初始化数据库
	db := database.InitPostgres(cfg)
	if err := migrateTestDB(db); err != nil {
		t.Fatalf("Failed to migrate test database: %v", err)
	}

	// 初始化Redis
	redisClient := redis.InitRedis(cfg)

	return &TestConfig{
		DB:          db,
		RedisClient: redisClient,
		Config:      cfg,
	}
}

// CleanupTestEnvironment 清理测试环境
func CleanupTestEnvironment(t *testing.T, testConfig *TestConfig) {
	// 清理测试数据
	if err := cleanTestData(testConfig.DB); err != nil {
		t.Errorf("Failed to clean test data: %v", err)
	}

	// 关闭连接
	if err := database.CloseDB(testConfig.DB); err != nil {
		t.Errorf("Failed to close database: %v", err)
	}

	if err := testConfig.RedisClient.Close(); err != nil {
		t.Errorf("Failed to close Redis: %v", err)
	}
}

// migrateTestDB 迁移测试数据库
func migrateTestDB(db *gorm.DB) error {
	// 这里可以添加数据库迁移逻辑
	// 目前使用现有的迁移文件
	return nil
}

// cleanTestData 清理测试数据
func cleanTestData(db *gorm.DB) error {
	// 清理用户表
	if err := db.Exec("DELETE FROM users").Error; err != nil {
		return fmt.Errorf("failed to clean users table: %w", err)
	}

	// 重置自增ID
	if err := db.Exec("ALTER SEQUENCE users_id_seq RESTART WITH 1").Error; err != nil {
		return fmt.Errorf("failed to reset users sequence: %w", err)
	}

	return nil
}

// CreateTestUser 创建测试用户
func CreateTestUser(db *gorm.DB, username, email string) (uint, error) {
	// 这里可以添加创建测试用户的逻辑
	// 返回用户ID
	return 1, nil
}

// WaitForDB 等待数据库连接
func WaitForDB(db *gorm.DB, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("timeout waiting for database connection")
		default:
			sqlDB, err := db.DB()
			if err != nil {
				continue
			}
			if err := sqlDB.Ping(); err == nil {
				return nil
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
}

// WaitForRedis 等待Redis连接
func WaitForRedis(redisClient *redis.Client, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("timeout waiting for Redis connection")
		default:
			if _, err := redisClient.Ping(ctx).Result(); err == nil {
				return nil
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
}

