package main

import (
	"log"
	"net/http"
	"os"

	"github.com/dark-ai-factory/lightsout-demo/catalog"
)

func main() {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	log.Printf("catalog listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, catalog.Handler()))
}
