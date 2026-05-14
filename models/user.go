package models

import "time"

type Profile struct {
	ID            uint      `json:"id" gorm:"primaryKey"`
	FirstName     string    `json:"firstName"`
	LastName      string    `json:"lastName"`
	Email         string    `json:"email"`
	Phone         string    `json:"phone"`
	BirthDay      string    `json:"birthDay"`
	Occupation    string    `json:"occupation"`
	Gender        string    `json:"gender"`
	Profile      string    `json:"profile" gorm:"type:longtext"`
	CreatedAt     time.Time `json:"createdAt"`
}