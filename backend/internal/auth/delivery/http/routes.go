package httpd

import (
	domain "github.com/jeje-gab/projeto-dev/backend/internal/auth"
	"github.com/labstack/echo/v4"
)

func RegisterAuthRoutes(e *echo.Echo, uc domain.Usecase) {
	h := NewHandler(uc)
	g := e.Group("/api/auth")
	g.POST("/signup", h.Signup)
	g.POST("/login", h.Login)
}
