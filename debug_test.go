package main

import (
	"context"
	"fmt"
	"log"

	"golang_backend/api/dto"
	"golang_backend/data/repository/postgres"
	"golang_backend/domain/auth/service"
	"golang_backend/shared/config"
	"golang_backend/shared/pkg/database"
	"golang_backend/shared/pkg/jwt"
	"golang_backend/shared/pkg/redis"
)

func main() {
	// 加载配置
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 初始化数据库
	db := database.InitPostgres(cfg)
	fmt.Println("Database connected successfully")

	// 初始化Redis
	redisClient := redis.InitRedis(cfg)
	fmt.Println("Redis connected successfully")

	// 初始化JWT管理器
	jwtManager := jwt.NewManager(cfg)

	// 初始化Repository层
	userRepo := postgres.NewUserRepository(db)
	authRepo := postgres.NewAuthRepository(db)

	// 初始化Service层
	authService := service.NewAuthService(userRepo, authRepo, jwtManager, redisClient, cfg)

	// 测试注册
	registerDTO := &dto.RegisterRequestDTO{
		Username:  "testuser6",
		Email:     "test6@example.com",
		Password:  "password123",
		FirstName: "Test",
		LastName:  "User",
	}

	fmt.Println("Testing registration...")
	response, err := authService.Register(context.Background(), registerDTO)
	if err != nil {
		fmt.Printf("Registration failed: %v\n", err)
	} else {
		fmt.Printf("Registration successful: %+v\n", response)
	}
}
