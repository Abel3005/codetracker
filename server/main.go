package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/codetracker/server/db"
	"github.com/codetracker/server/handlers"
	"github.com/codetracker/server/middleware"
	"github.com/codetracker/server/router"
)

// loadEnvFile reads a .env file and sets variables that are not already set.
func loadEnvFile(path string) {
	f, err := os.Open(path)
	if err != nil {
		return // .env is optional
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		// Don't override existing environment variables
		if os.Getenv(key) == "" {
			os.Setenv(key, val)
		}
	}
}

func main() {
	// Load .env file (does not override existing env vars)
	loadEnvFile(".env")
	loadEnvFile("server/.env")

	dbURL := flag.String("db", "", "PostgreSQL connection string")
	port := flag.Int("port", 5000, "HTTP port")
	flag.Parse()

	// Environment variables override flags
	if env := os.Getenv("DATABASE_URL"); env != "" && *dbURL == "" {
		*dbURL = env
	}
	if *dbURL == "" {
		log.Fatal("DATABASE_URL or --db is required")
	}

	if env := os.Getenv("PORT"); env != "" {
		fmt.Sscanf(env, "%d", port)
	}

	// Read security config from env
	bcryptCost := 12
	if v := os.Getenv("BCRYPT_COST"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 4 && n <= 31 {
			bcryptCost = n
		}
	}

	rateLimitRPS := 10.0
	if v := os.Getenv("RATE_LIMIT_RPS"); v != "" {
		if n, err := strconv.ParseFloat(v, 64); err == nil && n > 0 {
			rateLimitRPS = n
		}
	}

	rateLimitBurst := 50
	if v := os.Getenv("RATE_LIMIT_BURST"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			rateLimitBurst = n
		}
	}

	// Connect to database
	database, err := db.Connect(*dbURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	// Run migrations
	if err := db.RunMigrations(database); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize handlers
	authHandler := &handlers.Auth{DB: database, BcryptCost: bcryptCost}
	projectsHandler := &handlers.Projects{DB: database}
	snapshotsHandler := &handlers.Snapshots{DB: database}
	interactionsHandler := &handlers.Interactions{DB: database}
	conversationsHandler := &handlers.Conversations{DB: database}
	filesHandler := &handlers.Files{DB: database}
	statsHandler := &handlers.Stats{DB: database}

	// Set up router
	r := router.New()

	// Global middleware
	r.Use(middleware.Recovery())
	r.Use(middleware.Logging())
	r.Use(middleware.CORS())

	// Public routes (no auth required)
	r.HandleFunc("GET", "/api/health", handlers.Health)
	r.HandleFunc("POST", "/api/auth/register", authHandler.Register)
	r.HandleFunc("POST", "/api/auth/login", authHandler.Login)

	// Authenticated routes — wrap with auth + rate limit middleware
	authMW := middleware.RequireAuth(database)
	rateMW := middleware.RateLimit(rateLimitRPS, rateLimitBurst)

	r.Handle("POST", "/api/projects",
		authMW(rateMW(http.HandlerFunc(projectsHandler.Create))))

	r.Handle("POST", "/api/snapshots",
		authMW(rateMW(http.HandlerFunc(snapshotsHandler.Create))))

	r.Handle("GET", "/api/projects/{project_hash}/snapshots",
		authMW(rateMW(http.HandlerFunc(snapshotsHandler.List))))

	r.Handle("GET", "/api/snapshots/{snapshot_id}",
		authMW(rateMW(http.HandlerFunc(snapshotsHandler.Detail))))

	r.Handle("POST", "/api/interactions",
		authMW(rateMW(http.HandlerFunc(interactionsHandler.Create))))

	r.Handle("POST", "/api/conversations",
		authMW(rateMW(http.HandlerFunc(conversationsHandler.Create))))

	r.Handle("GET", "/api/files/{hash}",
		authMW(rateMW(http.HandlerFunc(filesHandler.Get))))

	r.Handle("GET", "/api/stats/user",
		authMW(rateMW(http.HandlerFunc(statsHandler.UserStats))))

	// Create server
	addr := fmt.Sprintf(":%d", *port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("CodeTracker server listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server stopped")
}
