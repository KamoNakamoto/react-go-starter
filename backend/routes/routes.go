package routes

import (
	"database/sql"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/KamoNakamoto/react-go-starter/backend/handlers"
)

func Register(e *echo.Echo, store *sql.DB) {
	h := &handlers.Handler{DB: store}
	api := e.Group("/api")
	api.GET("/hello", h.Hello)
	api.GET("/health", h.Health)

	auth := e.Group("/api", protect, middleware.BodyLimit(16<<10))
	limit := middleware.RateLimiter(middleware.NewRateLimiterMemoryStoreWithConfig(
		middleware.RateLimiterMemoryStoreConfig{Rate: 1, Burst: 12},
	))
	mailLimit := middleware.RateLimiter(middleware.NewRateLimiterMemoryStoreWithConfig(
		middleware.RateLimiterMemoryStoreConfig{Rate: 0.1, Burst: 3},
	))

	auth.POST("/register", h.Register, limit)
	auth.POST("/login", h.Login, limit)
	auth.GET("/me", h.Me)
	auth.POST("/logout", h.Logout)
	auth.POST("/forgot-password", h.ForgotPassword, mailLimit)
	auth.POST("/reset-password", h.ResetPassword, limit)
}

func protect(next echo.HandlerFunc) echo.HandlerFunc {
	guard := http.NewCrossOriginProtection()
	return func(c *echo.Context) error {
		c.Response().Header().Set("Cache-Control", "no-store")
		if err := guard.Check(c.Request()); err != nil {
			return c.JSON(http.StatusForbidden, map[string]string{"message": "Запрос с другого сайта запрещён."})
		}
		return next(c)
	}
}
