package user

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"golang_backend/api/dto"
	"golang_backend/api/handlers"

	"github.com/stretchr/testify/assert"
)

func TestUserHandler_CreateUser(t *testing.T) {
	// 创建处理器（暂时跳过服务层）
	handler := handlers.NewUserHandler(nil)

	// 创建测试请求
	createReq := dto.CreateUserDTO{
		Username:  "testuser",
		Email:     "test@example.com",
		Password:  "password123",
		FirstName: "Test",
		LastName:  "User",
	}

	reqBody, _ := json.Marshal(createReq)
	req := httptest.NewRequest("POST", "/users", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")

	// 创建响应记录器
	w := httptest.NewRecorder()

	// 执行请求
	handler.CreateUser(w, req)

	// 验证响应（应该返回错误，因为服务为nil）
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestUserHandler_GetUser(t *testing.T) {
	// 创建处理器（暂时跳过服务层）
	handler := handlers.NewUserHandler(nil)

	// 创建测试请求
	req := httptest.NewRequest("GET", "/users/1", nil)

	// 创建响应记录器
	w := httptest.NewRecorder()

	// 执行请求
	handler.GetUser(w, req)

	// 验证响应（应该返回错误，因为ID解析失败）
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestUserHandler_ListUsers(t *testing.T) {
	// 创建处理器（暂时跳过服务层）
	handler := handlers.NewUserHandler(nil)

	// 创建测试请求
	req := httptest.NewRequest("GET", "/users?page=1&limit=10", nil)

	// 创建响应记录器
	w := httptest.NewRecorder()

	// 执行请求
	handler.ListUsers(w, req)

	// 验证响应（应该返回错误，因为服务为nil）
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
