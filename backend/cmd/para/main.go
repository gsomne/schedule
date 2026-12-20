// Команда para запускает сервер приложения «Пара».
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // часовые пояса нужны и в минимальном контейнере

	"github.com/jackc/pgx/v5/pgxpool"

	"para/internal/app"
	"para/migrations"
)

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	seed := flag.Bool("seed", false, "создать демонстрационную группу, если её нет")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dsn := env("DATABASE_URL", "postgres://para:para@localhost:5432/para")
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatalf("подключение к базе: %v", err)
	}
	defer db.Close()

	// База в контейнере может подняться позже сервера: ждём до 30 секунд.
	for i := 0; ; i++ {
		if err = db.Ping(ctx); err == nil || i == 30 {
			break
		}
		time.Sleep(time.Second)
	}
	if err != nil {
		log.Fatalf("база недоступна: %v", err)
	}
	if err := app.Migrate(ctx, db, migrations.FS); err != nil {
		log.Fatalf("миграции: %v", err)
	}
	if *seed {
		if err := app.Seed(ctx, db, time.Now()); err != nil {
			log.Fatalf("демо-данные: %v", err)
		}
	}

	srv := &http.Server{
		Addr: env("ADDR", ":8080"),
		Handler: app.New(db, app.Config{
			StaticDir:    os.Getenv("STATIC_DIR"),
			SecureCookie: os.Getenv("COOKIE_SECURE") == "1",
		}).Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdown)
	}()
	log.Printf("Пара слушает %s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
