package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"golang_backend/api/dto"
	"golang_backend/cmd/api/app"
	"golang_backend/shared/config"
	"golang_backend/shared/pkg/database"
	"golang_backend/shared/pkg/redis"

	"github.com/stretchr/testify/suite"
	"gorm.io/gorm"
)

// IntegrationTestSuite 集成测试套件
type IntegrationTestSuite struct {
	suite.Suite
	application *app.Application
	db          *gorm.DB
	redisClient *redis.Client
	config      *config.Config
}

// SetupSuite 测试套件初始化
func (suite *IntegrationTestSuite) SetupSuite() {
	// 设置测试环境
	os.Setenv("ENV", "testing")

	// 创建测试配置
	envConfig := config.NewEnvironmentConfig()
	cfg, err := envConfig.LoadEnvironment(config.Testing)
	suite.Require().NoError(err)
	suite.config = cfg

	// 初始化数据库
	db := database.InitPostgres(cfg)
	suite.db = db

	// 初始化Redis
	redisClient := redis.InitRedis(cfg)
	suite.redisClient = redisClient

	// 创建应用程序
	application := app.NewApplication(cfg)
	// 注意：这里需要修改Application结构体以支持设置DB和Redis
	// application.SetDB(suite.db)
	// application.SetRedisClient(suite.redisClient)

	// 初始化应用程序
	err = application.Initialize()
	suite.Require().NoError(err)

	suite.application = application
}

// TearDownSuite 测试套件清理
func (suite *IntegrationTestSuite) TearDownSuite() {
	// 清理测试数据
	suite.db.Exec("DELETE FROM users")

	// 关闭连接
	database.CloseDB(suite.db)
	suite.redisClient.Close()
}

// SetupTest 每个测试前的准备
func (suite *IntegrationTestSuite) SetupTest() {
	// 清理用户表
	suite.db.Exec("DELETE FROM users")
}

// TestAuthFlow 测试完整的认证流程
func (suite *IntegrationTestSuite) TestAuthFlow() {
	// 1. 用户注册
	registerReq := dto.RegisterRequestDTO{
		Username:  "testuser",
		Email:     "test@example.com",
		Password:  "password123",
		FirstName: "Test",
		LastName:  "User",
	}

	registerResp := suite.registerUser(registerReq)
	suite.Assert().Equal(http.StatusCreated, registerResp.StatusCode)
	suite.Assert().True(registerResp.Success)

	// 2. 用户登录
	loginReq := dto.LoginRequestDTO{
		Username: "testuser",
		Password: "password123",
	}

	loginResp := suite.loginUser(loginReq)
	suite.Assert().Equal(http.StatusOK, loginResp.StatusCode)
	suite.Assert().True(loginResp.Success)
	suite.Assert().NotNil(loginResp.Data.AccessToken)
	suite.Assert().NotNil(loginResp.Data.RefreshToken)

	// 3. 使用访问令牌获取用户信息
	profileResp := suite.getProfile(loginResp.Data.AccessToken)
	suite.Assert().Equal(http.StatusOK, profileResp.StatusCode)
	suite.Assert().True(profileResp.Success)

	// 4. 刷新令牌
	refreshReq := dto.RefreshTokenRequestDTO{
		RefreshToken: loginResp.Data.RefreshToken,
	}

	refreshResp := suite.refreshToken(refreshReq)
	suite.Assert().Equal(http.StatusOK, refreshResp.StatusCode)
	suite.Assert().True(refreshResp.Success)
	suite.Assert().NotNil(refreshResp.Data.AccessToken)

	// 5. 用户登出
	logoutResp := suite.logoutUser(loginResp.Data.AccessToken)
	suite.Assert().Equal(http.StatusOK, logoutResp.StatusCode)
	suite.Assert().True(logoutResp.Success)
}

// TestUserCRUD 测试用户CRUD操作
func (suite *IntegrationTestSuite) TestUserCRUD() {
	// 先注册一个用户用于认证
	registerReq := dto.RegisterRequestDTO{
		Username:  "admin",
		Email:     "admin@example.com",
		Password:  "password123",
		FirstName: "Admin",
		LastName:  "User",
	}

	registerResp := suite.registerUser(registerReq)
	suite.Require().Equal(http.StatusCreated, registerResp.StatusCode)

	// 登录获取令牌
	loginReq := dto.LoginRequestDTO{
		Username: "admin",
		Password: "password123",
	}

	loginResp := suite.loginUser(loginReq)
	suite.Require().Equal(http.StatusOK, loginResp.StatusCode)
	accessToken := loginResp.Data.AccessToken

	// 1. 创建用户
	createReq := dto.CreateUserDTO{
		Username:  "newuser",
		Email:     "new@example.com",
		Password:  "password123",
		FirstName: "New",
		LastName:  "User",
	}

	createResp := suite.createUser(createReq, accessToken)
	suite.Assert().Equal(http.StatusCreated, createResp.StatusCode)
	suite.Assert().True(createResp.Success)

	// 2. 获取用户列表
	listResp := suite.listUsers(accessToken)
	suite.Assert().Equal(http.StatusOK, listResp.StatusCode)
	suite.Assert().True(listResp.Success)
	suite.Assert().GreaterOrEqual(len(listResp.Data.Users), 1)

	// 3. 获取特定用户
	userID := uint(createResp.Data.User.(map[string]interface{})["id"].(float64))
	getResp := suite.getUser(userID, accessToken)
	suite.Assert().Equal(http.StatusOK, getResp.StatusCode)
	suite.Assert().True(getResp.Success)
	suite.Assert().Equal("newuser", getResp.Data.User.(map[string]interface{})["username"])

	// 4. 更新用户
	updateReq := dto.UpdateUserDTO{
		FirstName: stringPtr("Updated"),
		LastName:  stringPtr("Name"),
	}

	updateResp := suite.updateUser(userID, updateReq, accessToken)
	suite.Assert().Equal(http.StatusOK, updateResp.StatusCode)
	suite.Assert().True(updateResp.Success)
	suite.Assert().Equal("Updated", updateResp.Data.User.(map[string]interface{})["first_name"])

	// 5. 删除用户
	deleteResp := suite.deleteUser(userID, accessToken)
	suite.Assert().Equal(http.StatusOK, deleteResp.StatusCode)
	suite.Assert().True(deleteResp.Success)
}

// Helper methods for making HTTP requests

func (suite *IntegrationTestSuite) registerUser(req dto.RegisterRequestDTO) *Response {
	return suite.makeRequest("POST", "/api/v1/auth/register", req, "")
}

func (suite *IntegrationTestSuite) loginUser(req dto.LoginRequestDTO) *AuthResponse {
	return suite.makeAuthRequest("POST", "/api/v1/auth/login", req, "")
}

func (suite *IntegrationTestSuite) getProfile(accessToken string) *Response {
	return suite.makeRequest("GET", "/api/v1/auth/profile", nil, accessToken)
}

func (suite *IntegrationTestSuite) refreshToken(req dto.RefreshTokenRequestDTO) *AuthResponse {
	return suite.makeAuthRequest("POST", "/api/v1/auth/refresh", req, "")
}

func (suite *IntegrationTestSuite) logoutUser(accessToken string) *Response {
	return suite.makeRequest("POST", "/api/v1/auth/logout", nil, accessToken)
}

func (suite *IntegrationTestSuite) createUser(req dto.CreateUserDTO, accessToken string) *UserResponse {
	return suite.makeUserRequest("POST", "/api/v1/users", req, accessToken)
}

func (suite *IntegrationTestSuite) listUsers(accessToken string) *UserListResponse {
	return suite.makeUserListRequest("GET", "/api/v1/users", accessToken)
}

func (suite *IntegrationTestSuite) getUser(userID uint, accessToken string) *UserResponse {
	return suite.makeUserRequest("GET", fmt.Sprintf("/api/v1/users/%d", userID), nil, accessToken)
}

func (suite *IntegrationTestSuite) updateUser(userID uint, req dto.UpdateUserDTO, accessToken string) *UserResponse {
	return suite.makeUserRequest("PUT", fmt.Sprintf("/api/v1/users/%d", userID), req, accessToken)
}

func (suite *IntegrationTestSuite) deleteUser(userID uint, accessToken string) *Response {
	return suite.makeRequest("DELETE", fmt.Sprintf("/api/v1/users/%d", userID), nil, accessToken)
}

func (suite *IntegrationTestSuite) makeRequest(method, path string, body interface{}, accessToken string) *Response {
	router := suite.application.GetRouter()

	var reqBody []byte
	if body != nil {
		reqBody, _ = json.Marshal(body)
	}

	req := httptest.NewRequest(method, path, bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	if accessToken != "" {
		req.Header.Set("Authorization", "Bearer "+accessToken)
	}

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	var response Response
	json.Unmarshal(w.Body.Bytes(), &response)
	response.StatusCode = w.Code

	return &response
}

func (suite *IntegrationTestSuite) makeAuthRequest(method, path string, body interface{}, accessToken string) *AuthResponse {
	router := suite.application.GetRouter()

	var reqBody []byte
	if body != nil {
		reqBody, _ = json.Marshal(body)
	}

	req := httptest.NewRequest(method, path, bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	if accessToken != "" {
		req.Header.Set("Authorization", "Bearer "+accessToken)
	}

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	var response AuthResponse
	json.Unmarshal(w.Body.Bytes(), &response)
	response.StatusCode = w.Code

	return &response
}

func (suite *IntegrationTestSuite) makeUserRequest(method, path string, body interface{}, accessToken string) *UserResponse {
	router := suite.application.GetRouter()

	var reqBody []byte
	if body != nil {
		reqBody, _ = json.Marshal(body)
	}

	req := httptest.NewRequest(method, path, bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	if accessToken != "" {
		req.Header.Set("Authorization", "Bearer "+accessToken)
	}

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	var response UserResponse
	json.Unmarshal(w.Body.Bytes(), &response)
	response.StatusCode = w.Code

	return &response
}

func (suite *IntegrationTestSuite) makeUserListRequest(method, path, accessToken string) *UserListResponse {
	router := suite.application.GetRouter()

	req := httptest.NewRequest(method, path, nil)
	if accessToken != "" {
		req.Header.Set("Authorization", "Bearer "+accessToken)
	}

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	var response UserListResponse
	json.Unmarshal(w.Body.Bytes(), &response)
	response.StatusCode = w.Code

	return &response
}

// Response types for testing
type Response struct {
	Success    bool        `json:"success"`
	Message    string      `json:"message"`
	Data       interface{} `json:"data,omitempty"`
	StatusCode int
}

type AuthResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    struct {
		User         interface{} `json:"user"`
		AccessToken  string      `json:"access_token"`
		RefreshToken string      `json:"refresh_token"`
		ExpiresIn    int         `json:"expires_in"`
	} `json:"data"`
	StatusCode int
}

type UserResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    struct {
		User interface{} `json:"user"`
	} `json:"data"`
	StatusCode int
}

type UserListResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    struct {
		Users []interface{} `json:"users"`
		Total int64         `json:"total"`
		Page  int           `json:"page"`
		Limit int           `json:"limit"`
	} `json:"data"`
	StatusCode int
}

// Helper function
func stringPtr(s string) *string {
	return &s
}

// Run the test suite
func TestIntegrationTestSuite(t *testing.T) {
	suite.Run(t, new(IntegrationTestSuite))
}
