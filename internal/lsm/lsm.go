package lsm

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"kvschool/internal/kv"
	"kvschool/internal/skiplist"
	"kvschool/internal/sstable"
	"kvschool/internal/wal"
)

// ErrNotImplemented используется в заготовке практики второго дня.
// var ErrNotImplemented = errors.New("lsm: функция не реализована")

// Options задаёт параметры LSM движка.
type Options struct {
	Dir string // Директория для хранения WAL и SSTables

	// Максимальный размер Memtable перед сбросом на диск (Flush).
	// В телекоме это баланс между памятью и частотой I/O.
	MemtableFlushThreshold int
}

// Engine — основной движок CDR Storage.
// Координирует работу Memtable, WAL и SSTables.
// Отвечает за Compaction (сборку мусора).
type Engine struct {
	mutexMain sync.RWMutex
	memtable  *skiplist.SkipList
	memSize   int
	myWal     *wal.Writer
	sstables  []*sstable.SSTable
	dir       string
	threshold int
}

func Open(opt Options) (*Engine, error) {
	if err := os.MkdirAll(opt.Dir, 0755); err != nil {
		return nil, err
	}

	mem := skiplist.New(time.Now().UnixNano())
	memSize := 0

	walPath := filepath.Join(opt.Dir, "wal.log")

	if _, err := os.Stat(walPath); err == nil {
		reader := wal.NewReader(walPath)
		for {
			rec, ok, err := reader.Next()
			if err != nil {
				reader.Close()
				return nil, err
			}
			if !ok {
				break
			}

			if rec.Type == wal.OpDelete {
				mem.Put(rec.Key, nil)
				memSize += len(rec.Key)
			} else {
				mem.Put(rec.Key, rec.Value)
				memSize += len(rec.Key) + len(rec.Value)
			}
		}
		reader.Close()
	}

	w := wal.NewWriter(walPath)

	var ssts []*sstable.SSTable
	entries, _ := os.ReadDir(opt.Dir)
	var files []string
	for _, entry := range entries {
		if filepath.Ext(entry.Name()) == ".sst" {
			files = append(files, entry.Name())
		}
	}
	sort.Strings(files)

	for _, filename := range files {
		f, err := os.Open(filepath.Join(opt.Dir, filename))
		if err != nil {
			continue
		}
		sst := sstable.NewSSTable(f, 4096)
		if err := sst.BuildSparseIndex(); err != nil {
			f.Close()
			continue
		}
		ssts = append(ssts, sst)
	}

	return &Engine{
		memtable:  mem,
		memSize:   memSize,
		myWal:     w,
		sstables:  ssts,
		dir:       opt.Dir,
		threshold: opt.MemtableFlushThreshold,
	}, nil
}

func (e *Engine) Close() error {
	e.mutexMain.Lock()
	defer e.mutexMain.Unlock()

	if e.myWal != nil {
		e.myWal.Close()
	}
	for _, sst := range e.sstables {
		sst.Close()
	}
	return nil
}

func (e *Engine) Put(ctx context.Context, key, value []byte) error {
	e.mutexMain.Lock()
	defer e.mutexMain.Unlock()

	err := e.myWal.Append(wal.Record{
		Type:  wal.OpPut,
		Key:   key,
		Value: value,
	})
	if err != nil {
		return err
	}

	e.memtable.Put(key, value)
	e.memSize += len(key) + len(value)

	if e.memSize >= e.threshold {
		return e.flush()
	}

	return nil
}

func (e *Engine) Get(ctx context.Context, key []byte) ([]byte, error) {
	e.mutexMain.RLock()
	defer e.mutexMain.RUnlock()

	val, err := e.memtable.Get(key)
	if err == nil {
		if val == nil {
			return nil, kv.ErrNotFound
		}
		return val, nil
	}

	for i := len(e.sstables) - 1; i >= 0; i-- {
		val := e.sstables[i].GetValue(key)
		if val != nil {
			if len(val) == 0 {
				return nil, kv.ErrNotFound
			}
			return val, nil
		}
	}

	return nil, kv.ErrNotFound
}

func (e *Engine) Delete(ctx context.Context, key []byte) error {
	e.mutexMain.Lock()
	defer e.mutexMain.Unlock()

	err := e.myWal.Append(wal.Record{
		Type: wal.OpDelete,
		Key:  key,
	})
	if err != nil {
		return err
	}

	e.memtable.Put(key, nil)
	e.memSize += len(key)

	if e.memSize >= e.threshold {
		return e.flush()
	}
	return nil
}

func (e *Engine) flush() error {
	filename := fmt.Sprintf("sst_%d.sst", time.Now().UnixNano())
	path := filepath.Join(e.dir, filename)

	f, err := os.Create(path)
	if err != nil {
		return err
	}

	var data []sstable.KeyValue
	iter, _ := e.memtable.Scan(nil, nil)
	for {
		k, v, ok, _ := iter.Next()
		if !ok {
			break
		}
		data = append(data, sstable.KeyValue{Key: k, Value: v})
	}

	sst := sstable.NewSSTable(f, 4096)
	if err := sst.WriteBlock(data); err != nil {
		f.Close()
		return err
	}
	f.Sync()

	if err := sst.BuildSparseIndex(); err != nil {
		f.Close()
		return err
	}

	e.sstables = append(e.sstables, sst)

	e.memtable = skiplist.New(time.Now().UnixNano())
	e.memSize = 0

	e.myWal.Close()
	os.Create(filepath.Join(e.dir, "wal.log"))
	e.myWal = wal.NewWriter(filepath.Join(e.dir, "wal.log"))

	return nil
}

func (e *Engine) ForceCompact() error {
	e.mutexMain.Lock()
	defer e.mutexMain.Unlock()
	return e.compact()
}

func (e *Engine) compact() error {
	if len(e.sstables) == 0 {
		return nil
	}

	merged := make(map[string][]byte)

	for _, sst := range e.sstables {
		data, err := sst.Scan()
		if err != nil {
			return err
		}
		for _, kv := range data {
			merged[string(kv.Key)] = kv.Value
		}
	}

	oldSSTables := e.sstables

	filename := fmt.Sprintf("sst_compacted_%d.sst", time.Now().UnixNano())
	path := filepath.Join(e.dir, filename)
	file, err := os.Create(path)
	if err != nil {
		return err
	}

	var keys []string
	for k, v := range merged {
		if v != nil && len(v) > 0 {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)

	var data []sstable.KeyValue
	for _, k := range keys {
		data = append(data, sstable.KeyValue{Key: []byte(k), Value: merged[k]})
	}

	sst := sstable.NewSSTable(file, 4096)
	if err := sst.WriteBlock(data); err != nil {
		file.Close()
		return err
	}
	file.Sync()
	sst.BuildSparseIndex()

	e.sstables = []*sstable.SSTable{sst}

	for _, oldSST := range oldSSTables {
		oldSST.Close()
		os.Remove(oldSST.GetFilename())
	}

	return nil
}

func (e *Engine) Scan(ctx context.Context, start, end []byte) (kv.Iterator, error) {
	e.mutexMain.RLock()
	defer e.mutexMain.RUnlock()

	merged := make(map[string][]byte)

	for _, sst := range e.sstables {
		data, _ := sst.Scan()
		for _, item := range data {
			if (start == nil || bytes.Compare(item.Key, start) >= 0) &&
				(end == nil || bytes.Compare(item.Key, end) < 0) {
				merged[string(item.Key)] = item.Value
			}
		}
	}

	iter, _ := e.memtable.Scan(start, end)
	for {
		k, v, ok, _ := iter.Next()
		if !ok {
			break
		}
		merged[string(k)] = v
	}

	var keys []string
	for k, v := range merged {
		if v != nil && len(v) > 0 {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)

	return &MegaKrytoiIterator{
		keys: keys,
		data: merged,
	}, nil
}

type MegaKrytoiIterator struct {
	keys  []string
	data  map[string][]byte
	index int
}

func (it *MegaKrytoiIterator) Next() (kv.Pair, bool, error) {
	if it.index >= len(it.keys) {
		return kv.Pair{}, false, nil
	}
	k := it.keys[it.index]
	v := it.data[k]
	it.index++
	return kv.Pair{Key: []byte(k), Value: v}, true, nil
}

func (it *MegaKrytoiIterator) Close() error { return nil }
