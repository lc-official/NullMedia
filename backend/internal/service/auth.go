package service

import (
	"errors"
	"time"

	"next-media/internal/model"
	"next-media/internal/repository"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type AuthService struct {
	userRepo  *repository.UserRepository
	jwtSecret string
	jwtExpire int
}

func NewAuthService(userRepo *repository.UserRepository, jwtSecret string, jwtExpire int) *AuthService {
	return &AuthService{
		userRepo:  userRepo,
		jwtSecret: jwtSecret,
		jwtExpire: jwtExpire,
	}
}

func (s *AuthService) Login(username, password string) (*model.LoginResponse, error) {
	user, err := s.userRepo.FindByUsername(username)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("invalid credentials")
	}

	if !s.userRepo.VerifyPassword(user, password) {
		return nil, errors.New("invalid credentials")
	}

	token, err := s.generateToken(user)
	if err != nil {
		return nil, err
	}

	return &model.LoginResponse{
		Token: token,
		User:  *user,
	}, nil
}

func (s *AuthService) generateToken(user *model.User) (string, error) {
	claims := jwt.MapClaims{
		"user_id":  user.ID.String(),
		"username": user.Username,
		"role":     user.Role,
		"exp":      time.Now().Add(time.Duration(s.jwtExpire) * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtSecret))
}

func (s *AuthService) ValidateToken(tokenString string) (*jwt.MapClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &jwt.MapClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.jwtSecret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token")
}

func (s *AuthService) GetUserIDFromClaims(claims *jwt.MapClaims) (uuid.UUID, error) {
	userIDStr, ok := (*claims)["user_id"].(string)
	if !ok {
		return uuid.Nil, errors.New("user_id not found in claims")
	}
	return uuid.Parse(userIDStr)
}

func (s *AuthService) CreateInitialAdmin(username, password string) error {
	existing, err := s.userRepo.FindByUsername(username)
	if err != nil {
		return err
	}
	if existing != nil {
		return nil
	}

	_, err = s.userRepo.Create(username, password, "admin")
	return err
}

func (s *AuthService) UpdateUser(userID uuid.UUID, req *model.UpdateUserRequest) (*model.User, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	// 更新用户信息
	user.Username = req.Username
	user.IsFirstLogin = false

	// 哈希密码
	hashedPassword, err := s.userRepo.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}
	user.Password = hashedPassword

	// 保存更新
	updatedUser, err := s.userRepo.Update(user)
	if err != nil {
		return nil, err
	}

	return updatedUser, nil
}
