package resolver

import (
	"context"
	"errors"

	"github.com/fede-quinteros/learning-go-shop/internal/utils"
)

var (
	ErrUnauthorized = errors.New("unauthorized")
)

const adminRole = "admin"

// GetUserIDFromContext returns the user ID from GraphQL context
func GetUserIDFromContext(ctx context.Context) (uint, error) {
	userID := ctx.Value(utils.UserIDKey)
	if userID == nil {
		return 0, ErrUnauthorized
	}

	if id, ok := userID.(uint); ok {
		return id, nil
	}

	return 0, ErrUnauthorized
}

// GetUserRoleFromContext returns the user role from GraphQL context
func GetUserRoleFromContext(ctx context.Context) (string, error) {
	userRole := ctx.Value(utils.UserRoleKey)
	if userRole == nil {
		return "", ErrUnauthorized
	}

	if role, ok := userRole.(string); ok {
		return role, nil
	}

	return "", ErrUnauthorized
}

// IsAdminFromContext returns true if the user is an admin
func IsAdminFromContext(ctx context.Context) bool {
	userRole, err := GetUserRoleFromContext(ctx)
	if err != nil {
		return false
	}

	return userRole == adminRole
}

func normalizePagination(page, limit *int) (p, l int) {
	p = 1
	l = 10

	if page != nil && *page > 0 {
		p = *page
	}
	if limit != nil && *limit > 0 {
		l = *limit
	}

	return p, l
}
