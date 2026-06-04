package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/patryk/eagle-bank-test/internal"
	"github.com/pressly/goose/v3"
)

func main() {
	log.Println("Starting Eagle Bank REST API...")

	cfg := internal.LoadConfig()
	internal.InitAuth(cfg.JWTSecret)

	// Wait and connect to DB using database/sql for Goose migrations
	dbConn, err := connectWithRetry(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Could not connect to database: %v", err)
	}
	defer dbConn.Close()

	// Run goose migrations
	log.Println("Running database migrations...")
	// Goose looks for migrations folder on disk
	goose.SetDialect("postgres")
	if err := goose.Up(dbConn, "migrations"); err != nil {
		log.Fatalf("Migration failed: %v", err)
	}
	log.Println("Migrations completed successfully.")

	// Create our pgxpool wrapper DB for our handlers
	ctx := context.Background()
	db, err := internal.NewDB(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to initialize pgx database wrapper: %v", err)
	}
	defer db.Close()

	// Set up router using Go 1.22+ path parameters
	mux := http.NewServeMux()
	h := internal.NewHandler(db)

	// Public routes
	mux.HandleFunc("POST /v1/auth/login", h.Login)
	mux.HandleFunc("POST /v1/users", h.CreateUser)

	// Protected routes (wrapped with AuthMiddleware)
	mux.HandleFunc("GET /v1/users/{userId}", internal.AuthMiddleware(h.GetUser))
	mux.HandleFunc("PATCH /v1/users/{userId}", internal.AuthMiddleware(h.UpdateUser))
	mux.HandleFunc("DELETE /v1/users/{userId}", internal.AuthMiddleware(h.DeleteUser))

	mux.HandleFunc("POST /v1/accounts", internal.AuthMiddleware(h.CreateAccount))
	mux.HandleFunc("GET /v1/accounts", internal.AuthMiddleware(h.ListAccounts))
	mux.HandleFunc("GET /v1/accounts/{accountNumber}", internal.AuthMiddleware(h.GetAccount))
	mux.HandleFunc("PATCH /v1/accounts/{accountNumber}", internal.AuthMiddleware(h.UpdateAccount))
	mux.HandleFunc("DELETE /v1/accounts/{accountNumber}", internal.AuthMiddleware(h.DeleteAccount))

	mux.HandleFunc("POST /v1/accounts/{accountNumber}/transactions", internal.AuthMiddleware(h.CreateTransaction))
	mux.HandleFunc("GET /v1/accounts/{accountNumber}/transactions", internal.AuthMiddleware(h.ListTransactions))
	mux.HandleFunc("GET /v1/accounts/{accountNumber}/transactions/{transactionId}", internal.AuthMiddleware(h.GetTransaction))

	// CORS/Preflight middleware or basic log middleware if needed.
	// For simplicity, let's wrap it in a basic logger.
	serverAddr := ":" + cfg.Port
	log.Printf("Server listening on http://localhost%s", serverAddr)
	if err := http.ListenAndServe(serverAddr, requestLogger(mux)); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

func connectWithRetry(dbURL string) (*sql.DB, error) {
	var db *sql.DB
	var err error

	for i := 1; i <= 10; i++ {
		log.Printf("Connecting to database (attempt %d/10)...", i)
		db, err = sql.Open("pgx", dbURL)
		if err == nil {
			err = db.Ping()
			if err == nil {
				return db, nil
			}
		}
		log.Printf("Database not ready yet: %v. Retrying in 2 seconds...", err)
		time.Sleep(2 * time.Second)
	}

	return nil, errors.New("database connection timeout")
}

func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		log.Printf("Started %s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
		log.Printf("Completed %s %s in %v", r.Method, r.URL.Path, time.Since(start))
	})
}
