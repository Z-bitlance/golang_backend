package app

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang_backend/api/handlers"
	"golang_backend/api/routes"
	"golang_backend/data/repository/postgres"
	authService "golang_backend/domain/auth/service"
	userService "golang_backend/domain/user/service"
	"golang_backend/shared/config"
	"golang_backend/shared/middleware"
	"golang_backend/shared/pkg/database"
	"golang_backend/shared/pkg/jwt"
	"golang_backend/shared/pkg/redis"

	"github.com/gorilla/mux"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Application 应用程序
type Application struct {
	config      *config.Config
	logger      *zap.Logger
	server      *http.Server
	router      *routes.APIRouter
	db          *gorm.DB
	redisClient *redis.Client
}

// NewApplication 创建应用程序
func NewApplication(cfg *config.Config) *Application {
	return &Application{
		config: cfg,
	}
}

// Initialize 初始化应用程序
func (app *Application) Initialize() error {
	// 初始化日志
	logger, err := app.initLogger()
	if err != nil {
		return fmt.Errorf("failed to initialize logger: %w", err)
	}
	app.logger = logger
	defer logger.Sync()

	logger.Info("Starting application", zap.String("env", app.config.Env))

	// 初始化数据库
	db, err := app.initDatabase()
	if err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}
	app.db = db

	// 初始化Redis
	redisClient, err := app.initRedis()
	if err != nil {
		return fmt.Errorf("failed to initialize Redis: %w", err)
	}
	app.redisClient = redisClient

	// 初始化JWT管理器
	jwtManager := jwt.NewManager(app.config)

	// 初始化Repository层
	userRepo := postgres.NewUserRepository(app.db)
	authRepo := postgres.NewAuthRepository(app.db)

	// 初始化Service层
	authService := authService.NewAuthService(userRepo, authRepo, jwtManager, app.redisClient, app.config)
	userService := userService.NewUserService(userRepo)

	// 初始化Handler层
	authHandler := handlers.NewAuthHandler(authService)
	userHandler := handlers.NewUserHandler(userService)

	// 初始化中间件管理器
	middlewareManager := middleware.NewMiddlewareManager(authService, logger, app.config)

	// 初始化路由器
	app.router = routes.NewAPIRouter(authHandler, userHandler, middlewareManager)

	return nil
}

// initLogger 初始化日志
func (app *Application) initLogger() (*zap.Logger, error) {
	var loggerConfig zap.Config

	if app.config.IsDevelopment() {
		loggerConfig = zap.NewDevelopmentConfig()
	} else {
		loggerConfig = zap.NewProductionConfig()
	}

	// 设置日志级别
	switch app.config.Log.Level {
	case "debug":
		loggerConfig.Level = zap.NewAtomicLevelAt(zap.DebugLevel)
	case "info":
		loggerConfig.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	case "warn":
		loggerConfig.Level = zap.NewAtomicLevelAt(zap.WarnLevel)
	case "error":
		loggerConfig.Level = zap.NewAtomicLevelAt(zap.ErrorLevel)
	default:
		loggerConfig.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	}

	// 设置日志格式
	if app.config.Log.Format == "json" {
		loggerConfig.Encoding = "json"
	} else {
		loggerConfig.Encoding = "console"
	}

	return loggerConfig.Build()
}

// initDatabase 初始化数据库
func (app *Application) initDatabase() (*gorm.DB, error) {
	db := database.InitPostgres(app.config)
	app.logger.Info("Database connected successfully")
	return db, nil
}

// initRedis 初始化Redis
func (app *Application) initRedis() (*redis.Client, error) {
	redisClient := redis.InitRedis(app.config)
	app.logger.Info("Redis connected successfully")
	return redisClient, nil
}

// Start 启动应用程序
func (app *Application) Start() error {
	// 设置路由
	router := app.router.SetupRoutes()

	// 打印路由信息
	app.router.PrintRoutes()

	// 创建HTTP服务器
	app.server = &http.Server{
		Addr:         app.config.GetServerAddr(),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// 启动服务器
	go func() {
		app.logger.Info("Server starting", zap.String("addr", app.server.Addr))
		if err := app.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			app.logger.Fatal("Server failed to start", zap.Error(err))
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	app.logger.Info("Server shutting down...")

	// 优雅关闭服务器
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := app.server.Shutdown(ctx); err != nil {
		app.logger.Fatal("Server forced to shutdown", zap.Error(err))
	}

	app.logger.Info("Server exited")

	// 关闭数据库连接
	if app.db != nil {
		if err := database.CloseDB(app.db); err != nil {
			app.logger.Error("Failed to close database connection", zap.Error(err))
		}
	}

	// 关闭Redis连接
	if app.redisClient != nil {
		if err := app.redisClient.Close(); err != nil {
			app.logger.Error("Failed to close Redis connection", zap.Error(err))
		}
	}

	return nil
}

// GetRouter 获取路由器
func (app *Application) GetRouter() *mux.Router {
	return app.router.GetRouter()
}

// Stop 停止应用程序
func (app *Application) Stop() error {
	if app.server != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		return app.server.Shutdown(ctx)
	}
	return nil
}
