package server

import (
	"strconv"

	"github.com/fede-quinteros/learning-go-shop/internal/utils"
	"github.com/gin-gonic/gin"
)

func (s *Server) createOrder(ctx *gin.Context) {
	userID := ctx.GetUint("userID")

	order, err := s.orderService.CreateOrder(userID)
	if err != nil {
		utils.BadRequestResponse(ctx, "Failed to create order", err)
		return
	}

	utils.SuccessResponse(ctx, "Order created successfully", order)
}

func (s *Server) getOrders(ctx *gin.Context) {
	userID := ctx.GetUint("userID")

	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))

	orders, meta, err := s.orderService.GetOrders(userID, page, limit)
	if err != nil {
		utils.InternalServerErrorResponse(ctx, "Failed to retrieve orders", err)
		return
	}

	utils.PaginatedSuccessResponse(ctx, "Orders retrieved successfully", orders, *meta)
}

func (s *Server) getOrder(ctx *gin.Context) {
	userID := ctx.GetUint("userID")

	orderID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequestResponse(ctx, "Invalid order ID", err)
		return
	}

	order, err := s.orderService.GetOrder(userID, uint(orderID))
	if err != nil {
		utils.NotFoundResponse(ctx, "Order not found", err)
		return
	}

	utils.SuccessResponse(ctx, "Order retrieved successfully", order)
}
