package handlers

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/KamoNakamoto/react-go-starter/backend/models"
	"github.com/KamoNakamoto/react-go-starter/backend/sql/queries"
)

type Handler struct {
	DB *sql.DB
}

func (h *Handler) Hello(c *echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"message": "Hello from Go!"})
}

func (h *Handler) Health(c *echo.Context) error {
	if h.DB == nil {
		return c.JSON(http.StatusOK, models.Health{Status: "ok", Database: "disabled"})
	}

	ctx, cancel := context.WithTimeout(c.Request().Context(), 2*time.Second)
	defer cancel()

	var result int
	err := h.DB.QueryRowContext(ctx, queries.Health).Scan(&result)
	if err != nil || result != 1 {
		return c.JSON(http.StatusServiceUnavailable, models.Health{Status: "error", Database: "unavailable"})
	}
	return c.JSON(http.StatusOK, models.Health{Status: "ok", Database: "ok"})
}
