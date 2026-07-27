package storage
 
import "sync"
 
// MemStorage — хранилище метрик в памяти.
// mu защищает мапы: агент шлёт метрики параллельно, каждый HTTP-запрос
// обрабатывается в своей горутине, поэтому доступ к мапам синхронизируем.
type MemStorage struct {
	mu       sync.Mutex
	gauges   map[string]float64
	counters map[string]int64
}
 
// NewMemStorage — конструктор. Мапы инициализируем через make.
func NewMemStorage() *MemStorage {
	return &MemStorage{
		gauges:   make(map[string]float64),
		counters: make(map[string]int64),
	}
}
 
// UpdateGauge — новое значение замещает старое.
func (s *MemStorage) UpdateGauge(name string, value float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.gauges[name] = value
}
 
// UpdateCounter — новое значение прибавляется к старому.
func (s *MemStorage) UpdateCounter(name string, value int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.counters[name] += value
}
 
// Gauge возвращает значение gauge-метрики и признак её наличия.
func (s *MemStorage) Gauge(name string) (float64, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.gauges[name]
	return v, ok
}
 
// Counter возвращает значение counter-метрики и признак её наличия.
func (s *MemStorage) Counter(name string) (int64, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.counters[name]
	return v, ok
}
 
// Gauges возвращает КОПИЮ всех gauge-метрик.
// Копию — чтобы вызывающий код итерировал безопасно, пока другая
// горутина пишет в оригинальную мапу (иначе гонка данных).
func (s *MemStorage) Gauges() map[string]float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[string]float64, len(s.gauges))
	for k, v := range s.gauges {
		out[k] = v
	}
	return out
}
 
// Counters возвращает КОПИЮ всех counter-метрик.
func (s *MemStorage) Counters() map[string]int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[string]int64, len(s.counters))
	for k, v := range s.counters {
		out[k] = v
	}
	return out
}