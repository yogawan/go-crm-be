package database

import (
	"go-crm-be/internal/models"

	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&models.Company{},
		&models.Contact{},
		&models.Deal{},
		&models.Activity{},
	)
}
