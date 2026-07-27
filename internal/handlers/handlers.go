package handlers
 
import (
	"net/http"
	"strconv"
	"strings"
)
 
type Repository interface {
	UpdateGauge(name string, value float64)
	UpdateCounter(name string, value int64)
}
 
type Handler struct {
	repo Repository
}
 
func New(repo Repository) *Handler {
	return &Handler{repo: repo}
}
 
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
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
		h.repo.UpdateGauge(name, value)
 
	case "counter":
		value, err := strconv.ParseInt(rawValue, 10, 64)
		if err != nil {
			http.Error(w, "invalid counter value", http.StatusBadRequest)
			return
		}
		h.repo.UpdateCounter(name, value)
 
	default:
		http.Error(w, "unknown metric type", http.StatusBadRequest)
		return
	}
 
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
}