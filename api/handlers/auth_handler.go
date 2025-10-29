package handlers

import (
	"encoding/json"
	"net/http"

	"golang_backend/api/dto"
	"golang_backend/domain/auth/service"
	"golang_backend/shared/errors"

	"github.com/gorilla/mux"
)

// AuthHandler 认证处理器
type AuthHandler struct {
	authService *service.AuthService
}

// NewAuthHandler 创建认证处理器
func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

// Register 用户注册
// @Summary      用户注册
// @Description  创建新用户账户
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body dto.RegisterRequestDTO true "注册信息"
// @Success      201 {object} Response{data=dto.AuthResponseDTO} "注册成功"
// @Failure      400 {object} Response "请求参数错误"
// @Failure      409 {object} Response "用户名或邮箱已存在"
// @Router       /auth/register [post]
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var registerDTO dto.RegisterRequestDTO
	if err := json.NewDecoder(r.Body).Decode(&registerDTO); err != nil {
		errors.WriteErrorResponse(w, errors.ErrCodeInvalidParam, "无效的JSON数据", http.StatusBadRequest)
		return
	}

	response, err := h.authService.Register(r.Context(), &registerDTO)
	if err != nil {
		// 使用错误处理机制
		appErr := errors.GetOrCreateAppError(err)
		errors.WriteErrorResponse(w, appErr.Code, appErr.Message, appErr.HTTPStatus)
		return
	}

	errors.WriteCreatedResponse(w, "注册成功", response)
}

// Login 用户登录
// @Summary      用户登录
// @Description  用户登录获取访问令牌
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body dto.LoginRequestDTO true "登录信息"
// @Success      200 {object} Response{data=dto.AuthResponseDTO} "登录成功"
// @Failure      400 {object} Response "请求参数错误"
// @Failure      401 {object} Response "用户名或密码错误"
// @Router       /auth/login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var loginDTO dto.LoginRequestDTO
	if err := json.NewDecoder(r.Body).Decode(&loginDTO); err != nil {
		ErrorResponse(w, http.StatusBadRequest, "无效的JSON数据", nil)
		return
	}

	response, err := h.authService.Login(r.Context(), &loginDTO)
	if err != nil {
		ErrorResponse(w, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	SuccessResponse(w, http.StatusOK, "登录成功", response)
}

// RefreshToken 刷新令牌
// @Summary      刷新令牌
// @Description  使用刷新令牌获取新的访问令牌
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body dto.RefreshTokenRequestDTO true "刷新令牌信息"
// @Success      200 {object} Response{data=dto.AuthResponseDTO} "令牌刷新成功"
// @Failure      400 {object} Response "请求参数错误"
// @Failure      401 {object} Response "刷新令牌无效"
// @Router       /auth/refresh [post]
func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	var refreshDTO dto.RefreshTokenRequestDTO
	if err := json.NewDecoder(r.Body).Decode(&refreshDTO); err != nil {
		ErrorResponse(w, http.StatusBadRequest, "无效的JSON数据", nil)
		return
	}

	response, err := h.authService.RefreshToken(r.Context(), &refreshDTO)
	if err != nil {
		ErrorResponse(w, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	SuccessResponse(w, http.StatusOK, "令牌刷新成功", response)
}

// Logout 用户登出
// @Summary      用户登出
// @Description  用户登出，使令牌失效
// @Tags         auth
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} Response "登出成功"
// @Failure      401 {object} Response "未授权"
// @Router       /auth/logout [post]
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	// 从上下文获取用户ID（由中间件设置）
	userID, ok := r.Context().Value("user_id").(uint)
	if !ok {
		ErrorResponse(w, http.StatusUnauthorized, "未授权访问", nil)
		return
	}

	err := h.authService.Logout(r.Context(), userID)
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	SuccessResponse(w, http.StatusOK, "登出成功", nil)
}

// GetProfile 获取用户信息
// @Summary      获取用户信息
// @Description  获取当前用户信息
// @Tags         auth
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} Response{data=dto.UserDTO} "获取用户信息成功"
// @Failure      401 {object} Response "未授权"
// @Router       /auth/profile [get]
func (h *AuthHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	// 从上下文获取用户ID（由中间件设置）
	userID, ok := r.Context().Value("user_id").(uint)
	if !ok {
		ErrorResponse(w, http.StatusUnauthorized, "未授权访问", nil)
		return
	}

	// 根据用户ID获取用户信息
	user, err := h.authService.GetUserByID(r.Context(), userID)
	if err != nil {
		ErrorResponse(w, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	SuccessResponse(w, http.StatusOK, "获取用户信息成功", user)
}

// SetupAuthRoutes 设置认证相关路由
func (h *AuthHandler) SetupAuthRoutes(router *mux.Router) {
	// 认证路由（无需认证）
	auth := router.PathPrefix("/auth").Subrouter()

	// 用户注册
	auth.HandleFunc("/register", h.Register).
		Methods("POST").
		Name("Register")

	// 用户登录
	auth.HandleFunc("/login", h.Login).
		Methods("POST").
		Name("Login")

	// 刷新令牌
	auth.HandleFunc("/refresh", h.RefreshToken).
		Methods("POST").
		Name("RefreshToken")
}

// SetupProtectedAuthRoutes 设置需要认证的认证路由
func (h *AuthHandler) SetupProtectedAuthRoutes(router *mux.Router) {
	// 需要认证的认证路由
	auth := router.PathPrefix("/auth").Subrouter()

	// 用户登出
	auth.HandleFunc("/logout", h.Logout).
		Methods("POST").
		Name("Logout")

	// 获取用户信息
	auth.HandleFunc("/profile", h.GetProfile).
		Methods("GET").
		Name("GetProfile")
}
