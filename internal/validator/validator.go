package validator

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"
)

// CustomValidator 自定义验证器
type CustomValidator struct {
	validator *validator.Validate
}

// NewCustomValidator 创建自定义验证器实例
func NewCustomValidator() *CustomValidator {
	v := validator.New()

	// 注册自定义验证规则
	v.RegisterValidation("red_rabbit_code", validateRedRabbitCode)
	v.RegisterValidation("course_status", validateCourseStatus)
	v.RegisterValidation("permission_type", validatePermissionType)
	v.RegisterValidation("user_role", validateUserRole)
	v.RegisterValidation("video_format", validateVideoFormat)
	v.RegisterValidation("file_extension", validateFileExtension)

	return &CustomValidator{validator: v}
}

// Validate 验证结构体
func (cv *CustomValidator) Validate(i interface{}) error {
	if err := cv.validator.Struct(i); err != nil {
		return cv.formatValidationError(err)
	}
	return nil
}

// ValidateVar 验证单个变量
func (cv *CustomValidator) ValidateVar(field interface{}, tag string) error {
	if err := cv.validator.Var(field, tag); err != nil {
		return cv.formatValidationError(err)
	}
	return nil
}

// formatValidationError 格式化验证错误
func (cv *CustomValidator) formatValidationError(err error) error {
	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		var messages []string
		for _, e := range validationErrors {
			message := cv.getErrorMessage(e)
			messages = append(messages, message)
		}
		return fmt.Errorf("validation failed: %s", strings.Join(messages, "; "))
	}
	return err
}

// getErrorMessage 获取错误消息
func (cv *CustomValidator) getErrorMessage(e validator.FieldError) string {
	field := e.Field()
	tag := e.Tag()

	switch tag {
	case "required":
		return fmt.Sprintf("%s is required", field)
	case "email":
		return fmt.Sprintf("%s must be a valid email address", field)
	case "min":
		return fmt.Sprintf("%s must be at least %s characters long", field, e.Param())
	case "max":
		return fmt.Sprintf("%s must be at most %s characters long", field, e.Param())
	case "red_rabbit_code":
		return fmt.Sprintf("%s must be a valid red rabbit code", field)
	case "course_status":
		return fmt.Sprintf("%s must be a valid course status (draft, published, archived)", field)
	case "permission_type":
		return fmt.Sprintf("%s must be a valid permission type", field)
	case "user_role":
		return fmt.Sprintf("%s must be a valid user role", field)
	case "video_format":
		return fmt.Sprintf("%s must be a valid video format", field)
	case "file_extension":
		return fmt.Sprintf("%s must have a valid file extension", field)
	default:
		return fmt.Sprintf("%s is invalid", field)
	}
}

// 自定义验证规则

// validateRedRabbitCode 验证红兔码格式
func validateRedRabbitCode(fl validator.FieldLevel) bool {
	code := fl.Field().String()
	if code == "" {
		return true // 允许空值，required规则会处理
	}

	// 红兔码格式：字母数字组合，6-20位
	matched, _ := regexp.MatchString(`^[a-zA-Z0-9]{6,20}$`, code)
	return matched
}

// validateCourseStatus 验证课程状态
func validateCourseStatus(fl validator.FieldLevel) bool {
	status := fl.Field().String()
	validStatuses := []string{"draft", "published", "archived"}

	for _, validStatus := range validStatuses {
		if status == validStatus {
			return true
		}
	}
	return false
}

// validatePermissionType 验证权限类型
func validatePermissionType(fl validator.FieldLevel) bool {
	permType := fl.Field().String()
	validTypes := []string{"read", "write", "admin", "full"}

	for _, validType := range validTypes {
		if permType == validType {
			return true
		}
	}
	return false
}

// validateUserRole 验证用户角色
func validateUserRole(fl validator.FieldLevel) bool {
	role := fl.Field().String()
	validRoles := []string{"student", "teacher", "admin", "super_admin"}

	for _, validRole := range validRoles {
		if role == validRole {
			return true
		}
	}
	return false
}

// validateVideoFormat 验证视频格式
func validateVideoFormat(fl validator.FieldLevel) bool {
	format := fl.Field().String()
	validFormats := []string{"mp4", "avi", "mov", "wmv", "flv", "webm", "mkv"}

	for _, validFormat := range validFormats {
		if strings.ToLower(format) == validFormat {
			return true
		}
	}
	return false
}

// validateFileExtension 验证文件扩展名
func validateFileExtension(fl validator.FieldLevel) bool {
	filename := fl.Field().String()
	if filename == "" {
		return true
	}

	// 检查是否有扩展名
	parts := strings.Split(filename, ".")
	if len(parts) < 2 {
		return false
	}

	extension := strings.ToLower(parts[len(parts)-1])
	validExtensions := []string{
		"jpg", "jpeg", "png", "gif", "bmp", "webp", // 图片
		"mp4", "avi", "mov", "wmv", "flv", "webm", "mkv", // 视频
		"mp3", "wav", "flac", "aac", "ogg", // 音频
		"pdf", "doc", "docx", "xls", "xlsx", "ppt", "pptx", "txt", // 文档
		"zip", "rar", "7z", "tar", "gz", // 压缩文件
	}

	for _, validExt := range validExtensions {
		if extension == validExt {
			return true
		}
	}
	return false
}

// ValidationError 验证错误结构
type ValidationError struct {
	Field   string      `json:"field"`
	Message string      `json:"message"`
	Value   interface{} `json:"value,omitempty"`
}

// GetValidationErrors 获取详细的验证错误信息
func (cv *CustomValidator) GetValidationErrors(err error) []ValidationError {
	var errors []ValidationError

	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		for _, e := range validationErrors {
			errors = append(errors, ValidationError{
				Field:   e.Field(),
				Message: cv.getErrorMessage(e),
				Value:   e.Value(),
			})
		}
	}

	return errors
}

// ValidateStruct 验证结构体并返回详细错误
func (cv *CustomValidator) ValidateStruct(s interface{}) []ValidationError {
	err := cv.validator.Struct(s)
	if err != nil {
		return cv.GetValidationErrors(err)
	}
	return nil
}

// RegisterCustomValidation 注册自定义验证规则
func (cv *CustomValidator) RegisterCustomValidation(tag string, fn validator.Func) error {
	return cv.validator.RegisterValidation(tag, fn)
}

// RegisterStructValidation 注册结构体级别的验证
func (cv *CustomValidator) RegisterStructValidation(fn validator.StructLevelFunc, types ...interface{}) {
	cv.validator.RegisterStructValidation(fn, types...)
}

// GetValidator 获取底层的validator实例
func (cv *CustomValidator) GetValidator() *validator.Validate {
	return cv.validator
}

// 全局验证器实例
var globalValidator *CustomValidator

// GetGlobalValidator 获取全局验证器实例
func GetGlobalValidator() *CustomValidator {
	if globalValidator == nil {
		globalValidator = NewCustomValidator()
	}
	return globalValidator
}

// Validate 全局验证函数
func Validate(i interface{}) error {
	return GetGlobalValidator().Validate(i)
}

// ValidateVar 全局变量验证函数
func ValidateVar(field interface{}, tag string) error {
	return GetGlobalValidator().ValidateVar(field, tag)
}

// ValidateStruct 全局结构体验证函数
func ValidateStruct(s interface{}) []ValidationError {
	return GetGlobalValidator().ValidateStruct(s)
}

