package server

import (
	"github.com/fede-quinteros/learning-go-shop/internal/dto"
	"github.com/fede-quinteros/learning-go-shop/internal/services"
	"github.com/fede-quinteros/learning-go-shop/internal/utils"
	"github.com/gin-gonic/gin"
)

func (s *Server) register(ctx *gin.Context) {
	var req dto.RegisterRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(ctx, "Invalid request data", err)
		return
	}

	authService := services.NewAuthService(s.db, s.Config)
	response, err := authService.Register(&req)
	if err != nil {
		utils.BadRequestResponse(ctx, "Failed to register user", err)
		return
	}

	utils.SuccessResponse(ctx, "User registered successfully", response)
}

func (s *Server) login(ctx *gin.Context) {
	var req dto.LoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(ctx, "Invalid request data", err)
		return
	}

	authService := services.NewAuthService(s.db, s.Config)
	response, err := authService.Login(&req)
	if err != nil {
		utils.UnauthorizedResponse(ctx, "Failed to login user", err)
		return
	}

	utils.SuccessResponse(ctx, "User logged in successfully", response)
}

func (s *Server) refreshToken(ctx *gin.Context) {
	var req dto.RefreshTokenRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(ctx, "Invalid request data", err)
		return
	}

	authService := services.NewAuthService(s.db, s.Config)
	response, err := authService.RefreshToken(&req)
	if err != nil {
		utils.UnauthorizedResponse(ctx, "Failed to refresh token", err)
		return
	}

	utils.SuccessResponse(ctx, "Token refreshed successfully", response)
}

func (s *Server) logout(ctx *gin.Context) {
	var req dto.RefreshTokenRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(ctx, "Invalid request data", err)
		return
	}

	authService := services.NewAuthService(s.db, s.Config)
	err := authService.Logout(req.RefreshToken)
	if err != nil {
		utils.InternalServerErrorResponse(ctx, "Failed to logout user", err)
		return
	}

	utils.SuccessResponse(ctx, "User logged out successfully", nil)
}
