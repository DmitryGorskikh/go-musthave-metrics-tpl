package main
 
import (
	"net/http"

	"github.com/dmitrygorskikh/go-musthave-metrics-tpl/internal/handlers"
	"github.com/dmitrygorskikh/go-musthave-metrics-tpl/internal/storage"
)
 
func main() {
	// собираем зависимости: хранилище → хендлер
	store := storage.NewMemStorage()
	h := handlers.New(store)
 
	mux := http.NewServeMux()
	mux.HandleFunc("/update/", h.Update)
 
	if err := http.ListenAndServe(":8080", mux); err != nil {
		panic(err)
	}
}
