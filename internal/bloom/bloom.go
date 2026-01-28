package bloom

import "errors"

// ErrNotImplemented используется в заготовке практики третьего дня.
var ErrNotImplemented = errors.New("bloom: функция не реализована")

// Filter — вероятностный фильтр Блума ("Охранник диска").
// Позволяет мгновенно сказать "НЕТ, ключа здесь нет" с вероятностью 100%.
// Если говорит "ВОЗМОЖНО ЕСТЬ", придется проверять диск.
type Filter struct {
	size  uint64
	hashs uint8
	arr   []byte
}

// New создает новый фильтр.
// size (m) — размер битового массива.
// hashes (k) — количество хеш-функций.
func New(size uint64, hashes uint8) *Filter {
	return &Filter{
		size:  size,
		hashs: hashes,
		arr:   make([]byte, (size+7)/8),
	}
}

// Add добавляет ключ в фильтр.
func (f *Filter) Add(key []byte) error {
	for i := 0; i < int(f.hashs); i++ {
		keyHash := f.hash(key, i)
		byteIndex := keyHash / 8
		bitIndex := keyHash % 8
		f.arr[byteIndex] |= 1 << bitIndex
	}
	return nil
}

func (f *Filter) hash(key []byte, j int) int {
	result := 0
	for i := 0; i < len(key); i++ {
		result += int(key[i]) * (j + 1)
	}
	return result % int(f.size)
}

// MayContain проверяет наличие ключа.
// Возвращает false, если ключа точно нет.
// Возвращает true, если ключ возможно есть (или произошел false positive).
func (f *Filter) MayContain(key []byte) (bool, error) {
	for i := 0; i < int(f.hashs); i++ {
		keyHash := f.hash(key, i)
		byteIndex := keyHash / 8
		bitIndex := keyHash % 8
		if f.arr[byteIndex]&(1<<bitIndex) == 0 {
			return false, nil
		}
	}
	return true, nil
}
