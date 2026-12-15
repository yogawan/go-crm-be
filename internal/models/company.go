package models

import "gorm.io/gorm"

type Company struct {
	gorm.Model

	Name     string `gorm:"not null;size:150"`
	Industry string `gorm:"size:100"`
	Website  string `gorm:"size:255"`
	Phone    string `gorm:"size:30"`
	Email    string `gorm:"size:255"`
	Address  string `gorm:"type:text"`

	Contacts []Contact `gorm:"foreignKey:CompanyID"`
	Deals    []Deal    `gorm:"foreignKey:CompanyID"`
}
