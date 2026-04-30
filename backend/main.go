package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"brand-protection-monitor/internal/api"
	"brand-protection-monitor/internal/ct"
	"brand-protection-monitor/internal/db"
)

func main() {
	dbURL := getEnv("DATABASE_URL", "postgres://brand_monitor:brand_monitor_pass@localhost:5432/brand_monitor?sslmode=disable")
	port := getEnv("PORT", "8080")
	ctLogURL := getEnv("CT_LOG_URL", "https://ct.googleapis.com/logs/us1/argon2026h1/ct/v1")

	database, err := db.New(dbURL)
	if err != nil {
		log.Fatalf("connecting to database: %v", err)
	}
	defer database.Close()

	if err := db.Migrate(database); err != nil {
		log.Fatalf("running migrations: %v", err)
	}

	store := db.NewStore(database)
	monitor := ct.NewMonitor(ctLogURL, store)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go monitor.Start(ctx, time.Minute)

	srv := api.NewServer(store, monitor)
	log.Printf("server listening on :%s", port)
	if err := http.ListenAndServe(":"+port, srv); err != nil {
		log.Fatalf("server: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
