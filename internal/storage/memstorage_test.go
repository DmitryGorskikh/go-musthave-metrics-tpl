package storage
 
import "testing"
 
func TestMemStorage_Gauge(t *testing.T) {
	s := NewMemStorage()
 
	s.UpdateGauge("temp", 1.5)
	s.UpdateGauge("temp", 2.5)
 
	got, ok := s.Gauge("temp")
	if !ok {
		t.Fatal("метрика temp не найдена")
	}
	if got != 2.5 {
		t.Errorf("gauge temp = %v, хотим 2.5 (замещение)", got)
	}
}
 
func TestMemStorage_Counter(t *testing.T) {
	s := NewMemStorage()
 
	s.UpdateCounter("hits", 3)
	s.UpdateCounter("hits", 4) // 3 + 4 = 7
 
	got, ok := s.Counter("hits")
	if !ok {
		t.Fatal("счётчик hits не найден")
	}
	if got != 7 {
		t.Errorf("counter hits = %v, хотим 7 (сложение)", got)
	}
}
 
func TestMemStorage_Missing(t *testing.T) {
	s := NewMemStorage()
 
	if _, ok := s.Gauge("nope"); ok {
		t.Error("ожидали ok=false для несуществующей метрики")
	}
}