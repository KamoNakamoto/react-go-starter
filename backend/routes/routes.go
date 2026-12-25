package routes

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v5"

	"github.com/KamoNakamoto/react-go-starter/backend/handlers"
)

func Register(e *echo.Echo, pool *pgxpool.Pool) {
	h := &handlers.Handler{DB: pool}

	api := e.Group("/api")
	api.GET("/hello", h.Hello)
	api.GET("/health", h.Health)
}
