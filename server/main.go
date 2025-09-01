// Command gokeeper-server starts the GoKeeper HTTP server.
package main

import (
	"kosyrevsasha/gokeeper/server/config"
	"kosyrevsasha/gokeeper/server/router"
	"kosyrevsasha/gokeeper/server/storage"
	"log"
	"net/http"
	"os"
)

func main() {
	db, err := storage.Connect()
	if err != nil {
		log.Fatalf("DB connection error: %v", err)
	}
	defer db.Close()
	cfg := config.Parse()
	r := router.NewRouter(db, cfg)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Server running on port %s", port)
	http.ListenAndServe(":"+port, r)
}
