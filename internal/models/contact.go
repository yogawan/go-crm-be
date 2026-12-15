package models

import "gorm.io/gorm"

type Contact struct {
	gorm.Model

	CompanyID *uint  `gorm:"index"`
	FirstName string `gorm:"not null;size:100"`
	LastName  string `gorm:"size:100"`
	Email     string `gorm:"size:255;index"`
	Phone     string `gorm:"size:30"`
	JobTitle  string `gorm:"size:100"`

	Company    *Company   `gorm:"foreignKey:CompanyID"`
	Deals      []Deal     `gorm:"foreignKey:ContactID"`
	Activities []Activity `gorm:"foreignKey:ContactID"`
}
