package main

import (
	"log"

	"moneynote/internal/config"
	"moneynote/internal/cron"
	"moneynote/internal/db"
	"moneynote/internal/server"
	"moneynote/internal/service"
)

func main() {
	cfg := config.Load()

	database, err := db.Open(cfg)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	if err := db.Migrate(database); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	if err := db.Seed(database, cfg.BaseCurrency); err != nil {
		log.Fatalf("seed: %v", err)
	}

	secret, err := service.ResolveJWTSecret(database, cfg.JWTSecret)
	if err != nil {
		log.Fatalf("resolve jwt secret: %v", err)
	}
	auth := service.NewAuthService(database, secret, cfg.TokenTTL)

	// Background maintenance: daily net-worth snapshot, recurring txns, FX refresh.
	cron.New(database, cfg.BaseCurrency).Start()

	engine := server.New(cfg, database, auth)
	log.Printf("MoneyNote listening on %s (base currency: %s)", cfg.Addr, cfg.BaseCurrency)
	if err := engine.Run(cfg.Addr); err != nil {
		log.Fatalf("server: %v", err)
	}
}
