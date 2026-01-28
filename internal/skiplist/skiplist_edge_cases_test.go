package skiplist

import (
	"bytes"
	"testing"
)

func TestSkipList_EmptyKeyAndValue(t *testing.T) {
	sl := New(1)

	err := sl.Put([]byte(""), []byte("test"))
	if err != nil {
		t.Fatalf("Put empty key: %v", err)
	}

	value, err := sl.Get([]byte(""))
	if err != nil {
		t.Fatalf("Get empty key: %v", err)
	}
	if !bytes.Equal(value, []byte("test")) {
		t.Fatalf("Get empty key mismatch: %q", string(value))
	}

	err = sl.Put([]byte("test"), []byte(""))
	if err != nil {
		t.Fatalf("Put empty value: %v", err)
	}

	value, err = sl.Get([]byte("test"))
	if err != nil {
		t.Fatalf("Get empty value: %v", err)
	}
	if !bytes.Equal(value, []byte("")) {
		t.Fatalf("Get empty value mismatch: %q", string(value))
	}
}

func TestSkipList_DoubleKeys(t *testing.T) {
	sl := New(1)

	err := sl.Put([]byte("double"), []byte("1"))
	if err != nil {
		t.Fatalf("Put 1: %v", err)
	}

	value, err := sl.Get([]byte("double"))
	if err != nil {
		t.Fatalf("Get 1: %v", err)
	}
	if !bytes.Equal(value, []byte("1")) {
		t.Fatalf("Get 1 mismatch: %q", string(value))
	}

	err = sl.Put([]byte("double"), []byte("2"))
	if err != nil {
		t.Fatalf("Put 2: %v", err)
	}

	value, err = sl.Get([]byte("double"))
	if err != nil {
		t.Fatalf("Get 2: %v", err)
	}
	if !bytes.Equal(value, []byte("2")) {
		t.Fatalf("Get 2 mismatch: %q", string(value))
	}
}

func TestSkipList_DeleteNonExistentKey(t *testing.T) {
	sl := New(1)

	err := sl.Put([]byte("test"), []byte("testValue"))
	if err != nil {
		t.Fatalf("Put: %v", err)
	}

	err = sl.Delete([]byte("notest"))
	if err != nil {
		t.Fatalf("Delete nonexistent: %v", err)
	}

	value, err := sl.Get([]byte("test"))
	if err != nil {
		t.Fatalf("Get existing after delete: %v", err)
	}
	if !bytes.Equal(value, []byte("testValue")) {
		t.Fatalf("Get existing mismatch: %q", string(value))
	}
}
