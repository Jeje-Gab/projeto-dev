package httpd

import (
	domain "github.com/jeje-gab/projeto-dev/backend/internal/declaration"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func RegisterDeclarationRoutes(e *echo.Echo, uc domain.Usecase, jwtMW echo.MiddlewareFunc) {
	h := NewHandler(uc)
	g := e.Group("/api/declarations", jwtMW)
	g.Use(middleware.CORS())

	g.POST("", h.Create)
	g.GET("", h.List)
	g.GET("/:id", h.Get)
	g.PUT("/:id", h.Update)
	g.DELETE("/:id", h.Delete)
}
