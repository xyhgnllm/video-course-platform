package database

import (
	"video-course-platform/internal/models"

	"gorm.io/gorm"
)

// SimpleMigration 简化的迁移
type SimpleMigration struct{}

// Up 执行迁移
func (m SimpleMigration) Up(db *gorm.DB) error {
	// 自动迁移所有模型
	return db.AutoMigrate(
		&models.User{},
		&models.UserTag{},
		&models.UserGroup{},
		&models.UserTagRelation{},
		&models.UserGroupRelation{},
		&models.Course{},
		&models.Lesson{},
		&models.Enrollment{},
		&models.Progress{},
		&models.Review{},
		&models.Note{},
		&models.Payment{},
	)
}

// Down 回滚迁移
func (m SimpleMigration) Down(db *gorm.DB) error {
	// 删除所有表（谨慎使用）
	return db.Migrator().DropTable(
		&models.Payment{},
		&models.Note{},
		&models.Review{},
		&models.Progress{},
		&models.Enrollment{},
		&models.Lesson{},
		&models.Course{},
		&models.UserGroupRelation{},
		&models.UserTagRelation{},
		&models.UserGroup{},
		&models.UserTag{},
		&models.User{},
	)
}

// RunMigrations 运行迁移
func RunMigrations(db *gorm.DB) error {
	migration := SimpleMigration{}
	return migration.Up(db)
}
