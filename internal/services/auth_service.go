package services

import (
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/fede-quinteros/learning-go-shop/internal/config"
	"github.com/fede-quinteros/learning-go-shop/internal/dto"
	"github.com/fede-quinteros/learning-go-shop/internal/events"
	"github.com/fede-quinteros/learning-go-shop/internal/models"
	"github.com/fede-quinteros/learning-go-shop/internal/notifications"
	"github.com/fede-quinteros/learning-go-shop/internal/repositories"
	"github.com/fede-quinteros/learning-go-shop/internal/utils"
)

type AuthService struct {
	userRepo       repositories.UserRepositoryInterface
	cartRepo       repositories.CartRepositoryInterface
	cfg            *config.Config
	eventPublisher events.Publisher
}

func NewAuthService(userRepo repositories.UserRepositoryInterface,
	cartRepo repositories.CartRepositoryInterface,
	cfg *config.Config,
	eventPublisher events.Publisher) *AuthService {
	return &AuthService{
		userRepo:       userRepo,
		cartRepo:       cartRepo,
		cfg:            cfg,
		eventPublisher: eventPublisher,
	}
}

func (s *AuthService) Register(req *dto.RegisterRequest) (*dto.AuthResponse, error) {
	// Check if user exists
	if _, err := s.userRepo.GetByEmail(req.Email); err == nil {
		return nil, errors.New("user already exists")
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	// Create user
	user := models.User{
		Email:     req.Email,
		Password:  hashedPassword,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Phone:     req.Phone,
		Role:      models.UserRoleCustomer,
	}

	if err := s.userRepo.Create(&user); err != nil {
		return nil, err
	}

	// Create a cart
	cart := models.Cart{
		UserID: user.ID,
	}
	if err := s.cartRepo.Create(&cart); err != nil {
		fmt.Println("Error creating cart:", err)
	}

	return s.generateAuthResponse(&user)
}

func (s *AuthService) Login(req *dto.LoginRequest) (*dto.AuthResponse, error) {
	user, err := s.userRepo.GetByEmailAndActive(req.Email, true)
	if err != nil {
		return nil, errors.New("user not found")
	}

	if !utils.CheckPassword(req.Password, user.Password) {
		return nil, errors.New("invalid password")
	}

	return s.generateAuthResponse(user)
}

func (s *AuthService) RefreshToken(req *dto.RefreshTokenRequest) (*dto.AuthResponse, error) {
	claims, err := utils.ValidateToken(req.RefreshToken, s.cfg.JWT.Secret)
	if err != nil {
		return nil, errors.New("invalid refresh token")
	}

	refreshToken, err := s.userRepo.GetRefreshToken(req.RefreshToken)
	if err != nil {
		return nil, errors.New("refresh token not found or expired")
	}

	user, err := s.userRepo.GetByID(claims.UserID)
	if err != nil {
		return nil, errors.New("user not found")
	}

	if err := s.userRepo.DeleteRefreshTokenByID(refreshToken.ID); err != nil { // Invalidate the old refresh token
		log.Printf("Failed to invalidate refresh token: %v", err)
	}

	return s.generateAuthResponse(user)
}

func (s *AuthService) Logout(refreshToken string) error {
	return s.userRepo.DeleteRefreshToken(refreshToken)
}

func (s *AuthService) generateAuthResponse(user *models.User) (*dto.AuthResponse, error) {
	accessToken, refreshToken, err := utils.GenerateTokenPair(&s.cfg.JWT, user.ID, user.Email, string(user.Role))
	if err != nil {
		return nil, err
	}

	// Store refresh token in the database
	refreshTokenModel := models.RefreshToken{
		Token:     refreshToken,
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(s.cfg.JWT.RefreshTokenExpiresIn),
	}
	if err := s.userRepo.CreateRefreshToken(&refreshTokenModel); err != nil {
		return nil, err
	}

	// Publish user logged in event
	if err := s.eventPublisher.Publish(notifications.UserLoggedIn, user, map[string]string{}); err != nil {
		return nil, fmt.Errorf("failed to publish user logged in event: %w", err)
	}

	return &dto.AuthResponse{
		User: dto.UserResponse{
			ID:        user.ID,
			Email:     user.Email,
			FirstName: user.FirstName,
			LastName:  user.LastName,
			Phone:     user.Phone,
			Role:      string(user.Role),
			IsActive:  user.IsActive,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
		},
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}
