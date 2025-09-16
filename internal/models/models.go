package models

import (
	"time"

	"gorm.io/gorm"
)

// User 用户模型
type User struct {
	ID           uint           `json:"id" gorm:"primaryKey"`
	Phone        string         `json:"phone" gorm:"uniqueIndex;size:20"`
	RabbitCode   string         `json:"rabbit_code" gorm:"uniqueIndex;size:50"`
	Username     string         `json:"username" gorm:"size:100"`
	Email        string         `json:"email" gorm:"uniqueIndex;size:255"`
	PasswordHash string         `json:"-" gorm:"not null;size:255"`
	AvatarURL    string         `json:"avatar_url" gorm:"size:500"`
	Role         string         `json:"role" gorm:"default:student;size:20"`
	Status       string         `json:"status" gorm:"default:active;size:20"`
	LastLoginAt  *time.Time     `json:"last_login_at"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`

	// 关联关系
	Tags   []UserTag   `json:"tags,omitempty" gorm:"many2many:user_tag_relations;"`
	Groups []UserGroup `json:"groups,omitempty" gorm:"many2many:user_group_relations;"`
}

// Course 课程模型
type Course struct {
	ID           uint           `json:"id" gorm:"primaryKey"`
	Title        string         `json:"title" gorm:"not null;size:200"`
	Description  string         `json:"description" gorm:"type:text"`
	Price        float64        `json:"price" gorm:"default:0"`
	Category     string         `json:"category" gorm:"size:100"`
	Level        string         `json:"level" gorm:"size:50"`
	Thumbnail    string         `json:"thumbnail" gorm:"size:500"`
	InstructorID uint           `json:"instructor_id" gorm:"not null;index"`
	Status       string         `json:"status" gorm:"default:draft;size:20"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`

	// Associations
	Instructor User     `json:"instructor,omitempty" gorm:"foreignKey:InstructorID"`
	Lessons    []Lesson `json:"lessons,omitempty" gorm:"foreignKey:CourseID"`
}

// Lesson 课时模型
type Lesson struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	CourseID    uint           `json:"course_id" gorm:"not null;index"`
	Title       string         `json:"title" gorm:"not null;size:200"`
	Description string         `json:"description" gorm:"type:text"`
	VideoURL    string         `json:"video_url" gorm:"size:500"`
	Duration    int            `json:"duration" gorm:"default:0"`
	OrderIndex  int            `json:"order_index" gorm:"default:0"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`

	// Associations
	Course Course `json:"course,omitempty" gorm:"foreignKey:CourseID"`
}

// UserTag 用户标签模型
type UserTag struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	Name        string         `json:"name" gorm:"not null;uniqueIndex;size:50"`
	Description string         `json:"description" gorm:"size:200"`
	Color       string         `json:"color" gorm:"size:7;default:#007bff"`
	IsActive    bool           `json:"is_active" gorm:"default:true"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

// UserGroup 用户分组模型
type UserGroup struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	Name        string         `json:"name" gorm:"not null;uniqueIndex;size:100"`
	Description string         `json:"description" gorm:"size:500"`
	DefaultRole string         `json:"default_role" gorm:"size:20;default:registered"`
	IsActive    bool           `json:"is_active" gorm:"default:true"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`

	// 关联关系
	Users []User `json:"users,omitempty" gorm:"many2many:user_group_relations;"`
}

// UserTagRelation 用户标签关联模型
type UserTagRelation struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	UserID    uint           `json:"user_id" gorm:"not null;index"`
	TagID     uint           `json:"tag_id" gorm:"not null;index"`
	CreatedAt time.Time      `json:"created_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	// 关联关系
	User User    `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Tag  UserTag `json:"tag,omitempty" gorm:"foreignKey:TagID"`
}

// UserGroupRelation 用户分组关联模型
type UserGroupRelation struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	UserID    uint           `json:"user_id" gorm:"not null;index"`
	GroupID   uint           `json:"group_id" gorm:"not null;index"`
	JoinedAt  time.Time      `json:"joined_at"`
	CreatedAt time.Time      `json:"created_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	// 关联关系
	User  User      `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Group UserGroup `json:"group,omitempty" gorm:"foreignKey:GroupID"`
}

// Enrollment 注册模型
type Enrollment struct {
	ID         uint           `json:"id" gorm:"primaryKey"`
	UserID     uint           `json:"user_id" gorm:"not null;index"`
	CourseID   uint           `json:"course_id" gorm:"not null;index"`
	EnrolledAt time.Time      `json:"enrolled_at"`
	Status     string         `json:"status" gorm:"default:active;size:20"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"`

	// Associations
	User   User   `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Course Course `json:"course,omitempty" gorm:"foreignKey:CourseID"`
}

// Progress 进度模型
type Progress struct {
	ID             uint           `json:"id" gorm:"primaryKey"`
	UserID         uint           `json:"user_id" gorm:"not null;index"`
	LessonID       uint           `json:"lesson_id" gorm:"not null;index"`
	WatchedSeconds int            `json:"watched_seconds" gorm:"default:0"`
	Completed      bool           `json:"completed" gorm:"default:false"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `json:"-" gorm:"index"`

	// Associations
	User   User   `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Lesson Lesson `json:"lesson,omitempty" gorm:"foreignKey:LessonID"`
}

// Review 评价模型
type Review struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	UserID    uint           `json:"user_id" gorm:"not null;index"`
	CourseID  uint           `json:"course_id" gorm:"not null;index"`
	Rating    int            `json:"rating" gorm:"not null"`
	Comment   string         `json:"comment" gorm:"type:text"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	// Associations
	User   User   `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Course Course `json:"course,omitempty" gorm:"foreignKey:CourseID"`
}

// Note 笔记模型
type Note struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	UserID    uint           `json:"user_id" gorm:"not null;index"`
	LessonID  uint           `json:"lesson_id" gorm:"not null;index"`
	Content   string         `json:"content" gorm:"type:text;not null"`
	Timestamp int            `json:"timestamp" gorm:"default:0"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	// Associations
	User   User   `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Lesson Lesson `json:"lesson,omitempty" gorm:"foreignKey:LessonID"`
}

// Payment 支付模型
type Payment struct {
	ID            uint           `json:"id" gorm:"primaryKey"`
	UserID        uint           `json:"user_id" gorm:"not null;index"`
	CourseID      uint           `json:"course_id" gorm:"not null;index"`
	Amount        float64        `json:"amount" gorm:"not null"`
	PaymentMethod string         `json:"payment_method" gorm:"not null;size:50"`
	Status        string         `json:"status" gorm:"default:pending;size:20"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `json:"-" gorm:"index"`

	// Associations
	User   User   `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Course Course `json:"course,omitempty" gorm:"foreignKey:CourseID"`
}

// User methods
func (u *User) IsActive() bool {
	return u.Status == "active"
}

func (u *User) IsVIP() bool {
	return u.Role == "vip" || u.Role == "instructor"
}

func (u *User) GetDisplayName() string {
	if u.Username != "" {
		return u.Username
	}
	if u.Email != "" {
		return u.Email
	}
	return u.RabbitCode
}

func (u *User) UpdateLastLogin() {
	now := time.Now()
	u.LastLoginAt = &now
}
