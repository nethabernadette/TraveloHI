package entity

import (
	"time"
)


type Gender int32
const (
    Gender_UNKNOWN Gender = 0
    Gender_MALE    Gender = 1
    Gender_FEMALE  Gender = 2
)

type SecurityQuestion int32
const (
	SecurityQuestion_UNKNOWN 			SecurityQuestion = 0
	SecurityQuestion_CHILDHOOD_PET 		SecurityQuestion = 1
	SecurityQuestion_BIRTH_CITY 		SecurityQuestion = 2
	SecurityQuestion_FAVORITE_MEDIA 	SecurityQuestion = 3
	SecurityQuestion_ELEMENTARY_SCHOOL 	SecurityQuestion = 4
	SecurityQuestion_FIRST_CAR 			SecurityQuestion = 5
)

type User struct {
	ID                     uint			`gorm:"primaryKey"`
	FirstName              string
	LastName               string
	Email                  string
	HashPassword           string
	Salt                   string
	DateOfBirth            time.Time
	Gender                 Gender
	ProfilePicture         string
	SecurityQuestion       SecurityQuestion
	SecurityAnswer         string
	SubscribedToNewsletter bool
	IsBanned               bool
	IsActivated            bool
	CreatedAt              time.Time
	UpdatedAt              time.Time
}