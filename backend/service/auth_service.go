package service

import (
	"errors"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"university-system/dtos"
	"university-system/helpers"
	"university-system/infra"
	"university-system/models"
	"university-system/repository"
)

type AuthService struct {
	Repo *repository.Repository
	Cfg  infra.Config
}

func (s *AuthService) Login(input dtos.LoginRequest) (*dtos.AuthResponse, error) {
	user, err := s.Repo.FindUserByEmail(input.Email)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}
	if !user.Active {
		return nil, errors.New("account is inactive")
	}
	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)) != nil {
		return nil, errors.New("invalid email or password")
	}
	access, err := helpers.GenerateToken(user.ID, user.Role, s.Cfg.JWTSecret, s.Cfg.AccessTTL)
	if err != nil {
		return nil, err
	}
	refresh, err := helpers.GenerateToken(user.ID, user.Role, s.Cfg.JWTSecret, s.Cfg.RefreshTTL)
	if err != nil {
		return nil, err
	}
	user.RefreshToken = refresh
	if err := s.Repo.SaveUser(user); err != nil {
		return nil, err
	}
	return &dtos.AuthResponse{AccessToken: access, RefreshToken: refresh, User: user}, nil
}

func (s *AuthService) Register(input dtos.RegisterRequest) (*models.User, error) {
	if _, err := s.Repo.FindUserByEmail(input.Email); err == nil {
		return nil, errors.New("email already exists")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	user := &models.User{
		Email: input.Email, Password: string(hash),
		FirstName: input.FirstName, LastName: input.LastName,
		Role: input.Role, Active: true,
	}
	if err := s.Repo.CreateUser(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *AuthService) Refresh(refreshToken string) (*dtos.AuthResponse, error) {
	claims, err := helpers.ParseToken(refreshToken, s.Cfg.JWTSecret)
	if err != nil {
		return nil, errors.New("invalid refresh token")
	}
	user, err := s.Repo.FindUserByID(claims.UserID)
	if err != nil || user.RefreshToken != refreshToken || !user.Active {
		return nil, errors.New("invalid refresh token")
	}
	access, _ := helpers.GenerateToken(user.ID, user.Role, s.Cfg.JWTSecret, s.Cfg.AccessTTL)
	nextRefresh, _ := helpers.GenerateToken(user.ID, user.Role, s.Cfg.JWTSecret, s.Cfg.RefreshTTL)
	user.RefreshToken = nextRefresh
	if err := s.Repo.SaveUser(user); err != nil {
		return nil, err
	}
	return &dtos.AuthResponse{
		AccessToken: access, RefreshToken: nextRefresh, User: user}, nil
}

func (s *AuthService) Logout(userID uuid.UUID) error {
	user, err := s.Repo.FindUserByID(userID)
	if err != nil {
		return err
	}
	user.RefreshToken = ""
	return s.Repo.SaveUser(user)
}
