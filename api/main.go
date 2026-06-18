package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

func main() {
	store := NewStore()
	store.Load()

	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			store.Save()
		}
	}()

	h := &Handlers{store: store}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/metrics", h.HandleMetrics)
	mux.HandleFunc("GET /api/metrics/latest", h.HandleLatest)
	mux.HandleFunc("GET /api/metrics/history", h.HandleHistory)
	mux.HandleFunc("GET /api/metrics/stream", h.HandleStream)
	mux.HandleFunc("GET /api/alerts", h.HandleAlerts)

	exe, _ := os.Executable()
	uiDir := filepath.Join(filepath.Dir(exe), "..", "ui")
	mux.Handle("GET /", http.FileServer(http.Dir(uiDir)))

	handler := corsMiddleware(logMiddleware(mux))

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		log.Println("shutting down, saving state...")
		store.Save()
		os.Exit(0)
	}()

	addr := ":8080"
	if v := os.Getenv("SYSGUARD_PORT"); v != "" {
		addr = ":" + v
	}
	log.Println("SysGuard API running on " + addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatal(err)
	}
}
