package service

import (
	"SubscriptionTracker/internal/model"
	"SubscriptionTracker/internal/repository"
	"errors"
	"os"
	"time"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Register(name, email, password string) (*model.User, error)
	Login(email, password string) (string, *model.User ,error)
	Logout(tokenString string) error
}

type authService struct {
	repo repository.AuthRepository
}

func NewAuthService(repo repository.AuthRepository) AuthService {
	return &authService{repo: repo}
}

func (s *authService) Register(name, email, password string) (*model.User, error){
	existingUser, _ := s.repo.FindUserByEmail(email)
	if existingUser != nil {
		return nil, errors.New("email sudah terdaftar")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("gagal mengenkripsi password")
	}

	user := &model.User{
		Name : name,
		Email: email,
		Password: string(hashedPassword),
	}

	if err := s.repo.CreateUser(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *authService) Login(email, password string) (string, *model.User ,error){
	user, err := s.repo.FindUserByEmail(email)
	if err != nil {
		return "", nil, errors.New("email atau password salah")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", nil, errors.New("email atau password salah")
	}

	claims := jwt.MapClaims{
		"user_id": user.ID,
		"email": user.Email,
		"exp": time.Now().Add(24 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return "", nil, errors.New("JWT_SECRET belum diatur di .env")
	}

	signedToken, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", nil, errors.New("gagal membuat token")
	}

	return signedToken, user , nil
}

func (s *authService) Logout(tokenString string) error {
	blacklisted, err := s.repo.IsTokenBlackListed(tokenString)
	if err != nil {
		return err
	}
	if blacklisted {
		return errors.New("token sudah tidak berlaku")
	}

	secret := os.Getenv("JWT_SECRET")
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("metode signing token tidak valid")
		}
		return []byte(secret), nil
	})
	if err != nil || !token.Valid {
		return errors.New("token tidak valid")
	}

	expiredAt := time.Now().Add(24 * time.Hour)
	if claims, ok := token.Claims.(jwt.MapClaims); ok {
		if expFloat, ok := claims["exp"].(float64); ok {
			expiredAt = time.Unix(int64(expFloat), 0)
		}
	}

	blacklistedToken := &model.BlacklistedToken{
		Token:     tokenString,
		ExpiredAt: expiredAt,
	}

	return s.repo.BlackListedToken(blacklistedToken)
}