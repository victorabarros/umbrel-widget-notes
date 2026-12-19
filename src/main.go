package main

import (
	"embed"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

//go:embed web/*
var webFS embed.FS

func main() {
	health := flag.Bool("health", false, "check local health endpoint and exit")
	flag.Parse()

	port := envOr("PORT", "8080")
	if *health {
		if err := checkHealth(port); err != nil {
			os.Exit(1)
		}
		return
	}

	dataDir := envOr("DATA_DIR", "/data")
	store, err := NewStore(dataDir)
	if err != nil {
		log.Fatalf("open data directory: %v", err)
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           NewServer(store),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("widget notes listening on :%s", port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server stopped: %v", err)
	}
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func checkHealth(port string) error {
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get("http://127.0.0.1:" + port + "/healthz")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("health status %d", resp.StatusCode)
	}
	return nil
}
