package main
 
import (
	"flag"
	"os"
	"fmt"
	"math/rand"
	"net/http"
	"runtime"
	"strconv"
	"time"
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

func sendMetric(client *http.Client, mType, name, value string) error {
	url := fmt.Sprintf("%s/update/%s/%s/%s", serverAddr, mType, name, value)
 
	req, err := http.NewRequest(http.MethodPost, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "text/plain")
 
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	return resp.Body.Close()
}
 
func main() {
	addr := flag.String("a", "localhost:8080", "адрес HTTP-сервера")
	reportSec := flag.Int("r", 10, "интервал отправки метрик, сек")
	pollSec := flag.Int("p", 2, "интервал опроса метрик, cek")
	flag.Parse()

	address := *addr
	report := *reportSec
	poll := *pollSec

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

	serverAddr = "http://" + address

	pollInterval := time.Duration(poll) * time.Second
	reportInterval := time.Duration(report) * time.Second

	var memStats runtime.MemStats
	client := &http.Client{}
 
	var pollCount int64
	var gauges map[string]float64
 
	lastReport := time.Now()
 
	for {
		time.Sleep(pollInterval)
 
		gauges = collectGauges(&memStats)
		pollCount++
 
		if time.Since(lastReport) >= reportInterval {
			for name, v := range gauges {
				value := strconv.FormatFloat(v, 'f', -1, 64)
				if err := sendMetric(client, "gauge", name, value); err != nil {
					fmt.Println("ошибка отправки gauge:", err)
				}
			}
			pc := strconv.FormatInt(pollCount, 10)
			if err := sendMetric(client, "counter", "PollCount", pc); err != nil {
				fmt.Println("ошибка отправки counter:", err)
			}
 
			lastReport = time.Now()
			fmt.Printf("метрики отправлены, PollCount=%d\n", pollCount)
		}
	}}