package server

import (
	"github.com/fede-quinteros/learning-go-shop/internal/dto"
	"github.com/fede-quinteros/learning-go-shop/internal/services"
	"github.com/fede-quinteros/learning-go-shop/internal/utils"
	"github.com/gin-gonic/gin"
)

func (s *Server) GetUserProfile(ctx *gin.Context) {
	// Get the user ID from the context (assuming you have a middleware that sets it)
	userID := ctx.GetUint("user_id")
	userService := services.NewUserService(s.db)

	profile, err := userService.GetProfile(userID)
	if err != nil {
		utils.NotFoundResponse(ctx, "User not found", err)
		return
	}

	utils.SuccessResponse(ctx, "User profile retrieved successfully", profile)
}

func (s *Server) UpdateUserProfile(ctx *gin.Context) {
	var req dto.UpdateProfileRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(ctx, "Invalid request", err)
		return
	}
	userID := ctx.GetUint("user_id")

	userService := services.NewUserService(s.db)

	response, err := userService.UpdateProfile(userID, &req)
	if err != nil {
		utils.InternalServerErrorResponse(ctx, "Failed to update user profile", err)
		return
	}
	utils.SuccessResponse(ctx, "User profile updated successfully", response)
}
