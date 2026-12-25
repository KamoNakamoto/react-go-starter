package main

import (
	"cmp"
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/KamoNakamoto/react-go-starter/backend/db"
	"github.com/KamoNakamoto/react-go-starter/backend/routes"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return errors.New("проверь формат и права доступа к backend/.env")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.Connect(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	if pool != nil {
		defer pool.Close()
	}

	store, err := db.Open(ctx, pool, ".local/accounts.db")
	if err != nil {
		return err
	}
	defer store.Close()
	if pool == nil {
		log.Println("SQLite: .local/accounts.db")
	} else {
		log.Println("PostgreSQL подключён")
	}

	e := echo.New()
	e.Use(middleware.RequestLogger(), middleware.Recover())
	routes.Register(e, store)

	port := cmp.Or(os.Getenv("API_PORT"), "8080")
	server := echo.StartConfig{Address: "127.0.0.1:" + port, HideBanner: true}
	return server.Start(ctx, e)
}
