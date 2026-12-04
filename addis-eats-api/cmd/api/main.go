package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"addis-eats-api/internal/menu"
)

// application holds the dependencies shared by our HTTP handlers.
type application struct {
	logger *log.Logger
	dishes menu.DishReader
}

func main() {
	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)

	addr := os.Getenv("API_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	store := menu.NewMemoryStore()

	app := &application{
		logger: logger,
		dishes: store,
	}

	srv := &http.Server{
		Addr:         addr,
		Handler:      app.routes(),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  time.Minute,
	}

	logger.Printf("starting server on %s", addr)

	err := srv.ListenAndServe()
	if err != nil {
		logger.Fatal(err)
	}
}
