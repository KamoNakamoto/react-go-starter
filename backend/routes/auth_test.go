package routes_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/KamoNakamoto/react-go-starter/backend/db"
	"github.com/KamoNakamoto/react-go-starter/backend/routes"
	"github.com/labstack/echo/v5"
)

func TestAccount(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("SMTP_HOST", "")
	t.Setenv("APP_URL", "http://localhost:5173")
	store, err := db.Open(t.Context(), nil, "test.db")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	e := echo.New()
	routes.Register(e, store)

	var cookie *http.Cookie
	call := func(path, body string, want int) *httptest.ResponseRecorder {
		t.Helper()
		method := "POST"
		if body == "" {
			method = "GET"
		}
		req := httptest.NewRequest(method, "/api/"+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if cookie != nil {
			req.AddCookie(cookie)
		}
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("%s: got %d, want %d: %s", path, rec.Code, want, rec.Body)
		}
		return rec
	}

	user := `{"name":"Вадим","email":"Test@example.com","password":"Example123"}`
	login := `{"email":"test@example.com","password":"Example123"}`
	call("me", "", 401)
	call("register", `{"name":"A","email":"wrong","password":"short"}`, 400)
	call("register", user, 201)
	call("register", user, 409)
	call("login", `{"email":"test@example.com","password":"wrong"}`, 401)
	cookie = call("login", login, 204).Result().Cookies()[0]
	if !cookie.HttpOnly || cookie.Path != "/api" {
		t.Fatal("session cookie")
	}
	data := call("me", "", 200).Body.String()
	if !strings.Contains(data, "test@example.com") || strings.Contains(data, "password") {
		t.Fatal("profile")
	}
	call("logout", `{}`, 204)
	call("me", "", 401)
	cookie = call("login", login, 204).Result().Cookies()[0]

	call("forgot-password", `{"email":"unknown@example.com"}`, 204)
	call("forgot-password", `{"email":"test@example.com"}`, 204)
	files, err := filepath.Glob(".local/outbox/*.txt")
	if err != nil || len(files) != 1 {
		t.Fatal("outbox")
	}
	mail, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	_, token, found := strings.Cut(string(mail), "#token=")
	if !found {
		t.Fatal("no token")
	}
	reset, _ := json.Marshal(map[string]string{"token": strings.TrimSpace(token), "password": "Changed123"})
	call("reset-password", string(reset), 204)
	call("reset-password", string(reset), 400)
	call("me", "", 401)
	call("login", login, 401)
	call("login", `{"email":"test@example.com","password":"Changed123"}`, 204)
}
