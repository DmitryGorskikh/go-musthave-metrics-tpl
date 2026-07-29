package main
 
import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"fmt"
	"math/rand"
	"net/http"
	"runtime"
	"strconv"
	"time"

	"github.com/dmitrygorskikh/go-musthave-metrics-tpl/internal/model"
)
 
var serverAddr = "http://localhost:8080"

func collectGauges(m *runtime.MemStats) map[string]float64 {
	runtime.ReadMemStats(m)
 
	return map[string]float64{
		"Alloc":         float64(m.Alloc),
		"BuckHashSys":   float64(m.BuckHashSys),
		"Frees":         float64(m.Frees),
		"GCCPUFraction": m.GCCPUFraction,
		"GCSys":         float64(m.GCSys),
		"HeapAlloc":     float64(m.HeapAlloc),
		"HeapIdle":      float64(m.HeapIdle),
		"HeapInuse":     float64(m.HeapInuse),
		"HeapObjects":   float64(m.HeapObjects),
		"HeapReleased":  float64(m.HeapReleased),
		"HeapSys":       float64(m.HeapSys),
		"LastGC":        float64(m.LastGC),
		"Lookups":       float64(m.Lookups),
		"MCacheInuse":   float64(m.MCacheInuse),
		"MCacheSys":     float64(m.MCacheSys),
		"MSpanInuse":    float64(m.MSpanInuse),
		"MSpanSys":      float64(m.MSpanSys),
		"Mallocs":       float64(m.Mallocs),
		"NextGC":        float64(m.NextGC),
		"NumForcedGC":   float64(m.NumForcedGC),
		"NumGC":         float64(m.NumGC),
		"OtherSys":      float64(m.OtherSys),
		"PauseTotalNs":  float64(m.PauseTotalNs),
		"StackInuse":    float64(m.StackInuse),
		"StackSys":      float64(m.StackSys),
		"Sys":           float64(m.Sys),
		"TotalAlloc":    float64(m.TotalAlloc),
		"RandomValue": rand.Float64(),
	}
}

func sendMetric(client *http.Client, m model.Metrics) error {
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
 
	url := serverAddr + "/update/"
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
 
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	return resp.Body.Close()
}
 
func main() {
	// флаги агента; интервалы задаются В СЕКУНДАХ
	addr := flag.String("a", "localhost:8080", "адрес HTTP-сервера")
	reportSec := flag.Int("r", 10, "интервал отправки метрик, сек")
	pollSec := flag.Int("p", 2, "интервал опроса метрик, сек")
	flag.Parse()
 
	// стартуем со значений флагов/дефолтов
	address := *addr
	report := *reportSec
	poll := *pollSec
 
	// переменные окружения имеют приоритет над флагами
	if v := os.Getenv("ADDRESS"); v != "" {
		address = v
	}
	if v := os.Getenv("REPORT_INTERVAL"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			report = n
		}
	}
	if v := os.Getenv("POLL_INTERVAL"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			poll = n
		}
	}
 
	// адрес приходит как host:port — добавляем схему для запросов
	serverAddr = "http://" + address
 
	// секунды → time.Duration
	pollInterval := time.Duration(poll) * time.Second
	reportInterval := time.Duration(report) * time.Second
 
	var memStats runtime.MemStats
	client := &http.Client{}
 
	var pollCount int64
	var gauges map[string]float64
	lastReport := time.Now()
 
	for {
		time.Sleep(pollInterval)
 
		// POLL
		gauges = collectGauges(&memStats)
		pollCount++
 
		// REPORT раз в reportInterval
		if time.Since(lastReport) >= reportInterval {
			for name, v := range gauges {
				val := v // копия, чтобы взять адрес именно этого значения
				m := model.Metrics{ID: name, MType: "gauge", Value: &val}
				if err := sendMetric(client, m); err != nil {
					fmt.Println("ошибка отправки gauge:", err)
				}
			}
 
			delta := pollCount
			m := model.Metrics{ID: "PollCount", MType: "counter", Delta: &delta}
			if err := sendMetric(client, m); err != nil {
				fmt.Println("ошибка отправки counter:", err)
			}
 
			lastReport = time.Now()
			fmt.Printf("метрики отправлены, PollCount=%d\n", pollCount)
		}
	}
}