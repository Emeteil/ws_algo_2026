package lsmstore


import (
	"context"
	"errors"

	"kvschool/internal/kv"
	"kvschool/internal/lsm"
)

// ErrNotImplemented используется в заготовке практики второго дня.
var ErrNotImplemented = errors.New("lsmstore: функция не реализована")

// Store — KV поверх LSM.
// В практической реализации вам нужно использовать пакеты internal/lsm, internal/sstable, internal/wal.
type Store struct{
	engine *lsm.Engine
}

type Options struct {
	Dir string
}

func Open(opts Options) (*Store, error) {
	engine, err := lsm.Open(lsm.Options{
		Dir:                    opts.Dir,
		MemtableFlushThreshold: 1024 * 1024,
	})
	if err != nil {
		return nil, err
	}
	return &Store{engine: engine}, nil
}

func (s *Store) Put(_ context.Context, key []byte, value []byte) error {
	return s.engine.Put(context.Background(), key, value)
}

func (s *Store) Get(_ context.Context, key []byte) ([]byte, error) {
	return s.engine.Get(context.Background(), key)
}

func (s *Store) Delete(_ context.Context, key []byte) error {
	return s.engine.Delete(context.Background(), key)
}

func (s *Store) Scan(_ context.Context, start []byte, end []byte) (kv.Iterator, error) {
	return s.engine.Scan(context.Background(), start, end)
}

func (s *Store) Close() error {
	return s.engine.Close()
}
var _ kv.Store = (*Store)(nil)