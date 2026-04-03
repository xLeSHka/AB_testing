package common

import (
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"backend/internal/domain/entities"
)

type TokenResult struct {
	Token string
}
type VerifyTokenResult struct {
	UserID uuid.UUID
	Role   entities.UserRole
}

type MiddlewareResult struct {
	Middleware echo.MiddlewareFunc
}
