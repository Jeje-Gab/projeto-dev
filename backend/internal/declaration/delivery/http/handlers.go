package httpd

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"

	domain "github.com/jeje-gab/projeto-dev/backend/internal/declaration"
)

type Handler struct{ uc domain.Usecase }

func NewHandler(uc domain.Usecase) *Handler { return &Handler{uc: uc} }

func (h *Handler) Create(c echo.Context) error {
	var in struct {
		StudentName     string `json:"student_name"`
		DeclarationType string `json:"declaration_type"`
	}
	if err := c.Bind(&in); err != nil || in.StudentName == "" || in.DeclarationType == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid body")
	}
	id, err := h.uc.Create(c.Request().Context(), in.StudentName, in.DeclarationType)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, map[string]any{
		"id": id, "status": "RECEBIDA",
	})
}

func (h *Handler) Get(c echo.Context) error {
	id64, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid id")
	}
	d, err := h.uc.Get(id64)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "not found")
	}
	return c.JSON(http.StatusOK, d)
}

func (h *Handler) List(c echo.Context) error {
	typ := c.QueryParam("type")
	month := c.QueryParam("month") // "YYYY-MM"
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	offset, _ := strconv.Atoi(c.QueryParam("offset"))
	if limit <= 0 {
		limit = 20
	}
	var typPtr, monthPtr *string
	if typ != "" {
		typPtr = &typ
	}
	if month != "" {
		monthPtr = &month
	}
	ds, err := h.uc.List(typPtr, monthPtr, limit, offset)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, ds)
}

func (h *Handler) Update(c echo.Context) error {
	id64, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid id")
	}
	var in struct {
		StudentName     string `json:"student_name"`
		DeclarationType string `json:"declaration_type"`
	}
	if err := c.Bind(&in); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid body")
	}
	if err := h.uc.Update(id64, in.StudentName, in.DeclarationType); err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "not found")
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) Delete(c echo.Context) error {
	id64, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid id")
	}
	if err := h.uc.Delete(id64); err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "not found")
	}
	return c.NoContent(http.StatusNoContent)
}
