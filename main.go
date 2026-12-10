package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"account-portfolio/auth"
	"account-portfolio/internal/account"
	"account-portfolio/internal/db"
	"account-portfolio/internal/portfolio"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := db.NewPoolFromEnv(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	mux := http.NewServeMux()

	trustGateway := func(next http.Handler) http.Handler {
		return next
	}

	auth.NewHandler(pool, 24*time.Hour).RegisterRoutes(mux)
	account.NewHandler(account.NewRepo(pool), 5*time.Second).RegisterRoutes(mux, trustGateway)
	portfolio.NewHandler(portfolio.NewRepo(pool), 5*time.Second).RegisterRoutes(mux, trustGateway)

	addr := ":" + envOr("PORT", "8081")
	srv := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	fmt.Printf("Listening on http://localhost%s\n", addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
