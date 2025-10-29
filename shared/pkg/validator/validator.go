package validator

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

// Validator 验证器
type Validator struct {
	validator *validator.Validate
}

// NewValidator 创建验证器
func NewValidator() *Validator {
	v := validator.New()

	// 注册自定义验证器
	v.RegisterValidation("password", validatePassword)

	// 注册字段名标签函数
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})

	return &Validator{validator: v}
}

// Validate 验证结构体
func (v *Validator) Validate(i interface{}) error {
	return v.validator.Struct(i)
}

// ValidateVar 验证单个变量
func (v *Validator) ValidateVar(field interface{}, tag string) error {
	return v.validator.Var(field, tag)
}

// validatePassword 密码验证器
func validatePassword(fl validator.FieldLevel) bool {
	password := fl.Field().String()

	// 密码长度至少8位
	if len(password) < 8 {
		return false
	}

	// 至少包含一个字母和一个数字
	hasLetter := false
	hasDigit := false

	for _, char := range password {
		if (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') {
			hasLetter = true
		}
		if char >= '0' && char <= '9' {
			hasDigit = true
		}
	}

	return hasLetter && hasDigit
}

// ValidationError 验证错误
type ValidationError struct {
	Field   string `json:"field"`
	Tag     string `json:"tag"`
	Value   string `json:"value"`
	Message string `json:"message"`
}

// GetValidationErrors 获取验证错误详情
func (v *Validator) GetValidationErrors(err error) []ValidationError {
	var validationErrors []ValidationError

	if err != nil {
		if validationErr, ok := err.(validator.ValidationErrors); ok {
			for _, e := range validationErr {
				validationErrors = append(validationErrors, ValidationError{
					Field:   e.Field(),
					Tag:     e.Tag(),
					Value:   fmt.Sprintf("%v", e.Value()),
					Message: getErrorMessage(e),
				})
			}
		}
	}

	return validationErrors
}

// getErrorMessage 获取错误消息
func getErrorMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", fe.Field())
	case "email":
		return fmt.Sprintf("%s must be a valid email address", fe.Field())
	case "min":
		return fmt.Sprintf("%s must be at least %s characters long", fe.Field(), fe.Param())
	case "max":
		return fmt.Sprintf("%s must be at most %s characters long", fe.Field(), fe.Param())
	case "password":
		return fmt.Sprintf("%s must be at least 8 characters long and contain at least one letter and one number", fe.Field())
	default:
		return fmt.Sprintf("%s is not valid", fe.Field())
	}
}
