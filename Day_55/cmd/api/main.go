package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"addis-eats-api/internal/menu"
	"addis-eats-api/internal/order"
)

type application struct {
	logger *log.Logger
	dishes menu.DishReader
	orders order.Store
}

func main() {
	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)

	addr := os.Getenv("API_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	app := &application{
		logger: logger,
		dishes: menu.NewMemoryStore(),
		orders: order.NewMemoryStore(),
	}

	srv := &http.Server{
		Addr:         addr,
		Handler:      app.routes(),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  time.Minute,
	}

	logger.Printf("starting server on %s", addr)

	if err := srv.ListenAndServe(); err != nil {
		logger.Fatal(err)
	}
}
