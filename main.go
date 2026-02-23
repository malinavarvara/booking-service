package main

import (
	"booking-service/internal/handler"
	"booking-service/internal/repository"
	"booking-service/internal/service"
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	// 1. --port
	port := flag.String("port", "8080", "server port")
	flag.Parse()

	// 2. DB connection
	dsn := buildDSN()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := db.Ping(ctx); err != nil {
		log.Fatal(err)
	}

	// 3. Init layers
	repo := repository.NewBookingRepository(db)
	svc := service.NewBookingService(repo)
	h := handler.NewHandler(svc)

	// 4. Router
	r := chi.NewRouter()
	r.Get("/ping", h.Ping)
	r.Post("/book", h.CreateBooking)
	r.Get("/booklist", h.ListBookings)

	// 5. Start server
	log.Printf("starting server on port %s\n", *port)
	log.Fatal(http.ListenAndServe(":"+*port, r))
}

func buildDSN() string {
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	user := getEnv("DB_USER", "postgres")
	password := getEnv("DB_PASSWORD", "postgres")
	name := getEnv("DB_NAME", "contest")

	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s",
		user, password, host, port, name,
	)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
