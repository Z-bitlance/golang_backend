package docs

// @title           Go Backend API
// @version         1.0
// @description     这是一个基于Go语言的分层架构后端应用，提供用户管理和JWT认证功能
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost:8081
// @BasePath  /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

// @tag.name auth
// @tag.description 认证相关接口

// @tag.name users
// @tag.description 用户管理接口

// @tag.name health
// @tag.description 健康检查接口

func main() {
	// 这个文件仅用于Swagger文档生成
	// 实际的main函数在 cmd/api/main.go
}
