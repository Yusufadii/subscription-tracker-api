package model

import "time"

type Category struct {
	ID     uint   `gorm:"primaryKey" json:"id"`
	UserID uint   `gorm:"column:user_id;not null" json:"user_id"`
	Name   string `gorm:"column:name;type:varchar(50);not null" json:"name"`
}

type UserSummary struct {
	ID 	  uint `json:"-"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (UserSummary) TableName() string{
	return "users"
}

type Transaction struct {
	ID              uint         `gorm:"primaryKey" json:"id"`
	UserID          uint         `gorm:"column:user_id;not null" json:"user_id"`
	User			*UserSummary `gorm:"foreignKey:UserID" json:"user,omitempty"`
	CategoryID      uint         `gorm:"column:category_id;not null" json:"category_id"`
	Category        *Category    `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Title           string       `gorm:"column:title;type:varchar(150);not null" json:"title"`
	Amount          float64      `gorm:"column:amount;type:numeric(12,2);not null" json:"amount"`
	Type            string       `gorm:"column:type;type:varchar(20);not null" json:"type"`
	TransactionDate time.Time    `gorm:"column:transaction_date;type:date;not null" json:"transaction_date"`
	CreatedAt       time.Time    `gorm:"column:created_at" json:"created_at"`
}

type TransactionSummary struct {
	TotalIncome  float64 `json:"total_income"`
	TotalExpense float64 `json:"total_expense"`
	Balance      float64 `json:"balance"`
}