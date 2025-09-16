package utils

import (
	"fmt"
	"reflect"
	"strings"
)

// ValidateStruct 简单的结构体验证
func ValidateStruct(s interface{}) error {
	v := reflect.ValueOf(s)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	if v.Kind() != reflect.Struct {
		return fmt.Errorf("expected struct, got %s", v.Kind())
	}

	t := v.Type()
	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		fieldType := t.Field(i)

		// 获取validate标签
		validateTag := fieldType.Tag.Get("validate")
		if validateTag == "" {
			continue
		}

		// 解析验证规则
		rules := strings.Split(validateTag, ",")
		for _, rule := range rules {
			rule = strings.TrimSpace(rule)

			if rule == "required" {
				if isEmptyValue(field) {
					return fmt.Errorf("field %s is required", fieldType.Name)
				}
			}

			if strings.HasPrefix(rule, "min=") {
				// 简单的最小值验证
				continue
			}

			if strings.HasPrefix(rule, "max=") {
				// 简单的最大值验证
				if field.Kind() == reflect.String {
					maxLen := 200 // 默认最大长度
					if field.Len() > maxLen {
						return fmt.Errorf("field %s exceeds maximum length", fieldType.Name)
					}
				}
			}

			if rule == "email" {
				if field.Kind() == reflect.String {
					email := field.String()
					if !strings.Contains(email, "@") {
						return fmt.Errorf("field %s must be a valid email", fieldType.Name)
					}
				}
			}
		}
	}

	return nil
}

// isEmptyValue 检查值是否为空
func isEmptyValue(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.String:
		return v.Len() == 0
	case reflect.Bool:
		return !v.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return v.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return v.Float() == 0
	case reflect.Interface, reflect.Ptr:
		return v.IsNil()
	}
	return false
}

// IsValidEmail 验证邮箱格式
func IsValidEmail(email string) bool {
	return strings.Contains(email, "@") && strings.Contains(email, ".")
}

// IsValidPassword 验证密码强度
func IsValidPassword(password string) bool {
	// 至少8位，包含字母和数字
	if len(password) < 8 {
		return false
	}

	hasLetter := false
	hasNumber := false

	for _, char := range password {
		if char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' {
			hasLetter = true
		}
		if char >= '0' && char <= '9' {
			hasNumber = true
		}
	}

	return hasLetter && hasNumber
}

// SanitizeString 清理字符串
func SanitizeString(s string) string {
	return strings.TrimSpace(s)
}
