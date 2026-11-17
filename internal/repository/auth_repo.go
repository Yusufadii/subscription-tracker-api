package repository

import (
	"SubscriptionTracker/internal/model"

	"gorm.io/gorm"
)

type AuthRepository interface {
	CreateUser(user *model.User) error
	FindUserByEmail(email string) (*model.User, error)
	BlackListedToken(token *model.BlacklistedToken) error
	IsTokenBlackListed(tokenString string) (bool, error)
}

type authRepository struct {
	db *gorm.DB
}

func NewAuthRepository(db *gorm.DB) AuthRepository {
	return &authRepository{db: db}
}

func (r *authRepository) CreateUser(user *model.User) error {
	return r.db.Create(user).Error
}

func (r *authRepository) FindUserByEmail(email string) (*model.User, error) {
	var user model.User
	err := r.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *authRepository) BlackListedToken(token *model.BlacklistedToken) error {
	return r.db.Create(token).Error
}

func (r *authRepository) IsTokenBlackListed(tokenString string) (bool, error) {
	var count int64
	err := r.db.Model(&model.BlacklistedToken{}).Where("token = ?", tokenString).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
