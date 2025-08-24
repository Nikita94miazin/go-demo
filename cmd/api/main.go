// Package main Catalog API.
//
// @title           Catalog API
// @version         1.0
// @description     Demo Catalog API with Gin + Ent + Atlas.
// @BasePath        /api/v1
// @schemes         http
//
// @securityDefinitions.apikey BearerAuth
// @in              header
// @name            Authorization
// @description     Format: Bearer <token>
package main

import (
	"log"

	"go-demo/internal/config"
	"go-demo/internal/db"
	httpapi "go-demo/internal/http"
)

func main() {
	// Load env config
	config.Load()

	client, err := db.NewClient()
	if err != nil {
		log.Fatalf("db init failed: %v", err)
	}
	defer client.Close()

	r := httpapi.AppRouter(client)
	if err := r.Run(config.Cfg.AppPort); err != nil {
		log.Fatal(err)
	}
}
