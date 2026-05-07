package models

import "gorm.io/gorm"

type Gender uint
cost(
	GENDER_UNKNOWN Gender = 0
	MALE Gender = 1
	FEMALE Gender = 2
)

type User struct {
	gorm.Model
	Email    string `gorm:"unique;not null"`
	Password string `gorm:"not null"`
	FirstName string `gorm:"not null"`
	LastName  string `gorm:"not null"`
	DateOfBirth string `gorm:"not null"`
	Gender Gender `gorm:"not null"`
	ProfilePicture []byte `gorm:"type:bytea"`
	SecurityQuestion int `gorm:"not null"`
	SecurityAnswer string `gorm:"not null"`
	Age int `gorm:"not null"`

	IsSubscribed bool `gorm:"default:false"`
	IsBanned bool `gorm:"default:false"`
	IsActivated bool `gorm:"default:false"`
	WalletBalance float64 `gorm:"default:500"`
}