package main
 
import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"runtime"
	"testing"

	"github.com/dmitrygorskikh/go-musthave-metrics-tpl/internal/model"
)
 
func TestCollectGauges(t *testing.T) {
	var m runtime.MemStats
	gauges := collectGauges(&m)
 
	required := []string{"Alloc", "HeapAlloc", "Sys", "TotalAlloc", "RandomValue"}
	for _, name := range required {
		if _, ok := gauges[name]; !ok {
			t.Errorf("метрика %q не собрана", name)
		}
	}
 
	if len(gauges) != 28 {
		t.Errorf("собрано %d метрик, хотим 28", len(gauges))
	}
}
 
func TestSendMetric(t *testing.T) {
	var gotMethod, gotPath, gotCT string
	var gotBody model.Metrics

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotCT = r.Header.Get("Content-Type")
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	serverAddr = server.URL

	client := &http.Client{}
	delta := int64(5)
	m := model.Metrics{ID: "PollCount", MType: "counter", Delta: &delta}
	if err := sendMetric(client, m); err != nil {
		t.Fatalf("sendMetric вернул ошибку: %v", err)
	}

	if gotMethod != http.MethodPost {
		t.Errorf("метод = %s, хотим POST", gotMethod)
	}
	if gotPath != "/update/" {
		t.Errorf("путь = %s, хотим /update/", gotPath)
	}
	if gotCT != "application/json" {
		t.Errorf("Content-Type = %s, хотим application/json", gotCT)
	}
	if gotBody.ID != "PollCount" || gotBody.MType != "counter" {
		t.Errorf("тело = %+v, хотим ID=PollCount MType=counter", gotBody)
	}
	if gotBody.Delta == nil || *gotBody.Delta != 5 {
		t.Errorf("Delta = %v, хотим 5", gotBody.Delta)
	}
}