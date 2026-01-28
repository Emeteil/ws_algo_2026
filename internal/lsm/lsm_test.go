package lsm

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"kvschool/internal/kv"
)

func TestLSM_Basic(t *testing.T) {
	dir, _ := os.MkdirTemp("", "lsm-test")
	defer os.RemoveAll(dir)

	opts := Options{
		Dir:                    dir,
		MemtableFlushThreshold: 1024,
	}

	engine, err := Open(opts)
	if err != nil {
		t.Fatal(err)
	}
	defer engine.Close()

	ctx := context.Background()

	err = engine.Put(ctx, []byte("key1"), []byte("value1"))
	if err != nil {
		t.Fatal(err)
	}

	val, err := engine.Get(ctx, []byte("key1"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(val, []byte("value1")) {
		t.Fatal(err)
	}
}

func TestLSM_CrashRecovery(t *testing.T) {
	dir, _ := os.MkdirTemp("", "lsm-crash-test")
	defer os.RemoveAll(dir)

	opts := Options{
		Dir:                    dir,
		MemtableFlushThreshold: 1024,
	}

	engine, err := Open(opts)
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	engine.Put(ctx, []byte("key1"), []byte("value1"))
	engine.Put(ctx, []byte("key2"), []byte("value2"))

	engine.Close()

	engine2, err := Open(opts)
	if err != nil {
		t.Fatal(err)
	}
	defer engine2.Close()

	val, err := engine2.Get(ctx, []byte("key1"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(val, []byte("value1")) {
		t.Fatal(err)
	}
}

func TestLSM_Compaction(t *testing.T) {
	dir, _ := os.MkdirTemp("", "lsm-compaction-test")
	defer os.RemoveAll(dir)

	opts := Options{
		Dir:                    dir,
		MemtableFlushThreshold: 10,
	}

	engine, err := Open(opts)
	if err != nil {
		t.Fatal(err)
	}
	defer engine.Close()
	ctx := context.Background()

	for i := 0; i < 5; i++ {
		engine.Put(ctx, []byte("key"), []byte(fmt.Sprintf("val%d", i)))
	}

	pattern := filepath.Join(dir, "*.sst")
	files, _ := filepath.Glob(pattern)
	if len(files) < 2 {
		t.Fatal(err)
	}

	engine.ForceCompact()

	files, _ = filepath.Glob(pattern)
	if len(files) != 1 {
		t.Fatal(err)
	}

	val, err := engine.Get(ctx, []byte("key"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(val, []byte("val4")) {
		t.Fatal(err)
	}
}

func TestLSM_Delete(t *testing.T) {
	dir, _ := os.MkdirTemp("", "lsm-delete-test")
	defer os.RemoveAll(dir)

	opts := Options{
		Dir:                    dir,
		MemtableFlushThreshold: 1024,
	}

	engine, err := Open(opts)
	if err != nil {
		t.Fatal(err)
	}
	defer engine.Close()
	ctx := context.Background()

	engine.Put(ctx, []byte("key1"), []byte("val1"))
	engine.Delete(ctx, []byte("key1"))

	_, err = engine.Get(ctx, []byte("key1"))
	if err != kv.ErrNotFound {
		t.Fatal(err)
	}
}
