package server

import (
	"strconv"

	"github.com/fede-quinteros/learning-go-shop/internal/dto"
	"github.com/fede-quinteros/learning-go-shop/internal/utils"
	"github.com/gin-gonic/gin"
)

func (s *Server) getCart(ctx *gin.Context) {
	userID := ctx.GetUint("userID")

	cart, err := s.cartService.GetCart(userID)
	if err != nil {
		utils.NotFoundResponse(ctx, "Cart not found", err)
		return
	}

	utils.SuccessResponse(ctx, "Cart retrieved successfully", cart)
}

func (s *Server) addToCart(ctx *gin.Context) {
	userID := ctx.GetUint("userID")

	var req dto.AddToCartRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(ctx, "Invalid request data", err)
		return
	}

	cart, err := s.cartService.AddToCart(userID, &req)
	if err != nil {
		utils.InternalServerErrorResponse(ctx, "Failed to add item to cart", err)
		return
	}

	utils.SuccessResponse(ctx, "Item added to cart successfully", cart)
}

func (s *Server) updateCartItem(ctx *gin.Context) {
	userID := ctx.GetUint("userID")

	id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequestResponse(ctx, "Invalid cart item ID", err)
		return
	}

	var req dto.UpdateCartItemRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(ctx, "Invalid request data", err)
		return
	}

	cart, err := s.cartService.UpdateCartItem(userID, uint(id), &req)
	if err != nil {
		utils.InternalServerErrorResponse(ctx, "Failed to update cart item", err)
		return
	}

	utils.SuccessResponse(ctx, "Cart item updated successfully", cart)
}

func (s *Server) removeCartItem(ctx *gin.Context) {
	userID := ctx.GetUint("userID")

	id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequestResponse(ctx, "Invalid cart item ID", err)
		return
	}

	if err := s.cartService.RemoveFromCart(userID, uint(id)); err != nil {
		utils.InternalServerErrorResponse(ctx, "Failed to delete cart item", err)
		return
	}

	utils.SuccessResponse(ctx, "Cart item deleted successfully", nil)
}
