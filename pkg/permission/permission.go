package permission

import (
	"fmt"

	"video-course-platform/internal/models"

	"gorm.io/gorm"
)

// PermissionChecker 权限检查器
type PermissionChecker struct {
	db *gorm.DB
}

// NewPermissionChecker 创建权限检查器
func NewPermissionChecker(db *gorm.DB) *PermissionChecker {
	return &PermissionChecker{db: db}
}

// UserRole 用户角色枚举
type UserRole string

const (
	RoleGuest        UserRole = "guest"
	RoleRegistered   UserRole = "registered"
	RoleVIP          UserRole = "vip"
	RolePrivateTutor UserRole = "private_tutor"
	RoleInstructor   UserRole = "instructor"
	RoleAdmin        UserRole = "admin"
)

// RoleHierarchy 角色层级映射
var RoleHierarchy = map[UserRole]int{
	RoleGuest:        0,
	RoleRegistered:   1,
	RoleVIP:          2,
	RolePrivateTutor: 3,
	RoleInstructor:   4,
	RoleAdmin:        5,
}

// HasRole 检查用户是否具有指定角色或更高级别
func (p *PermissionChecker) HasRole(userRole UserRole, requiredRole UserRole) bool {
	userLevel, userExists := RoleHierarchy[userRole]
	requiredLevel, requiredExists := RoleHierarchy[requiredRole]

	if !userExists || !requiredExists {
		return false
	}

	return userLevel >= requiredLevel
}

// CanAccessCourse 检查用户是否可以访问课程
func (p *PermissionChecker) CanAccessCourse(userID uint, courseID uint) (bool, error) {
	// 获取用户信息
	var user models.User
	if err := p.db.First(&user, userID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			// 游客用户
			return p.checkGuestCourseAccess(courseID)
		}
		return false, fmt.Errorf("failed to get user: %w", err)
	}

	// 获取课程信息
	var course models.Course
	if err := p.db.First(&course, courseID).Error; err != nil {
		return false, fmt.Errorf("failed to get course: %w", err)
	}

	// 管理员和讲师可以访问所有课程
	if user.Role == string(RoleAdmin) || user.Role == string(RoleInstructor) {
		return true, nil
	}

	// 检查课程的基本权限要求
	if course.Status != "published" {
		return false, nil
	}

	// 检查免费课程
	// 注意：这里假设Course模型有IsFree字段，如果没有可以根据Price判断
	// if course.IsFree {
	// 	return true, nil
	// }

	// 检查用户角色是否满足课程要求
	userRole := UserRole(user.Role)

	// 根据课程类型和用户角色判断权限
	switch userRole {
	case RoleRegistered:
		// 注册用户可以访问免费课程和基础课程
		return true, nil
	case RoleVIP:
		// VIP用户可以访问普通课程
		return true, nil
	case RolePrivateTutor:
		// 私教用户可以访问所有课程
		return true, nil
	default:
		return false, nil
	}
}

// checkGuestCourseAccess 检查游客对课程的访问权限
func (p *PermissionChecker) checkGuestCourseAccess(courseID uint) (bool, error) {
	var course models.Course
	if err := p.db.First(&course, courseID).Error; err != nil {
		return false, fmt.Errorf("failed to get course: %w", err)
	}

	// 游客只能访问已发布的课程进行试看
	return course.Status == "published", nil
}

// CanAccessLesson 检查用户是否可以访问课时
func (p *PermissionChecker) CanAccessLesson(userID uint, lessonID uint) (bool, int, error) {
	// 获取课时信息
	var lesson models.Lesson
	if err := p.db.Preload("Course").First(&lesson, lessonID).Error; err != nil {
		return false, 0, fmt.Errorf("failed to get lesson: %w", err)
	}

	// 检查课程访问权限
	canAccess, err := p.CanAccessCourse(userID, lesson.CourseID)
	if err != nil {
		return false, 0, err
	}

	if !canAccess {
		return false, 0, nil
	}

	// 获取用户信息
	var user models.User
	if err := p.db.First(&user, userID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			// 游客用户，只能试看
			return true, 180, nil // 3分钟试看
		}
		return false, 0, fmt.Errorf("failed to get user: %w", err)
	}

	userRole := UserRole(user.Role)

	// 根据用户角色返回不同的观看权限
	switch userRole {
	case RoleGuest:
		return true, 180, nil // 3分钟试看
	case RoleRegistered:
		// 注册用户可以完整观看免费课程，其他课程试看
		// 这里需要根据课程类型判断
		return true, 300, nil // 5分钟试看
	case RoleVIP, RolePrivateTutor, RoleInstructor, RoleAdmin:
		return true, -1, nil // 完整观看，-1表示无限制
	default:
		return false, 0, nil
	}
}

// CanUseAIAssistant 检查用户是否可以使用AI助手
func (p *PermissionChecker) CanUseAIAssistant(userID uint) (bool, error) {
	var user models.User
	if err := p.db.First(&user, userID).Error; err != nil {
		return false, fmt.Errorf("failed to get user: %w", err)
	}

	userRole := UserRole(user.Role)

	// 只有VIP及以上用户可以使用AI助手
	return p.HasRole(userRole, RoleVIP), nil
}

// CanManageContent 检查用户是否可以管理内容
func (p *PermissionChecker) CanManageContent(userID uint) (bool, error) {
	var user models.User
	if err := p.db.First(&user, userID).Error; err != nil {
		return false, fmt.Errorf("failed to get user: %w", err)
	}

	userRole := UserRole(user.Role)

	// 只有讲师及以上用户可以管理内容
	return p.HasRole(userRole, RoleInstructor), nil
}

// CanAccessAdmin 检查用户是否可以访问管理后台
func (p *PermissionChecker) CanAccessAdmin(userID uint) (bool, error) {
	var user models.User
	if err := p.db.First(&user, userID).Error; err != nil {
		return false, fmt.Errorf("failed to get user: %w", err)
	}

	userRole := UserRole(user.Role)

	// 只有管理员可以访问管理后台
	return p.HasRole(userRole, RoleAdmin), nil
}

// CheckTimeBasedPermission 检查基于时间的权限
func (p *PermissionChecker) CheckTimeBasedPermission(userID uint, resourceType string, resourceID uint) (bool, error) {
	// 这里可以实现时间限制权限的逻辑
	// 例如：限时免费、会员到期等

	// 暂时返回true，后续可以扩展
	return true, nil
}

// GetUserPermissionLevel 获取用户权限级别
func (p *PermissionChecker) GetUserPermissionLevel(userID uint) (int, error) {
	var user models.User
	if err := p.db.First(&user, userID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return RoleHierarchy[RoleGuest], nil
		}
		return 0, fmt.Errorf("failed to get user: %w", err)
	}

	userRole := UserRole(user.Role)
	level, exists := RoleHierarchy[userRole]
	if !exists {
		return 0, nil
	}

	return level, nil
}
