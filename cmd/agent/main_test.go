package main
 
import (
	"net/http"
	"net/http/httptest"
	"runtime"
	"testing"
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
 
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotCT = r.Header.Get("Content-Type")
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
 
	serverAddr = server.URL
 
	client := &http.Client{}
	if err := sendMetric(client, "counter", "PollCount", "5"); err != nil {
		t.Fatalf("sendMetric вернул ошибку: %v", err)
	}
 
	if gotMethod != http.MethodPost {
		t.Errorf("метод = %s, хотим POST", gotMethod)
	}
	if gotPath != "/update/counter/PollCount/5" {
		t.Errorf("путь = %s, хотим /update/counter/PollCount/5", gotPath)
	}
	if gotCT != "text/plain" {
		t.Errorf("Content-Type = %s, хотим text/plain", gotCT)
	}
}