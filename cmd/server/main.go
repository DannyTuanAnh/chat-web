package main

import (
	"log"
	"net/http"

	"chatwebsocket/internal/config"
	"chatwebsocket/internal/db"
	"chatwebsocket/internal/router"
)

func main() {
	// Load config
	cfg := config.Load()

	// Init DB
	database, err := db.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("❌ DB connect failed: %v", err)
	}
	defer database.Close()

	// Router (HTTP + WebSocket)
	r := router.Setup(database, cfg)

	// Run server
	addr := "0.0.0.0:" + cfg.Port
	log.Printf("🚀 Server is running at http://%s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("❌ Server failed: %v", err)
	}
}
