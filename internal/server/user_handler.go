package server

import (
	"github.com/fede-quinteros/learning-go-shop/internal/dto"
	"github.com/fede-quinteros/learning-go-shop/internal/utils"
	"github.com/gin-gonic/gin"
)

func (s *Server) getUserProfile(ctx *gin.Context) {
	// Get the user ID from the context (assuming you have a middleware that sets it)
	userID := ctx.GetUint("userID")

	profile, err := s.userService.GetProfile(userID)
	if err != nil {
		utils.NotFoundResponse(ctx, "User not found", err)
		return
	}

	utils.SuccessResponse(ctx, "User profile retrieved successfully", profile)
}

func (s *Server) updateUserProfile(ctx *gin.Context) {
	var req dto.UpdateProfileRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(ctx, "Invalid request", err)
		return
	}
	userID := ctx.GetUint("userID")

	response, err := s.userService.UpdateProfile(userID, &req)
	if err != nil {
		utils.InternalServerErrorResponse(ctx, "Failed to update user profile", err)
		return
	}
	utils.SuccessResponse(ctx, "User profile updated successfully", response)
}
