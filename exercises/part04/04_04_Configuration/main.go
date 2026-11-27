// Exercise 4.4: Configuration
//
// Run with:  go run .
//
//	APP_ENV=production PORT=9000 go run .
//	go run . -env staging -addr :9090
//	(In PowerShell: $env:APP_ENV = "production"; go run .)
//
// Test with: go test
//
// You do not need to change this file.
package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	cfg, err := loadConfig(os.Args[1:], os.Getenv)
	if err != nil {
		log.Fatal(err)
	}

	app := newApplication(cfg)
	log.Printf("Environment %q, database %q", cfg.Env, cfg.DBPath)
	log.Printf("Listening on %s", cfg.Addr)
	log.Fatal(http.ListenAndServe(cfg.Addr, app.routes()))
}
