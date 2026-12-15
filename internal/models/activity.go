package models

import (
	"time"

	"gorm.io/gorm"
)

type Activity struct {
	gorm.Model

	ContactID   *uint  `gorm:"index"`
	DealID      *uint  `gorm:"index"`
	Type        string `gorm:"size:50;not null"`
	Subject     string `gorm:"not null;size:200"`
	Description string `gorm:"type:text"`
	DueAt       *time.Time
	CompletedAt *time.Time

	Contact *Contact `gorm:"foreignKey:ContactID"`
	Deal    *Deal    `gorm:"foreignKey:DealID"`
}
