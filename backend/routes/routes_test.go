package routes_test

import (
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"

	"github.com/KamoNakamoto/react-go-starter/backend/routes"
)

func TestAPIWithoutDatabase(t *testing.T) {
	e := echo.New()
	routes.Register(e, nil)

	for path, want := range map[string]map[string]string{
		"/api/hello":  {"message": "Hello from Go!"},
		"/api/health": {"status": "ok", "database": "disabled"},
	} {
		t.Run(path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("GET %s: %d %s", path, rec.Code, rec.Body.String())
			}
			var got map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if !maps.Equal(got, want) {
				t.Fatalf("got %v, want %v", got, want)
			}
		})
	}
}
