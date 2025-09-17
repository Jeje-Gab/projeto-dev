package httpduser

import (
	domain "github.com/jeje-gab/projeto-dev/backend/internal/user"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func RegisterUserRoutes(e *echo.Echo, uc domain.Usecase, jwtMW echo.MiddlewareFunc) {
	h := NewHandler(uc)
	g := e.Group("/api/users", jwtMW)

	// CORS básico (ajuste conforme necessário)
	g.Use(middleware.CORS())

	g.POST("", h.Create)
	g.GET("", h.List)
	g.GET("/:id", h.Get)
	g.PUT("/:id", h.Update)
	g.DELETE("/:id", h.Delete)
}
