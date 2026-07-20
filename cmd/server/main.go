package main

import (
	"flag"
	"log"
	"net/http"

	"ReGeocodeCN/internal/api"
	"ReGeocodeCN/internal/config"
	"ReGeocodeCN/internal/service"
)

func main() {
	configPath := flag.String("config", "application.yml", "path to config file")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	svc, err := service.New(cfg)
	if err != nil {
		log.Fatalf("init service: %v", err)
	}

	addr := cfg.ServerAddress()
	log.Printf("reverse geocode service listening on %s", addr)
	if err := http.ListenAndServe(addr, api.NewHandler(svc)); err != nil {
		log.Fatalf("server exited: %v", err)
	}
}
