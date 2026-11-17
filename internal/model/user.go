package model

import "time"

type User struct {
	ID uint `gorm:"primaryKey" json:"id"`
	Name string `gorm:"column:name;type:varchar(100);not null" json:"name"`
	Email string `gorm:"column:email;type:varchar(150);uniqueIndex;not null" json:"email"`
	Password string `gorm:"column:password_hash;type:text;not null" json:"-"`
	CreatedAt time.Time `gorm:"column:created_at" json:"created_at"`
}

type BlacklistedToken struct {
	ID uint `gorm:"primaryKey" json:"id"`
	Token string `gorm:"column:token;type:text;uniqueIndex;not null" json:"token"`
	ExpiredAt time.Time `gorm:"column:expired_at;not null" json:"expired_at"`
}