package database

import (
	"log"
	"time"

	"video-course-platform/internal/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// RunAllSeeders 运行所有种子数据
func RunAllSeeders(db *gorm.DB) error {
	log.Println("Running user seeders...")
	if err := SeedUsers(db); err != nil {
		return err
	}

	log.Println("Running user tag seeders...")
	if err := SeedUserTags(db); err != nil {
		return err
	}

	log.Println("Running user group seeders...")
	if err := SeedUserGroups(db); err != nil {
		return err
	}

	log.Println("Running course seeders...")
	if err := SeedCourses(db); err != nil {
		return err
	}

	log.Println("All seeders completed successfully!")
	return nil
}

// SeedUsers 创建测试用户
func SeedUsers(db *gorm.DB) error {
	// 检查是否已有用户数据
	var count int64
	db.Model(&models.User{}).Count(&count)
	if count > 0 {
		log.Println("Users already exist, skipping user seeding")
		return nil
	}

	// 创建管理员用户
	adminPassword, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	admin := &models.User{
		Phone:        "13800000001",
		RabbitCode:   "admin_001",
		Username:     "管理员",
		Email:        "admin@example.com",
		PasswordHash: string(adminPassword),
		Role:         "admin",
		Status:       "active",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	// 创建讲师用户
	instructorPassword, _ := bcrypt.GenerateFromPassword([]byte("instructor123"), bcrypt.DefaultCost)
	instructor := &models.User{
		Phone:        "13800000002",
		RabbitCode:   "instructor_001",
		Username:     "讲师用户",
		Email:        "instructor@example.com",
		PasswordHash: string(instructorPassword),
		Role:         "instructor",
		Status:       "active",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	// 创建VIP用户
	vipPassword, _ := bcrypt.GenerateFromPassword([]byte("vip123"), bcrypt.DefaultCost)
	vip := &models.User{
		Phone:        "13800000003",
		RabbitCode:   "vip_001",
		Username:     "VIP用户",
		Email:        "vip@example.com",
		PasswordHash: string(vipPassword),
		Role:         "vip",
		Status:       "active",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	// 创建普通注册用户
	userPassword, _ := bcrypt.GenerateFromPassword([]byte("user123"), bcrypt.DefaultCost)
	user := &models.User{
		Phone:        "13800000004",
		RabbitCode:   "user_001",
		Username:     "普通用户",
		Email:        "user@example.com",
		PasswordHash: string(userPassword),
		Role:         "registered",
		Status:       "active",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	users := []*models.User{admin, instructor, vip, user}

	for _, u := range users {
		if err := db.Create(u).Error; err != nil {
			return err
		}
		log.Printf("Created user: %s (%s)", u.Username, u.Role)
	}

	return nil
}

// SeedUserTags 创建测试用户标签
func SeedUserTags(db *gorm.DB) error {
	// 检查是否已有标签数据
	var count int64
	db.Model(&models.UserTag{}).Count(&count)
	if count > 0 {
		log.Println("User tags already exist, skipping tag seeding")
		return nil
	}

	tags := []*models.UserTag{
		{
			Name:        "新用户",
			Description: "新注册的用户",
			Color:       "#28a745",
			IsActive:    true,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			Name:        "活跃用户",
			Description: "经常使用平台的用户",
			Color:       "#007bff",
			IsActive:    true,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			Name:        "高价值用户",
			Description: "付费用户或高消费用户",
			Color:       "#ffc107",
			IsActive:    true,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			Name:        "测试用户",
			Description: "用于测试的用户账号",
			Color:       "#6c757d",
			IsActive:    true,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
	}

	for _, tag := range tags {
		if err := db.Create(tag).Error; err != nil {
			return err
		}
		log.Printf("Created user tag: %s", tag.Name)
	}

	return nil
}

// SeedUserGroups 创建测试用户分组
func SeedUserGroups(db *gorm.DB) error {
	// 检查是否已有分组数据
	var count int64
	db.Model(&models.UserGroup{}).Count(&count)
	if count > 0 {
		log.Println("User groups already exist, skipping group seeding")
		return nil
	}

	groups := []*models.UserGroup{
		{
			Name:        "VIP会员组",
			Description: "VIP会员用户组",
			DefaultRole: "vip",
			IsActive:    true,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			Name:        "讲师组",
			Description: "平台讲师用户组",
			DefaultRole: "instructor",
			IsActive:    true,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			Name:        "测试组",
			Description: "用于测试的用户组",
			DefaultRole: "registered",
			IsActive:    true,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
	}

	for _, group := range groups {
		if err := db.Create(group).Error; err != nil {
			return err
		}
		log.Printf("Created user group: %s", group.Name)
	}

	return nil
}

// SeedCourses 创建测试课程
func SeedCourses(db *gorm.DB) error {
	// 检查是否已有课程数据
	var count int64
	db.Model(&models.Course{}).Count(&count)
	if count > 0 {
		log.Println("Courses already exist, skipping course seeding")
		return nil
	}

	// 获取讲师用户ID
	var instructor models.User
	if err := db.Where("role = ?", "instructor").First(&instructor).Error; err != nil {
		log.Println("No instructor found, skipping course seeding")
		return nil
	}

	courses := []*models.Course{
		{
			Title:        "Go语言入门教程",
			Description:  "从零开始学习Go语言编程",
			Price:        99.00,
			Category:     "编程语言",
			Level:        "初级",
			Thumbnail:    "https://example.com/go-course.jpg",
			InstructorID: instructor.ID,
			Status:       "published",
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		},
		{
			Title:        "Vue.js前端开发",
			Description:  "现代前端框架Vue.js完整教程",
			Price:        199.00,
			Category:     "前端开发",
			Level:        "中级",
			Thumbnail:    "https://example.com/vue-course.jpg",
			InstructorID: instructor.ID,
			Status:       "published",
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		},
		{
			Title:        "免费体验课程",
			Description:  "平台功能体验课程",
			Price:        0.00,
			Category:     "体验课程",
			Level:        "入门",
			Thumbnail:    "https://example.com/free-course.jpg",
			InstructorID: instructor.ID,
			Status:       "published",
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		},
	}

	for _, course := range courses {
		if err := db.Create(course).Error; err != nil {
			return err
		}
		log.Printf("Created course: %s", course.Title)

		// 为每个课程创建几个课时
		lessons := []*models.Lesson{
			{
				CourseID:    course.ID,
				Title:       course.Title + " - 第1课",
				Description: "课程介绍和基础概念",
				VideoURL:    "https://example.com/lesson1.mp4",
				Duration:    1800, // 30分钟
				OrderIndex:  1,
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
			},
			{
				CourseID:    course.ID,
				Title:       course.Title + " - 第2课",
				Description: "深入学习核心知识点",
				VideoURL:    "https://example.com/lesson2.mp4",
				Duration:    2400, // 40分钟
				OrderIndex:  2,
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
			},
		}

		for _, lesson := range lessons {
			if err := db.Create(lesson).Error; err != nil {
				return err
			}
			log.Printf("Created lesson: %s", lesson.Title)
		}
	}

	return nil
}
