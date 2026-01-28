package skiplist

import (
	"bytes"
	"errors"
	"math/rand"
)

// ErrNotFound означает отсутствие ключа (IMSI).
var ErrNotFound = errors.New("skiplist: ключ не найден")

// ErrNotImplemented используется в заготовке практики первого дня.
var ErrNotImplemented = errors.New("skiplist: функция не реализована")

// Iterator — упорядоченная итерация по диапазону ключей (Range Scan).
// В HLR используется для выгрузки абонентов по префиксу IMSI.
type Iterator interface {
	Next() (key, value []byte, ok bool, err error)
	Close() error
}

type iterator struct {
	skiplist *SkipList
	current  *node
	start    []byte
	end      []byte
}

func (it *iterator) Next() (key, value []byte, ok bool, err error) {
	if it.current == nil {
		return nil, nil, false, nil
	}

	if it.end != nil && bytes.Compare(it.current.key, it.end) >= 0 {
		return nil, nil, false, nil
	}

	key = it.current.key
	value = it.current.value
	ok = true

	it.current = it.current.next[0]

	return key, value, ok, nil
}

func (it *iterator) Close() error { return nil }

// SkipList — In-Memory движок для HLR.
// Обеспечивает O(log N) на чтение/запись и упорядоченный доступ.
//
// В практической реализации вам нужно хранить:
// - ключи/значения как []byte
// - уровни (forward pointers)
// - генератор уровней с фиксируемым seed (для детерминизма тестов)
type SkipList struct {
	head     *node
	maxLevel int
	rand     rand.Rand
	p        float64
}

type node struct {
	key   []byte
	value []byte
	next  []*node
}

func generateLevel(rng rand.Rand, p float64) int {
	level := 0

	for {
		if rng.Intn((int)(1/p)) == 1 { // при необходимости можно ограничить максимальный уровень тут, тогда в New лучше сразу сафиксировать максимальный уровень
			level++
		} else {
			break
		}
	}

	return level
}

// New создаёт SkipList. seed требуется для детерминируемых тестов (воспроизводимость поведения при ошибках).
func New(seed int64) *SkipList {
	rng := *rand.New(rand.NewSource(seed))
	p := 0.5
	level := generateLevel(rng, p) * 2 // умножение на 2 для уменьшения алокаций в начале | можно также зафиксировать уровень
	return &SkipList{
		head: &node{
			key:  nil,
			next: make([]*node, level+1),
		},
		maxLevel: level,
		rand:     rng,
		p:        p,
	}
}

func (s *SkipList) Put(key, value []byte) error {
	newPoints := make([]*node, s.maxLevel+1)
	current := s.head

	for i := s.maxLevel; i >= 0; i-- {
		for current.next[i] != nil && bytes.Compare(current.next[i].key, key) < 0 {
			current = current.next[i]
		}
		newPoints[i] = current
	}

	current = current.next[0]

	if current == nil || !bytes.Equal(current.key, key) { // bytes.Compare(current.key, key) == 0 аналогично
		level := generateLevel(s.rand, s.p)
		if level > s.maxLevel {
			extendedPoints := make([]*node, level+1)
			copy(extendedPoints, newPoints)

			for i := s.maxLevel + 1; i <= level; i++ {
				extendedPoints[i] = s.head
			}
			newPoints = extendedPoints

			newHeadNext := make([]*node, level+1)
			copy(newHeadNext, s.head.next)
			s.head.next = newHeadNext

			s.maxLevel = level
		}

		newNode := &node{
			key:   key,
			value: value,
			next:  make([]*node, level+1),
		}
		for i := 0; i <= level; i++ {
			newNode.next[i] = newPoints[i].next[i]
			newPoints[i].next[i] = newNode
		}
	} else {
		current.value = value
	}

	return nil
}

func (s *SkipList) Get(key []byte) ([]byte, error) {
	current := s.head

	for i := s.maxLevel; i >= 0; i-- {
		for current.next[i] != nil && bytes.Compare(current.next[i].key, key) < 0 {
			current = current.next[i]
		}
	}

	current = current.next[0]

	if current != nil && bytes.Equal(current.key, key) { // bytes.Compare(current.key, key) == 0 аналогично
		return current.value, nil
	}

	return nil, ErrNotFound
}

func (s *SkipList) Delete(key []byte) error {
	newPoints := make([]*node, s.maxLevel+1)
	current := s.head

	for i := s.maxLevel; i >= 0; i-- {
		for current.next[i] != nil && bytes.Compare(current.next[i].key, key) < 0 {
			current = current.next[i]
		}
		newPoints[i] = current
	}

	current = current.next[0]

	if current != nil && bytes.Equal(current.key, key) { // bytes.Compare(current.key, key) == 0 аналогично
		for i := 0; i <= s.maxLevel; i++ {
			if newPoints[i].next[i] != current {
				break
			}
			newPoints[i].next[i] = current.next[i]
		}
		return nil
	}

	return nil
}

// Scan возвращает итератор по диапазону [start, end).
// Если start == nil, считается -∞ (начало списка).
// Если end == nil, считается +∞ (конец списка).
func (s *SkipList) Scan(start, end []byte) (Iterator, error) {
	if s.head == nil {
		return nil, ErrNotFound
	}

	current := s.head
	for i := s.maxLevel; i >= 0; i-- {
		for current.next[i] != nil && (start == nil || bytes.Compare(current.next[i].key, start) < 0) {
			current = current.next[i]
		}
	}

	current = current.next[0]

	return &iterator{
		skiplist: s,
		current:  current,
		start:    start,
		end:      end,
	}, nil
}
