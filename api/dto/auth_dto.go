package dto

// AuthDTO 认证相关DTO
type AuthDTO struct{}

// LoginRequestDTO 登录请求DTO
type LoginRequestDTO struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}

// RegisterRequestDTO 注册请求DTO
type RegisterRequestDTO struct {
	Username  string `json:"username" validate:"required,min=3,max=50"`
	Email     string `json:"email" validate:"required,email"`
	Password  string `json:"password" validate:"required,password"`
	FirstName string `json:"first_name" validate:"max=50"`
	LastName  string `json:"last_name" validate:"max=50"`
}

// RefreshTokenRequestDTO 刷新令牌请求DTO
type RefreshTokenRequestDTO struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

// AuthResponseDTO 认证响应DTO
type AuthResponseDTO struct {
	User         UserDTO `json:"user"`
	AccessToken  string  `json:"access_token"`
	RefreshToken string  `json:"refresh_token"`
	ExpiresIn    int64   `json:"expires_in"`
}

// LogoutRequestDTO 登出请求DTO
type LogoutRequestDTO struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}
