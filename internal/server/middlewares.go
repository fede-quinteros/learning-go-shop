package server

import (
	"strings"

	"github.com/fede-quinteros/learning-go-shop/internal/models"
	"github.com/fede-quinteros/learning-go-shop/internal/utils"
	"github.com/gin-gonic/gin"
)

func (s *Server) authMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// Authorization: Bearer JWT
		authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" {
			utils.UnauthorizedResponse(ctx, "Authorization header required", nil)
			ctx.Abort()
			return
		}

		tokenParts := strings.Split(authHeader, " ")
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			utils.UnauthorizedResponse(ctx, "Invalid authorization header", nil)
			ctx.Abort()
			return
		}

		claims, err := utils.ValidateToken(tokenParts[1], s.Config.JWT.Secret)
		if err != nil {
			utils.UnauthorizedResponse(ctx, "Invalid token", err)
			ctx.Abort()
			return
		}

		ctx.Set(utils.UserIDKey, claims.UserID)
		ctx.Set(utils.UserEmailKey, claims.Email)
		ctx.Set(utils.UserRoleKey, claims.Role)

		ctx.Next()
	}
}

func (s *Server) adminMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		role, exists := ctx.Get("role")
		if !exists || role != string(models.UserRoleAdmin) {
			utils.ForbiddenResponse(ctx, "Admin access required", nil)
			ctx.Abort()
			return
		}

		ctx.Next()
	}
}
