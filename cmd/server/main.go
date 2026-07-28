package main

import (
	"flag"
	"net/http"

	"github.com/dmitrygorskikh/go-musthave-metrics-tpl/internal/handlers"
	"github.com/dmitrygorskikh/go-musthave-metrics-tpl/internal/storage"
)
 
func main() {
	addr := flag.String("a", "localhost:8080", "адрес запуска HTTP-сервера")
	flag.Parse()

	store := storage.NewMemStorage()
	router := handlers.NewRouter(store)
 
	if err := http.ListenAndServe(*addr, router); err != nil {
		panic(err)
	}
}
