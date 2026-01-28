package skiplist

import (
	"fmt"
	"testing"
)

func BenchmarkPut(b *testing.B) {
	for _, size := range []int{1000, 10000, 100000} {
		b.Run(fmt.Sprintf("N=%d", size), func(b *testing.B) {
			s := New(1)

			for i := 0; i < size; i++ {
				key := []byte(fmt.Sprintf("key_%d", i))
				value := []byte(fmt.Sprintf("value_%d", i))
				s.Put(key, value)
			}

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				key := []byte(fmt.Sprintf("newkey_%06d", i%size))
				value := []byte(fmt.Sprintf("newvalue_%06d", i%size))
				s.Put(key, value)
			}
		})
	}
}

func BenchmarkGet(b *testing.B) {
	for _, size := range []int{1000, 10000, 100000} {
		b.Run(fmt.Sprintf("N=%d", size), func(b *testing.B) {
			s := New(1)

			keys := make([][]byte, size)
			for i := 0; i < size; i++ {
				key := []byte(fmt.Sprintf("key_%06d", i))
				value := []byte(fmt.Sprintf("value_%06d", i))
				s.Put(key, value)
				keys[i] = key
			}

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				s.Get(keys[i%size])
			}
		})
	}
}

func BenchmarkDelete(b *testing.B) {
	for _, size := range []int{1000, 10000, 100000} {
		b.Run(fmt.Sprintf("N=%d", size), func(b *testing.B) {
			s := New(1)

			keys := make([][]byte, size)
			for i := 0; i < size; i++ {
				key := []byte(fmt.Sprintf("key_%06d", i))
				value := []byte(fmt.Sprintf("value_%06d", i))
				s.Put(key, value)
				keys[i] = key
			}

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				s.Delete(keys[i%size])
			}
		})
	}
}
