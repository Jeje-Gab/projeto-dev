package httpd

import (
	"net/http"

	domain "github.com/jeje-gab/projeto-dev/backend/internal/auth"
	"github.com/labstack/echo/v4"
)

type Handler struct{ uc domain.Usecase }

func NewHandler(uc domain.Usecase) *Handler { return &Handler{uc: uc} }

func (h *Handler) Signup(c echo.Context) error {
	var in struct {
		Name  string `json:"name"`
		Email string `json:"email"`
		Pass  string `json:"password"`
	}
	if err := c.Bind(&in); err != nil || in.Name == "" || in.Email == "" || in.Pass == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid body")
	}
	id, err := h.uc.Signup(in.Name, in.Email, in.Pass)
	if err != nil {
		return echo.NewHTTPError(http.StatusConflict, err.Error())
	}
	return c.JSON(http.StatusCreated, map[string]any{"user_id": id})
}

func (h *Handler) Login(c echo.Context) error {
	var in struct {
		Email string `json:"email"`
		Pass  string `json:"password"`
	}
	if err := c.Bind(&in); err != nil || in.Email == "" || in.Pass == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid body")
	}
	tok, err := h.uc.Login(in.Email, in.Pass)
	if err != nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "invalid credentials")
	}
	return c.JSON(http.StatusOK, map[string]any{"token": tok})
}
