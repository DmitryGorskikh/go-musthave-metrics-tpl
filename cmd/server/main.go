package main
 
import (
	"net/http"

	"github.com/dmitrygorskikh/go-musthave-metrics-tpl/internal/handlers"
	"github.com/dmitrygorskikh/go-musthave-metrics-tpl/internal/storage"
)
 
func main() {
	store := storage.NewMemStorage()
	router := handlers.NewRouter(store)
 
	if err := http.ListenAndServe(":8080", router); err != nil {
		panic(err)
	}
}
