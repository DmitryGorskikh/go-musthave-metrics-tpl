package main

import (
	"flag"
	"net/http"
	"os"

	"github.com/dmitrygorskikh/go-musthave-metrics-tpl/internal/handlers"
	"github.com/dmitrygorskikh/go-musthave-metrics-tpl/internal/logger"
	"github.com/dmitrygorskikh/go-musthave-metrics-tpl/internal/storage"
)

func main() {
	addr := flag.String("a", "localhost:8080", "адрес запуска HTTP-сервера")
	flag.Parse()

	address := *addr
	if v := os.Getenv("ADDRESS"); v != "" {
		address = v
	}

	if err := logger.Initialize(); err != nil {
		panic(err)
	}

	store := storage.NewMemStorage()
	router := handlers.NewRouter(store)

	if err := http.ListenAndServe(address, router); err != nil {
		panic(err)
	}
}