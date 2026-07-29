package handlers
 
import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
 
	"github.com/go-chi/chi/v5"
 
	"github.com/dmitrygorskikh/go-musthave-metrics-tpl/internal/logger"
	"github.com/dmitrygorskikh/go-musthave-metrics-tpl/internal/model"
)

type Repository interface {
	UpdateGauge(name string, value float64)
	UpdateCounter(name string, value int64)
	Gauge(name string) (float64, bool)
	Counter(name string) (int64, bool)
	Gauges() map[string]float64
	Counters() map[string]int64
}
 
type Handler struct {
	repo Repository
}
 
func New(repo Repository) *Handler {
	return &Handler{repo: repo}
}

func NewRouter(repo Repository) chi.Router {
	h := New(repo)
 
	r := chi.NewRouter()
	r.Use(logger.RequestLogger)
	r.Get("/", h.List)
 
	r.Post("/update/", h.UpdateJSON)
	r.Post("/value/", h.ValueJSON)
 
	r.Post("/update/{type}/{name}/{value}", h.Update)
	r.Get("/value/{type}/{name}", h.Value)
	return r
}

func (h *Handler) UpdateJSON(w http.ResponseWriter, r *http.Request) {
	var m model.Metrics
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if m.ID == "" {
		http.Error(w, "metric id required", http.StatusNotFound)
		return
	}
 
	switch m.MType {
	case "gauge":
		if m.Value == nil {
			http.Error(w, "value required", http.StatusBadRequest)
			return
		}
		h.repo.UpdateGauge(m.ID, *m.Value)
		cur, _ := h.repo.Gauge(m.ID)
		m.Value = &cur
 
	case "counter":
		if m.Delta == nil {
			http.Error(w, "delta required", http.StatusBadRequest)
			return
		}
		h.repo.UpdateCounter(m.ID, *m.Delta)
		cur, _ := h.repo.Counter(m.ID)
		m.Delta = &cur
 
	default:
		http.Error(w, "unknown metric type", http.StatusBadRequest)
		return
	}
 
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(m)
}

func (h *Handler) ValueJSON(w http.ResponseWriter, r *http.Request) {
	var m model.Metrics
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
 
	switch m.MType {
	case "gauge":
		v, ok := h.repo.Gauge(m.ID)
		if !ok {
			http.Error(w, "metric not found", http.StatusNotFound)
			return
		}
		m.Value = &v
 
	case "counter":
		v, ok := h.repo.Counter(m.ID)
		if !ok {
			http.Error(w, "metric not found", http.StatusNotFound)
			return
		}
		m.Delta = &v
 
	default:
		http.Error(w, "unknown metric type", http.StatusBadRequest)
		return
	}
 
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(m)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	metricType := chi.URLParam(r, "type")
	name := chi.URLParam(r, "name")
	rawValue := chi.URLParam(r, "value")
 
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

func (h *Handler) Value(w http.ResponseWriter, r *http.Request) {
	metricType := chi.URLParam(r, "type")
	name := chi.URLParam(r, "name")
 
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
 
	switch metricType {
	case "gauge":
		v, ok := h.repo.Gauge(name)
		if !ok {
			http.Error(w, "metric not found", http.StatusNotFound)
			return
		}
		fmt.Fprint(w, strconv.FormatFloat(v, 'f', -1, 64))
 
	case "counter":
		v, ok := h.repo.Counter(name)
		if !ok {
			http.Error(w, "metric not found", http.StatusNotFound)
			return
		}
		fmt.Fprint(w, strconv.FormatInt(v, 10))
 
	default:
		http.Error(w, "unknown metric type", http.StatusBadRequest)
	}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
 
	fmt.Fprintln(w, "<html><body><h1>Метрики</h1><ul>")
	for name, v := range h.repo.Gauges() {
		fmt.Fprintf(w, "<li>%s: %s</li>", name, strconv.FormatFloat(v, 'f', -1, 64))
	}
	for name, v := range h.repo.Counters() {
		fmt.Fprintf(w, "<li>%s: %d</li>", name, v)
	}
	fmt.Fprintln(w, "</ul></body></html>")
}