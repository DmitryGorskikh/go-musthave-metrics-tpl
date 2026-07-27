package handlers
 
import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)
 
// mockRepo — мок, реализующий весь интерфейс Repository.
type mockRepo struct {
	gauges   map[string]float64
	counters map[string]int64
}
 
func newMockRepo() *mockRepo {
	return &mockRepo{
		gauges:   make(map[string]float64),
		counters: make(map[string]int64),
	}
}
 
func (m *mockRepo) UpdateGauge(name string, value float64) { m.gauges[name] = value }
func (m *mockRepo) UpdateCounter(name string, value int64) { m.counters[name] += value }
func (m *mockRepo) Gauge(name string) (float64, bool)      { v, ok := m.gauges[name]; return v, ok }
func (m *mockRepo) Counter(name string) (int64, bool)      { v, ok := m.counters[name]; return v, ok }
func (m *mockRepo) Gauges() map[string]float64             { return m.gauges }
func (m *mockRepo) Counters() map[string]int64             { return m.counters }
 
var _ Repository = (*mockRepo)(nil)
 
func TestUpdate(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
	}{
		{"gauge ок", http.MethodPost, "/update/gauge/Alloc/12.5", http.StatusOK},
		{"counter ок", http.MethodPost, "/update/counter/PollCount/5", http.StatusOK},
		{"кривое значение", http.MethodPost, "/update/gauge/x/abc", http.StatusBadRequest},
		{"неизвестный тип", http.MethodPost, "/update/weird/x/1", http.StatusBadRequest},
		{"без имени → 404 (chi не матчит маршрут)", http.MethodPost, "/update/gauge/", http.StatusNotFound},
		{"не POST → 405", http.MethodGet, "/update/gauge/x/1", http.StatusMethodNotAllowed},
	}
 
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := NewRouter(newMockRepo())
 
			request := httptest.NewRequest(tt.method, tt.path, nil)
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, request)
 
			result := recorder.Result()
			defer result.Body.Close()
 
			if result.StatusCode != tt.wantStatus {
				t.Errorf("код = %d, хотим %d", result.StatusCode, tt.wantStatus)
			}
		})
	}
}
 
func TestValue(t *testing.T) {
	repo := newMockRepo()
	repo.gauges["Alloc"] = 42.5
	router := NewRouter(repo)
 
	// известная метрика → 200 и её значение в теле
	request := httptest.NewRequest(http.MethodGet, "/value/gauge/Alloc", nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
 
	result := recorder.Result()
	defer result.Body.Close()
 
	if result.StatusCode != http.StatusOK {
		t.Fatalf("код = %d, хотим 200", result.StatusCode)
	}
	body, _ := io.ReadAll(result.Body)
	if strings.TrimSpace(string(body)) != "42.5" {
		t.Errorf("тело = %q, хотим 42.5", string(body))
	}
 
	// неизвестная метрика → 404
	request = httptest.NewRequest(http.MethodGet, "/value/gauge/Unknown", nil)
	recorder = httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
 
	if recorder.Result().StatusCode != http.StatusNotFound {
		t.Errorf("для неизвестной метрики код = %d, хотим 404", recorder.Result().StatusCode)
	}
}
 
func TestList(t *testing.T) {
	repo := newMockRepo()
	repo.gauges["Alloc"] = 1.5
	repo.counters["PollCount"] = 3
	router := NewRouter(repo)
 
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
 
	result := recorder.Result()
	defer result.Body.Close()
 
	if result.StatusCode != http.StatusOK {
		t.Fatalf("код = %d, хотим 200", result.StatusCode)
	}
	body, _ := io.ReadAll(result.Body)
	html := string(body)
	if !strings.Contains(html, "Alloc") || !strings.Contains(html, "PollCount") {
		t.Errorf("в HTML нет ожидаемых метрик: %s", html)
	}
}