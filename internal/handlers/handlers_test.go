package handlers
 
import (
	"net/http"
	"net/http/httptest"
	"testing"
)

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
 
func (m *mockRepo) UpdateGauge(name string, value float64)   { m.gauges[name] = value }
func (m *mockRepo) UpdateCounter(name string, value int64)   { m.counters[name] += value }
 
var _ Repository = (*mockRepo)(nil)
 
func TestHandler_Update_StatusCodes(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
	}{
		{"gauge ок", http.MethodPost, "/update/gauge/Alloc/12.5", http.StatusOK},
		{"counter ок", http.MethodPost, "/update/counter/PollCount/5", http.StatusOK},
		{"без имени метрики", http.MethodPost, "/update/gauge/", http.StatusNotFound},
		{"кривое значение gauge", http.MethodPost, "/update/gauge/x/abc", http.StatusBadRequest},
		{"неизвестный тип", http.MethodPost, "/update/weird/x/1", http.StatusBadRequest},
		{"метод не POST", http.MethodGet, "/update/gauge/x/1", http.StatusMethodNotAllowed},
	}
 
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := New(newMockRepo())
 
			request := httptest.NewRequest(tt.method, tt.path, nil)
			recorder := httptest.NewRecorder()
 
			h.Update(recorder, request)
 
			result := recorder.Result()
			defer result.Body.Close()
 
			if result.StatusCode != tt.wantStatus {
				t.Errorf("код = %d, хотим %d", result.StatusCode, tt.wantStatus)
			}
		})
	}
}

func TestHandler_Update_StoresValue(t *testing.T) {
	repo := newMockRepo()
	h := New(repo)
 
	request := httptest.NewRequest(http.MethodPost, "/update/gauge/Alloc/42.5", nil)
	recorder := httptest.NewRecorder()
 
	h.Update(recorder, request)
 
	got, ok := repo.gauges["Alloc"]
	if !ok {
		t.Fatal("метрика Alloc не была сохранена в хранилище")
	}
	if got != 42.5 {
		t.Errorf("сохранённое значение = %v, хотим 42.5", got)
	}
}