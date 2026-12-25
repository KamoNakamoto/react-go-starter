package handlers

import (
	"database/sql"
	"errors"
	"mime"
	"net/http"
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/labstack/echo/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/KamoNakamoto/react-go-starter/backend/models"
)

func message(c *echo.Context, status int, text string) error {
	return c.JSON(status, map[string]string{"message": text})
}

func invalid(c *echo.Context) error {
	return message(c, http.StatusBadRequest, "Проверьте данные в форме.")
}

func internal(c *echo.Context) error {
	return message(c, http.StatusInternalServerError, "Не удалось обработать запрос.")
}

func readJSON(c *echo.Context, dst any) bool {
	contentType, _, _ := mime.ParseMediaType(c.Request().Header.Get("Content-Type"))
	return contentType == "application/json" && c.Bind(dst) == nil
}

func emailAddress(raw string) string {
	value := strings.ToLower(strings.TrimSpace(raw))
	addr, err := mail.ParseAddress(value)
	if err != nil || addr.Address != value || len(value) > 254 {
		return ""
	}
	return value
}

func validPassword(password string) bool {
	return utf8.RuneCountInString(password) >= 8 && len(password) <= 72
}

func (h *Handler) Register(c *echo.Context) error {
	var user models.RegisterRequest
	if !readJSON(c, &user) {
		return invalid(c)
	}
	user.Name = strings.TrimSpace(user.Name)
	user.Email = emailAddress(user.Email)
	if user.Name == "" || utf8.RuneCountInString(user.Name) > 100 || strings.ContainsRune(user.Name, 0) {
		return message(c, 400, "Введите имя длиной до 100 символов.")
	}
	if user.Email == "" {
		return message(c, 400, "Проверьте адрес почты.")
	}
	if !validPassword(user.Password) {
		return message(c, 400, "Пароль должен содержать минимум 8 символов и занимать не более 72 байт.")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return internal(c)
	}

	result, err := h.DB.ExecContext(c.Request().Context(),
		`INSERT INTO users (name, email, password_hash) VALUES ($1,$2,$3)
         ON CONFLICT (email) DO NOTHING`, user.Name, user.Email, string(hash))
	if err != nil {
		return internal(c)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return internal(c)
	}
	if n == 0 {
		return message(c, 409, "Эта почта уже зарегистрирована.")
	}
	return c.NoContent(http.StatusCreated)
}

var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("no-account"), bcrypt.DefaultCost)

func (h *Handler) Login(c *echo.Context) error {
	var input models.LoginRequest
	if !readJSON(c, &input) {
		return invalid(c)
	}
	email := emailAddress(input.Email)
	if email == "" || input.Password == "" {
		return invalid(c)
	}

	ctx := c.Request().Context()
	var id int64
	var hash string
	err := h.DB.QueryRowContext(ctx, "SELECT id, password_hash FROM users WHERE email = $1", email).Scan(&id, &hash)
	missing := errors.Is(err, sql.ErrNoRows)
	if missing {
		hash = string(dummyHash)
	} else if err != nil {
		return internal(c)
	}
	if len(input.Password) > 72 || bcrypt.CompareHashAndPassword([]byte(hash), []byte(input.Password)) != nil || missing {
		return message(c, 401, "Неверная почта или пароль.")
	}
	return h.startSession(c, id, hash)
}
