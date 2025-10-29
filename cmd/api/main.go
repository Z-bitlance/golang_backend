package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"golang_backend/cmd/api/app"
	"golang_backend/shared/config"

	"github.com/spf13/cobra"
)

func main() {
	var rootCmd = &cobra.Command{
		Use:   "golang_backend [environment]",
		Short: "Go Backend Application",
		Long:  "A Go backend application with different environment configurations",
		Args:  cobra.MaximumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			// 获取环境参数
			var env config.Environment
			if len(args) > 0 {
				env = config.Environment(strings.ToLower(args[0]))
			} else {
				env = config.Development
			}

			// 验证环境参数
			if !isValidEnvironment(env) {
				fmt.Printf("❌ Invalid environment: %s\n", env)
				fmt.Println("Available environments: development, testing, staging, production")
				os.Exit(1)
			}

			// 启动应用程序
			if err := startApplication(env); err != nil {
				log.Fatalf("Failed to start application: %v", err)
			}
		},
	}

	// 添加环境选项
	rootCmd.Flags().StringP("env", "e", "development", "Environment to run (development, testing, staging, production)")

	// 添加帮助信息
	rootCmd.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		fmt.Println("🚀 Go Backend Application")
		fmt.Println(strings.Repeat("=", 50))
		fmt.Println("Usage:")
		fmt.Println("  go run cmd/api/main.go [environment]")
		fmt.Println("")
		fmt.Println("Available environments:")
		fmt.Println("  development (dev)  - Development environment")
		fmt.Println("  testing (test)     - Testing environment")
		fmt.Println("  staging (stage)    - Staging environment")
		fmt.Println("  production (prod)  - Production environment")
		fmt.Println("")
		fmt.Println("Examples:")
		fmt.Println("  go run cmd/api/main.go dev")
		fmt.Println("  go run cmd/api/main.go testing")
		fmt.Println("  go run cmd/api/main.go production")
		fmt.Println(strings.Repeat("=", 50))
	})

	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}

// isValidEnvironment 验证环境参数
func isValidEnvironment(env config.Environment) bool {
	switch env {
	case config.Development, config.Testing, config.Staging, config.Production:
		return true
	default:
		return false
	}
}

// startApplication 启动应用程序
func startApplication(env config.Environment) error {
	fmt.Printf("🚀 Starting Go Backend Application in %s environment...\n", env)
	fmt.Println(strings.Repeat("=", 50))

	// 创建环境配置
	envConfig := config.NewEnvironmentConfig()

	// 加载环境配置
	cfg, err := envConfig.LoadEnvironment(env)
	if err != nil {
		return fmt.Errorf("failed to load environment config: %w", err)
	}

	// 打印环境信息
	envConfig.PrintEnvironmentInfo()

	// 创建应用程序
	application := app.NewApplication(cfg)

	// 初始化应用程序
	if err := application.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize application: %w", err)
	}

	// 启动应用程序
	return application.Start()
}
