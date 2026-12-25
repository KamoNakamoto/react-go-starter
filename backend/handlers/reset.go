package handlers

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/KamoNakamoto/react-go-starter/backend/mailer"
	"github.com/KamoNakamoto/react-go-starter/backend/models"
)

func (h *Handler) ForgotPassword(c *echo.Context) error {
	var input struct {
		Email string `json:"email"`
	}
	if !readJSON(c, &input) {
		return invalid(c)
	}
	email := emailAddress(input.Email)
	if email == "" {
		return message(c, 400, "Проверьте адрес почты.")
	}

	token := newToken()
	result, err := h.DB.ExecContext(c.Request().Context(),
		`INSERT INTO password_resets (token_hash, expires_at, user_id)
         SELECT $1,$2,id FROM users WHERE email=$3
         ON CONFLICT(user_id) DO UPDATE SET token_hash=excluded.token_hash, expires_at=excluded.expires_at`,
		digest(token), time.Now().Add(15*time.Minute).Unix(), email)
	if err != nil {
		return internal(c)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return internal(c)
	}
	if mailer.Local() {
		c.Response().Header().Set("X-Reset-Delivery", "local")
	}
	if count == 1 {
		send := func() {
			if err := mailer.SendReset(email, token); err != nil {
				log.Print("Не удалось отправить письмо для смены пароля. Проверьте настройки почты.")
			}
		}
		if mailer.Local() {
			send()
		} else {
			go send()
		}
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) ResetPassword(c *echo.Context) error {
	var input models.ResetRequest
	if !readJSON(c, &input) || input.Token == "" {
		return invalid(c)
	}
	if !validPassword(input.Password) {
		return message(c, 400, "Пароль должен содержать минимум 8 символов и занимать не более 72 байт.")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return internal(c)
	}
	ctx := c.Request().Context()
	tx, err := h.DB.BeginTx(ctx, nil)
	if err != nil {
		return internal(c)
	}
	defer tx.Rollback()

	var id int64
	err = tx.QueryRowContext(ctx,
		`DELETE FROM password_resets WHERE token_hash=$1 AND expires_at>$2 RETURNING user_id`,
		digest(input.Token), time.Now().Unix()).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return message(c, 400, "Ссылка недействительна или устарела. Запросите новую.")
	}
	if err != nil {
		return internal(c)
	}
	if _, err = tx.ExecContext(ctx, "UPDATE users SET password_hash=$1 WHERE id=$2", string(hash), id); err != nil {
		return internal(c)
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM user_sessions WHERE user_id=$1", id); err != nil {
		return internal(c)
	}
	if err = tx.Commit(); err != nil {
		return internal(c)
	}
	return c.NoContent(http.StatusNoContent)
}
