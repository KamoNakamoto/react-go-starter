package handlers

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/KamoNakamoto/react-go-starter/backend/models"
	"github.com/labstack/echo/v5"
)

const cookieName = "account_session"
const sessionLife = 7 * 24 * time.Hour

func newToken() string {
	var b [32]byte
	rand.Read(b[:])
	return base64.RawURLEncoding.EncodeToString(b[:])
}

func digest(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

func setSession(c *echo.Context, token string, maxAge int) {
	c.SetCookie(&http.Cookie{
		Name: cookieName, Value: token, Path: "/api", MaxAge: maxAge,
		HttpOnly: true, SameSite: http.SameSiteLaxMode,
		Secure: c.Request().TLS != nil || strings.HasPrefix(os.Getenv("APP_URL"), "https://"),
	})
}

func (h *Handler) startSession(c *echo.Context, id int64, hash string) error {
	token := newToken()
	ctx := c.Request().Context()
	now := time.Now()
	if _, err := h.DB.ExecContext(ctx, "DELETE FROM user_sessions WHERE expires_at <= $1", now.Unix()); err != nil {
		return internal(c)
	}
	result, err := h.DB.ExecContext(ctx,
		`INSERT INTO user_sessions (token_hash, expires_at, user_id)
         SELECT $1, $2, id FROM users WHERE id = $3 AND password_hash = $4`,
		digest(token), now.Add(sessionLife).Unix(), id, hash)
	if err != nil {
		return internal(c)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return internal(c)
	}
	if n != 1 {
		return message(c, 401, "Войдите ещё раз.")
	}
	setSession(c, token, int(sessionLife.Seconds()))
	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) Me(c *echo.Context) error {
	cookie, err := c.Cookie(cookieName)
	if err != nil {
		return message(c, 401, "Войдите в аккаунт.")
	}
	var user models.User
	err = h.DB.QueryRowContext(c.Request().Context(),
		`SELECT u.id, u.name, u.email FROM users u
         JOIN user_sessions s ON u.id = s.user_id
         WHERE s.token_hash = $1 AND s.expires_at > $2`,
		digest(cookie.Value), time.Now().Unix()).Scan(&user.ID, &user.Name, &user.Email)
	if errors.Is(err, sql.ErrNoRows) {
		setSession(c, "", -1)
		return message(c, 401, "Войдите в аккаунт.")
	}
	if err != nil {
		return internal(c)
	}
	return c.JSON(http.StatusOK, user)
}

func (h *Handler) Logout(c *echo.Context) error {
	if cookie, err := c.Cookie(cookieName); err == nil {
		_, err = h.DB.ExecContext(c.Request().Context(), "DELETE FROM user_sessions WHERE token_hash = $1", digest(cookie.Value))
		if err != nil {
			return internal(c)
		}
	}
	setSession(c, "", -1)
	return c.NoContent(http.StatusNoContent)
}
