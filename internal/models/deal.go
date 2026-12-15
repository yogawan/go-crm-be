package models

import (
	"time"

	"gorm.io/gorm"
)

type Deal struct {
	gorm.Model

	CompanyID         uint    `gorm:"not null;index"`
	ContactID         *uint   `gorm:"index"`
	Title             string  `gorm:"not null;size:200"`
	Value             float64 `gorm:"type:decimal(15,2);not null;default:0"`
	Currency          string  `gorm:"size:3;not null;default:IDR"`
	Stage             string  `gorm:"size:50;not null;default:NEW"`
	ExpectedCloseDate *time.Time

	Company    Company    `gorm:"foreignKey:CompanyID"`
	Contact    *Contact   `gorm:"foreignKey:ContactID"`
	Activities []Activity `gorm:"foreignKey:DealID"`
}
