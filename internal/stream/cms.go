package stream

import (
	"errors"
)

// ErrNotImplemented используется в заготовке практики третьего дня.
var ErrNotImplemented = errors.New("stream: функция не реализована")

// CountMinSketch — структура для поиска Top-Talkers (частых элементов).
// Использует фиксированный объем памяти (w * d счетчиков), чтобы считать трафик миллионов абонентов.
type CountMinSketch struct {
	w   uint32
	d   uint32
	arr []uint64
}

func (c *CountMinSketch) hash(key []byte, j int) int {
	result := 0
	for i := 0; i < len(key); i++ {
		result += int(key[i]) * (j + 1)
	}
	return result % int(c.w)
}

// NewCountMinSketch создает скетч.
// width (w) — ширина таблицы (больше ширина -> меньше коллизий).
// depth (d) — количество хеш-функций (больше глубина -> выше точность).
func NewCountMinSketch(width, depth, _ uint32) *CountMinSketch {
	return &CountMinSketch{
		w:   width,
		d:   depth,
		arr: make([]uint64, width),
	}
}

// Add увеличивает счетчик для ключа (например, +1 байт трафика).
func (c *CountMinSketch) Add(key []byte) error {
	for i := 0; i < int(c.d); i++ {
		c.arr[c.hash(key, i)]++
	}
	return nil
}

// Estimate возвращает примерную частоту ключа.
// Гарантия: Estimate >= TrueCount (никогда не занижает).
func (c *CountMinSketch) Estimate(key []byte) (uint64, error) {
	var sum uint64 = 0
	for i := 0; i < int(c.d); i++ {
		sum += c.arr[c.hash(key, i)]
	}
	return sum / uint64(c.d), nil
}
