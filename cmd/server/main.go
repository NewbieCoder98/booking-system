package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"

	"booking-system/internal/api"
	"booking-system/internal/booking"
)

// webFiles embeds the entire frontend (HTML/CSS/JS) directly into the
// compiled binary. That means deploying this app is just "copy one
// executable" — no separate step to also ship a folder of static files
// and keep it in sync.
//
//go:embed web
var webFiles embed.FS

func main() {
	// DB_PATH controls persistence: set it (e.g. to a file path) to use
	// real SQLite storage that survives restarts. Leave it unset and the
	// app falls back to in-memory storage — handy for quick local runs
	// where you don't want a data.db file left behind. Either way, the
	// API and frontend code above this line neither know nor care which
	// one is active.
	var store booking.Store
	if dbPath := os.Getenv("DB_PATH"); dbPath != "" {
		sqliteStore, err := booking.NewSQLiteStore(dbPath)
		if err != nil {
			log.Fatalf("opening SQLite store at %q: %v", dbPath, err)
		}
		store = sqliteStore
		log.Printf("using SQLite storage at %s", dbPath)
	} else {
		store = booking.NewMemoryStore()
		log.Print("using in-memory storage (set DB_PATH to persist data)")
	}

	// Admin credentials come from the environment rather than being
	// hardcoded, so the same binary can be deployed with different
	// credentials per environment without touching code. Sensible
	// fallbacks are provided purely for local development convenience.
	adminUser := getEnv("ADMIN_USER", "admin")
	adminPassword := getEnv("ADMIN_PASSWORD", "changeme")

	// webFiles contains a "web/" prefix (matching the go:embed directive
	// above) that real visitors shouldn't see in URLs — fs.Sub strips it
	// so "/index.html" maps to the embedded "web/index.html".
	staticFiles, err := fs.Sub(webFiles, "web")
	if err != nil {
		log.Fatal(err)
	}

	server := api.NewServer(store, adminUser, adminPassword)

	// PORT is read because hosting platforms like Render assign it
	// dynamically at deploy time — the app can't hardcode a port and
	// still be deployable there. 8080 remains the local-dev default.
	addr := ":" + getEnv("PORT", "8080")
	log.Printf("booking-system listening on %s (admin user: %s)", addr, adminUser)
	if err := http.ListenAndServe(addr, server.Routes(staticFiles)); err != nil {
		log.Fatal(err)
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
