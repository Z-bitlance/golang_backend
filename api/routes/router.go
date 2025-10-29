package routes

import (
	"fmt"
	"net/http"
	"strings"

	"golang_backend/api/handlers"
	"golang_backend/shared/middleware"

	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger"
)

// APIRouter API路由器
type APIRouter struct {
	router      *mux.Router
	authHandler *handlers.AuthHandler
	userHandler *handlers.UserHandler
	middleware  *middleware.MiddlewareManager
}

// NewAPIRouter 创建API路由器
func NewAPIRouter(
	authHandler *handlers.AuthHandler,
	userHandler *handlers.UserHandler,
	middleware *middleware.MiddlewareManager,
) *APIRouter {
	return &APIRouter{
		router:      mux.NewRouter(),
		authHandler: authHandler,
		userHandler: userHandler,
		middleware:  middleware,
	}
}

// SetupRoutes 设置所有路由
func (r *APIRouter) SetupRoutes() *mux.Router {
	// 应用全局中间件
	r.applyGlobalMiddleware()

	// 设置API路由
	r.setupAPIRoutes()

	// 设置健康检查路由
	r.setupHealthRoutes()

	// 设置Swagger文档路由
	r.setupSwaggerRoutes()

	// 设置错误处理器
	r.SetupErrorHandlers()

	return r.router
}

// applyGlobalMiddleware 应用全局中间件
func (r *APIRouter) applyGlobalMiddleware() {
	// 错误恢复中间件（最外层）
	r.router.Use(r.middleware.ErrorRecovery)

	// 错误处理中间件
	r.router.Use(r.middleware.ErrorHandler)

	// CORS中间件
	r.router.Use(r.middleware.CORS)
	r.router.Use(r.middleware.SecurityHeaders)

	// 日志中间件
	r.router.Use(r.middleware.Logging)
}

// setupAPIRoutes 设置API路由
func (r *APIRouter) setupAPIRoutes() {
	// API v1 路由组
	api := r.router.PathPrefix("/api/v1").Subrouter()

	// 设置认证路由（无需认证）
	r.authHandler.SetupAuthRoutes(api)

	// 设置需要认证的路由
	r.setupProtectedRoutes(api)
}

// setupProtectedRoutes 设置需要认证的路由
func (r *APIRouter) setupProtectedRoutes(api *mux.Router) {
	// 需要认证的路由组
	protected := api.PathPrefix("").Subrouter()
	protected.Use(r.middleware.RequireAuth)

	// 设置需要认证的认证路由
	r.authHandler.SetupProtectedAuthRoutes(protected)

	// 设置用户管理路由
	r.userHandler.SetupUserRoutes(protected)
}

// setupHealthRoutes 设置健康检查路由
func (r *APIRouter) setupHealthRoutes() {
	r.router.HandleFunc("/health", handlers.HealthCheck).
		Methods("GET").
		Name("HealthCheck")

	r.router.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("pong"))
	}).Methods("GET").Name("Ping")
}

// GetRouter 获取路由器
func (r *APIRouter) GetRouter() *mux.Router {
	return r.router
}

// PrintRoutes 打印所有路由信息
func (r *APIRouter) PrintRoutes() {
	fmt.Println("📋 API Routes:")
	fmt.Println(strings.Repeat("=", 50))

	r.router.Walk(func(route *mux.Route, router *mux.Router, ancestors []*mux.Route) error {
		template, _ := route.GetPathTemplate()
		methods, _ := route.GetMethods()
		name := route.GetName()

		if name != "" {
			fmt.Printf("🔗 %-20s %-10s %s\n", name, strings.Join(methods, ","), template)
		}
		return nil
	})

	fmt.Println(strings.Repeat("=", 50))
}

// setupSwaggerRoutes 设置Swagger文档路由
func (r *APIRouter) setupSwaggerRoutes() {
	// Swagger UI 路由
	r.router.PathPrefix("/swagger/").Handler(httpSwagger.Handler(
		httpSwagger.DeepLinking(true),
		httpSwagger.DocExpansion("none"),
		httpSwagger.DomID("swagger-ui"),
		httpSwagger.InstanceName("swagger"),
	))

	// API文档重定向
	r.router.HandleFunc("/docs", func(w http.ResponseWriter, req *http.Request) {
		http.Redirect(w, req, "/swagger/", http.StatusMovedPermanently)
	}).Methods("GET").Name("SwaggerDocs")

	// API文档JSON - 使用生成的文档
	r.router.HandleFunc("/swagger/doc.json", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		// 临时返回基本JSON，实际应该使用生成的docs包
		w.Write([]byte(`{"swagger":"2.0","info":{"title":"Go Backend API","version":"1.0"}}`))
	}).Methods("GET").Name("SwaggerJSON")
}

// SetupErrorHandlers 设置错误处理器
func (r *APIRouter) SetupErrorHandlers() {
	// 设置404处理器
	r.router.NotFoundHandler = r.middleware.NotFoundHandler()

	// 设置405处理器
	r.router.MethodNotAllowedHandler = r.middleware.MethodNotAllowedHandler()
}
