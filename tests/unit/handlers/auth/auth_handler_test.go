package auth

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"golang_backend/api/dto"
	"golang_backend/api/handlers"
	authService "golang_backend/domain/auth/service"
	"golang_backend/domain/user/model"
	"golang_backend/shared/config"
	"golang_backend/shared/pkg/jwt"
	"golang_backend/tests/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestAuthHandler_Register(t *testing.T) {
	// 创建Mock对象
	mockUserRepo := new(mocks.MockUserRepository)

	// 设置Mock期望
	mockUserRepo.On("ExistsByUsername", mock.Anything, "testuser").Return(false, nil)
	mockUserRepo.On("ExistsByEmail", mock.Anything, "test@example.com").Return(false, nil)
	mockUserRepo.On("Create", mock.Anything, mock.AnythingOfType("*model.UserWithPassword")).Return(
		&model.User{
			ID:        1,
			Username:  "testuser",
			Email:     "test@example.com",
			FirstName: "Test",
			LastName:  "User",
			IsActive:  true,
		}, nil)

	// 创建配置和JWT管理器
	cfg := &config.Config{
		JWT: config.JWTConfig{
			Secret: "test-secret",
		},
	}
	jwtManager := jwt.NewManager(cfg)

	// 创建认证服务（暂时跳过Redis）
	authSvc := authService.NewAuthService(mockUserRepo, jwtManager, nil, cfg)

	// 创建处理器
	handler := handlers.NewAuthHandler(authSvc)

	// 创建测试请求
	registerReq := dto.RegisterRequestDTO{
		Username:  "testuser",
		Email:     "test@example.com",
		Password:  "password123",
		FirstName: "Test",
		LastName:  "User",
	}

	reqBody, _ := json.Marshal(registerReq)
	req := httptest.NewRequest("POST", "/auth/register", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")

	// 创建响应记录器
	w := httptest.NewRecorder()

	// 执行请求
	handler.Register(w, req)

	// 验证响应
	assert.Equal(t, http.StatusCreated, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.True(t, response["success"].(bool))

	// 验证Mock调用
	mockUserRepo.AssertExpectations(t)
}

func TestAuthHandler_Login(t *testing.T) {
	// 创建Mock对象
	mockUserRepo := new(mocks.MockUserRepository)

	// 设置Mock期望
	mockUserRepo.On("GetByUsername", mock.Anything, "testuser").Return(
		&model.UserWithPassword{
			User: model.User{
				ID:        1,
				Username:  "testuser",
				Email:     "test@example.com",
				FirstName: "Test",
				LastName:  "User",
				IsActive:  true,
			},
			Password: "$2a$10$X4/Y7Ybyl535auyDpt0bV.Mnj2mJhgzAAbYSRhw3GPN6717cJmOz2", // password123
		}, nil)

	// 创建配置和JWT管理器
	cfg := &config.Config{
		JWT: config.JWTConfig{
			Secret: "test-secret",
		},
	}
	jwtManager := jwt.NewManager(cfg)

	// 创建认证服务（暂时跳过Redis）
	authSvc := authService.NewAuthService(mockUserRepo, jwtManager, nil, cfg)

	// 创建处理器
	handler := handlers.NewAuthHandler(authSvc)

	// 创建测试请求
	loginReq := dto.LoginRequestDTO{
		Username: "testuser",
		Password: "password123",
	}

	reqBody, _ := json.Marshal(loginReq)
	req := httptest.NewRequest("POST", "/auth/login", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")

	// 创建响应记录器
	w := httptest.NewRecorder()

	// 执行请求
	handler.Login(w, req)

	// 验证响应
	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.True(t, response["success"].(bool))

	// 验证Mock调用
	mockUserRepo.AssertExpectations(t)
}
