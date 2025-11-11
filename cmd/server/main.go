package main

import (
	"log"
	"net/http"

	"github.com/pbutarbutar/api-challenge/internal/backend"
	"github.com/pbutarbutar/api-challenge/internal/config"
	"github.com/pbutarbutar/api-challenge/internal/handlers"
	"github.com/pbutarbutar/api-challenge/internal/httpserver"
)

func main() {
	cfg := config.Load()
	client := backend.New(cfg)
	h := handlers.NewReportHandler(client)

	r := httpserver.Router(h)
	log.Printf("go-service listening on :%s (backend=%s)", cfg.Port, cfg.BackendBaseURL)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, r))
}
