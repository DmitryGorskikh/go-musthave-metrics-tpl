
package main
 
import (
	"net/http"
	"strconv"
	"strings"
)

type Storage interface {
	UpdateGauge(name string, value float64)
	UpdateCounter(name string, value int64)
}

type MemStorage struct {
	gauges   map[string]float64
	counters map[string]int64
}

func NewMemStorage() *MemStorage {
	return &MemStorage{
		gauges:   make(map[string]float64),
		counters: make(map[string]int64),
	}
}

func (s *MemStorage) UpdateGauge(name string, value float64) {
	s.gauges[name] = value
}

func (s *MemStorage) UpdateCounter(name string, value int64) {
	s.counters[name] += value
}


func updateHandler(store Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		path := strings.TrimPrefix(r.URL.Path, "/update/")
		parts := strings.Split(path, "/")

		if len(parts) != 3 || parts[1] == "" {
			http.Error(w, "metric name required", http.StatusNotFound)
			return
		}

		metricType := parts[0]
		name := parts[1]
		rawValue := parts[2]

		switch metricType {
		case "gauge":
			value, err := strconv.ParseFloat(rawValue, 64)
			if err != nil {
				http.Error(w, "invalid gauge value", http.StatusBadRequest)
				return
			}
			store.UpdateGauge(name, value)
		case "counter":
			value, err := strconv.ParseInt(rawValue, 10, 64)
			if err != nil {
				http.Error(w, "invalid counter value", http.StatusBadRequest)
				return
			}
			store.UpdateCounter(name, value)
		default:
			http.Error(w, "unknown metric type", http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
	}
}

func main() {
	store := NewMemStorage()

	mux := http.NewServeMux()
	mux.HandleFunc("/update/", updateHandler(store))

	if err := http.ListenAndServe(":8080", mux); err != nil {
		panic(err)
	}
}