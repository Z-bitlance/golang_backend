package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

// Environment 环境类型
type Environment string

const (
	Development Environment = "development"
	Testing     Environment = "testing"
	Staging     Environment = "staging"
	Production  Environment = "production"
)

// EnvironmentConfig 环境配置
type EnvironmentConfig struct {
	Environment Environment
	Config      *Config
}

// NewEnvironmentConfig 创建环境配置
func NewEnvironmentConfig() *EnvironmentConfig {
	return &EnvironmentConfig{}
}

// LoadEnvironment 加载环境配置
func (ec *EnvironmentConfig) LoadEnvironment(env Environment) (*Config, error) {
	ec.Environment = env

	// 设置环境变量
	os.Setenv("ENV", string(env))

	// 根据环境加载不同的配置
	switch env {
	case Development:
		return ec.loadDevelopmentConfig()
	case Testing:
		return ec.loadTestingConfig()
	case Staging:
		return ec.loadStagingConfig()
	case Production:
		return ec.loadProductionConfig()
	default:
		return nil, fmt.Errorf("unsupported environment: %s", env)
	}
}

// loadDevelopmentConfig 加载开发环境配置
func (ec *EnvironmentConfig) loadDevelopmentConfig() (*Config, error) {
	config := &Config{
		Server: ServerConfig{
			Host: "localhost",
			Port: "8081",
		},
		Database: DatabaseConfig{
			Host:     "localhost",
			Port:     "5432",
			User:     "postgres",
			Password: "postgres123",
			Name:     "golang_backend_dev",
			SSLMode:  "disable",
		},
		Redis: RedisConfig{
			Host:     "localhost",
			Port:     "6379",
			Password: "",
			DB:       0,
		},
		JWT: JWTConfig{
			Secret:                     "dev-secret-key-change-in-production",
			AccessTokenExpireHours:     24,
			RefreshTokenExpireHours:    168,
			AccessTokenExpireDuration:  24 * 3600 * 1000000000,  // 24小时
			RefreshTokenExpireDuration: 168 * 3600 * 1000000000, // 7天
		},
		Log: LogConfig{
			Level:  "debug",
			Format: "console",
		},
		Env: "development",
	}

	ec.Config = config
	return config, nil
}

// loadTestingConfig 加载测试环境配置
func (ec *EnvironmentConfig) loadTestingConfig() (*Config, error) {
	config := &Config{
		Server: ServerConfig{
			Host: "localhost",
			Port: "8082",
		},
		Database: DatabaseConfig{
			Host:     "localhost",
			Port:     "5432",
			User:     "postgres",
			Password: "postgres123",
			Name:     "golang_backend_test",
			SSLMode:  "disable",
		},
		Redis: RedisConfig{
			Host:     "localhost",
			Port:     "6379",
			Password: "",
			DB:       1,
		},
		JWT: JWTConfig{
			Secret:                     "test-secret-key",
			AccessTokenExpireHours:     1,
			RefreshTokenExpireHours:    24,
			AccessTokenExpireDuration:  1 * 3600 * 1000000000,
			RefreshTokenExpireDuration: 24 * 3600 * 1000000000,
		},
		Log: LogConfig{
			Level:  "info",
			Format: "json",
		},
		Env: "testing",
	}

	ec.Config = config
	return config, nil
}

// loadStagingConfig 加载预发布环境配置
func (ec *EnvironmentConfig) loadStagingConfig() (*Config, error) {
	config := &Config{
		Server: ServerConfig{
			Host: "0.0.0.0",
			Port: "8080",
		},
		Database: DatabaseConfig{
			Host:     "staging-db-host",
			Port:     "5432",
			User:     "postgres",
			Password: "staging-password",
			Name:     "golang_backend_staging",
			SSLMode:  "require",
		},
		Redis: RedisConfig{
			Host:     "staging-redis-host",
			Port:     "6379",
			Password: "staging-redis-password",
			DB:       0,
		},
		JWT: JWTConfig{
			Secret:                     "staging-secret-key",
			AccessTokenExpireHours:     12,
			RefreshTokenExpireHours:    168,
			AccessTokenExpireDuration:  12 * 3600 * 1000000000,
			RefreshTokenExpireDuration: 168 * 3600 * 1000000000,
		},
		Log: LogConfig{
			Level:  "info",
			Format: "json",
		},
		Env: "staging",
	}

	ec.Config = config
	return config, nil
}

// loadProductionConfig 加载生产环境配置
func (ec *EnvironmentConfig) loadProductionConfig() (*Config, error) {
	config := &Config{
		Server: ServerConfig{
			Host: "0.0.0.0",
			Port: "8080",
		},
		Database: DatabaseConfig{
			Host:     "production-db-host",
			Port:     "5432",
			User:     "postgres",
			Password: "production-password",
			Name:     "golang_backend_prod",
			SSLMode:  "require",
		},
		Redis: RedisConfig{
			Host:     "production-redis-host",
			Port:     "6379",
			Password: "production-redis-password",
			DB:       0,
		},
		JWT: JWTConfig{
			Secret:                     "production-secret-key",
			AccessTokenExpireHours:     8,
			RefreshTokenExpireHours:    168,
			AccessTokenExpireDuration:  8 * 3600 * 1000000000,
			RefreshTokenExpireDuration: 168 * 3600 * 1000000000,
		},
		Log: LogConfig{
			Level:  "error",
			Format: "json",
		},
		Env: "production",
	}

	ec.Config = config
	return config, nil
}

// GetEnvironmentFromArgs 从命令行参数获取环境
func GetEnvironmentFromArgs() Environment {
	if len(os.Args) < 2 {
		return Development // 默认开发环境
	}

	env := strings.ToLower(os.Args[1])
	switch env {
	case "dev", "development":
		return Development
	case "test", "testing":
		return Testing
	case "stage", "staging":
		return Staging
	case "prod", "production":
		return Production
	default:
		return Development
	}
}

// CreateEnvironmentCommand 创建环境选择命令
func CreateEnvironmentCommand() *cobra.Command {
	var rootCmd = &cobra.Command{
		Use:   "golang_backend [environment]",
		Short: "Go Backend Application",
		Long:  "A Go backend application with different environment configurations",
		Args:  cobra.MaximumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			var env Environment
			if len(args) > 0 {
				env = Environment(strings.ToLower(args[0]))
			} else {
				env = Development
			}

			fmt.Printf("Starting application in %s environment...\n", env)
			// 这里会调用主应用启动逻辑
		},
	}

	// 添加环境选项
	rootCmd.Flags().StringP("env", "e", "development", "Environment to run (development, testing, staging, production)")

	return rootCmd
}

// PrintEnvironmentInfo 打印环境信息
func (ec *EnvironmentConfig) PrintEnvironmentInfo() {
	fmt.Printf("🚀 Environment: %s\n", ec.Environment)
	fmt.Printf("📡 Server: %s:%s\n", ec.Config.Server.Host, ec.Config.Server.Port)
	fmt.Printf("🗄️  Database: %s:%s/%s\n", ec.Config.Database.Host, ec.Config.Database.Port, ec.Config.Database.Name)
	fmt.Printf("🔴 Redis: %s:%s (DB: %d)\n", ec.Config.Redis.Host, ec.Config.Redis.Port, ec.Config.Redis.DB)
	fmt.Printf("📝 Log Level: %s\n", ec.Config.Log.Level)
	fmt.Println(strings.Repeat("=", 50))
}
