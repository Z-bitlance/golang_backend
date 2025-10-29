package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"golang_backend/api/dto"
	"golang_backend/domain/user/service"
	"golang_backend/shared/mapper"

	"github.com/gorilla/mux"
)

// UserHandler 用户处理器
type UserHandler struct {
	userService *service.UserService
	mapper      *mapper.UserMapper
}

// NewUserHandler 创建用户处理器
func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
		mapper:      mapper.NewUserMapper(),
	}
}

// CreateUser 创建用户
// @Summary      创建用户
// @Description  创建新用户（需要管理员权限）
// @Tags         users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body dto.CreateUserDTO true "用户信息"
// @Success      201 {object} Response{data=dto.UserDTO} "用户创建成功"
// @Failure      400 {object} Response "请求参数错误"
// @Failure      401 {object} Response "未授权"
// @Failure      409 {object} Response "用户名或邮箱已存在"
// @Router       /users [post]
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var createDTO dto.CreateUserDTO
	if err := json.NewDecoder(r.Body).Decode(&createDTO); err != nil {
		ErrorResponse(w, http.StatusBadRequest, "无效的JSON数据", nil)
		return
	}

	// DTO转Model
	createReq := h.mapper.DTOToModel(&createDTO)

	// 调用服务层
	if h.userService == nil {
		ErrorResponse(w, http.StatusInternalServerError, "服务未初始化", nil)
		return
	}

	user, err := h.userService.CreateUser(r.Context(), createReq)
	if err != nil {
		ErrorResponse(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	// Model转DTO
	userDTO := h.mapper.ModelToDTO(user)
	SuccessResponse(w, http.StatusCreated, "用户创建成功", userDTO)
}

// GetUser 获取用户
// @Summary      获取用户详情
// @Description  获取指定用户信息
// @Tags         users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "用户ID"
// @Success      200 {object} Response{data=dto.UserDTO} "获取用户成功"
// @Failure      400 {object} Response "请求参数错误"
// @Failure      401 {object} Response "未授权"
// @Failure      404 {object} Response "用户不存在"
// @Router       /users/{id} [get]
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ErrorResponse(w, http.StatusBadRequest, "无效的用户ID", nil)
		return
	}

	if h.userService == nil {
		ErrorResponse(w, http.StatusInternalServerError, "服务未初始化", nil)
		return
	}

	user, err := h.userService.GetUserByID(r.Context(), uint(id))
	if err != nil {
		if err.Error() == "user not found" {
			ErrorResponse(w, http.StatusNotFound, "用户不存在", nil)
			return
		}
		ErrorResponse(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	userDTO := h.mapper.ModelToDTO(user)
	SuccessResponse(w, http.StatusOK, "获取用户成功", userDTO)
}

// UpdateUser 更新用户
// @Summary      更新用户
// @Description  更新用户信息
// @Tags         users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "用户ID"
// @Param        request body dto.UpdateUserDTO true "用户信息"
// @Success      200 {object} Response{data=dto.UserDTO} "用户更新成功"
// @Failure      400 {object} Response "请求参数错误"
// @Failure      401 {object} Response "未授权"
// @Failure      404 {object} Response "用户不存在"
// @Router       /users/{id} [put]
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ErrorResponse(w, http.StatusBadRequest, "无效的用户ID", nil)
		return
	}

	var updateDTO dto.UpdateUserDTO
	if err := json.NewDecoder(r.Body).Decode(&updateDTO); err != nil {
		ErrorResponse(w, http.StatusBadRequest, "无效的JSON数据", nil)
		return
	}

	// DTO转Model
	updateReq := h.mapper.UpdateDTOToModel(&updateDTO)

	user, err := h.userService.UpdateUser(r.Context(), uint(id), updateReq)
	if err != nil {
		if err.Error() == "user not found" {
			ErrorResponse(w, http.StatusNotFound, "用户不存在", nil)
			return
		}
		ErrorResponse(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	userDTO := h.mapper.ModelToDTO(user)
	SuccessResponse(w, http.StatusOK, "用户更新成功", userDTO)
}

// DeleteUser 删除用户
// @Summary      删除用户
// @Description  删除用户（软删除）
// @Tags         users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "用户ID"
// @Success      200 {object} Response "用户删除成功"
// @Failure      400 {object} Response "请求参数错误"
// @Failure      401 {object} Response "未授权"
// @Failure      404 {object} Response "用户不存在"
// @Router       /users/{id} [delete]
func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ErrorResponse(w, http.StatusBadRequest, "无效的用户ID", nil)
		return
	}

	err = h.userService.DeleteUser(r.Context(), uint(id))
	if err != nil {
		if err.Error() == "user not found" {
			ErrorResponse(w, http.StatusNotFound, "用户不存在", nil)
			return
		}
		ErrorResponse(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	SuccessResponse(w, http.StatusOK, "用户删除成功", nil)
}

// ListUsers 获取用户列表
// @Summary      获取用户列表
// @Description  获取用户列表（分页）
// @Tags         users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        page query int false "页码" default(1)
// @Param        limit query int false "每页数量" default(10)
// @Success      200 {object} Response{data=dto.UserListDTO} "获取用户列表成功"
// @Failure      401 {object} Response "未授权"
// @Failure      500 {object} Response "服务器内部错误"
// @Router       /users [get]
func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	// 获取查询参数
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")

	page := 1
	limit := 10

	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	if h.userService == nil {
		ErrorResponse(w, http.StatusInternalServerError, "服务未初始化", nil)
		return
	}

	response, err := h.userService.ListUsers(r.Context(), page, limit)
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	// Model转DTO
	userDTOs := h.mapper.ModelsToDTOs(response.Users)
	listDTO := &dto.UserListDTO{
		Users: userDTOs,
		Total: response.Total,
		Page:  response.Page,
		Limit: response.Limit,
	}

	SuccessResponse(w, http.StatusOK, "获取用户列表成功", listDTO)
}

// SetupUserRoutes 设置用户管理路由
func (h *UserHandler) SetupUserRoutes(router *mux.Router) {
	users := router.PathPrefix("/users").Subrouter()

	// 获取用户列表
	users.HandleFunc("", h.ListUsers).
		Methods("GET").
		Name("ListUsers")

	// 创建用户
	users.HandleFunc("", h.CreateUser).
		Methods("POST").
		Name("CreateUser")

	// 获取指定用户
	users.HandleFunc("/{id:[0-9]+}", h.GetUser).
		Methods("GET").
		Name("GetUser")

	// 更新指定用户
	users.HandleFunc("/{id:[0-9]+}", h.UpdateUser).
		Methods("PUT").
		Name("UpdateUser")

	// 删除指定用户
	users.HandleFunc("/{id:[0-9]+}", h.DeleteUser).
		Methods("DELETE").
		Name("DeleteUser")
}
