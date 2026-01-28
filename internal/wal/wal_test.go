package wal

import (
	"bytes"
	"io"
	"os"
	"testing"
)

func TestWriter(t *testing.T) {
	tempFile, err := os.CreateTemp("", "wal_test_*.log")
	if err != nil {
		t.Fatal()
	}
	defer os.Remove(tempFile.Name())
	defer tempFile.Close()

	w := NewWriter(tempFile.Name())
	defer w.Close()

	putRecord := Record{
		Type:  OpPut,
		Key:   []byte("test_key"),
		Value: []byte("test_value"),
	}

	err = w.Append(putRecord)
	if err != nil {
		t.Fatal()
	}

	deleteRecord := Record{
		Type:  OpDelete,
		Key:   []byte("delete_key"),
		Value: nil,
	}

	err = w.Append(deleteRecord)
	if err != nil {
		t.Fatal()
	}
}

func TestReader(t *testing.T) {
	tempFile, err := os.CreateTemp("", "wal_test_*.log")
	if err != nil {
		t.Fatal()
	}
	defer os.Remove(tempFile.Name())
	defer tempFile.Close()

	w := NewWriter(tempFile.Name())

	putRecord := Record{
		Type:  OpPut,
		Key:   []byte("test_key"),
		Value: []byte("test_value"),
	}
	w.Append(putRecord)

	deleteRecord := Record{
		Type:  OpDelete,
		Key:   []byte("delete_key"),
		Value: nil,
	}
	w.Append(deleteRecord)

	w.Close()

	r := NewReader(tempFile.Name())
	defer r.Close()

	record, hasNext, err := r.Next()
	if err != nil {
		t.Fatal()
	}
	if !hasNext {
		t.Fatal()
	}
	if record.Type != OpPut {
		t.Fatal()
	}
	if !bytes.Equal(record.Key, []byte("test_key")) {
		t.Fatal()
	}
	if !bytes.Equal(record.Value, []byte("test_value")) {
		t.Fatal()
	}

	record, hasNext, err = r.Next()
	if err != nil {
		t.Fatal()
	}
	if !hasNext {
		t.Fatal()
	}
	if record.Type != OpDelete {
		t.Fatal()
	}
	if !bytes.Equal(record.Key, []byte("delete_key")) {
		t.Fatal()
	}
	if record.Value != nil {
		t.Fatal()
	}

	_, hasNext, err = r.Next()
	if err != nil && err != io.EOF {
		t.Fatal()
	}
	if hasNext {
		t.Fatal()
	}
}

func TestWriterReaderIntegration(t *testing.T) {
	tempFile, err := os.CreateTemp("", "wal_test_*.log")
	if err != nil {
		t.Fatal()
	}
	defer os.Remove(tempFile.Name())
	defer tempFile.Close()

	originalRecords := []Record{
		{Type: OpPut, Key: []byte("key1"), Value: []byte("value1")},
		{Type: OpPut, Key: []byte("key2"), Value: []byte("value2")},
		{Type: OpDelete, Key: []byte("key3"), Value: nil},
		{Type: OpPut, Key: []byte("key4"), Value: []byte("value4")},
	}

	w := NewWriter(tempFile.Name())
	for _, record := range originalRecords {
		err := w.Append(record)
		if err != nil {
			t.Fatal()
		}
	}
	w.Close()

	r := NewReader(tempFile.Name())
	defer r.Close()

	for _, expectedRecord := range originalRecords {
		record, hasNext, err := r.Next()
		if err != nil {
			t.Fatal()
		}
		if !hasNext {
			t.Fatal()
		}

		if record.Type != expectedRecord.Type {
			t.Fatal()
		}
		if !bytes.Equal(record.Key, expectedRecord.Key) {
			t.Fatal()
		}
		if !bytes.Equal(record.Value, expectedRecord.Value) {
			t.Fatal()
		}
	}

	_, hasNext, err := r.Next()
	if err != nil && err != io.EOF {
		t.Fatal()
	}
	if hasNext {
		t.Fatal()
	}
}

func TestEmptyFile(t *testing.T) {
	tempFile, err := os.CreateTemp("", "wal_test_*.log")
	if err != nil {
		t.Fatal()
	}
	defer os.Remove(tempFile.Name())
	defer tempFile.Close()

	w := NewWriter(tempFile.Name())
	w.Close()

	r := NewReader(tempFile.Name())
	defer r.Close()

	_, hasNext, err := r.Next()
	if err != nil && err != io.EOF {
		t.Fatal()
	}
	if hasNext {
		t.Fatal()
	}
}

func TestLargeRecords(t *testing.T) {
	tempFile, err := os.CreateTemp("", "wal_test_*.log")
	if err != nil {
		t.Fatal()
	}
	defer os.Remove(tempFile.Name())
	defer tempFile.Close()

	largeKey := make([]byte, 1000)
	largeValue := make([]byte, 5000)
	for i := range largeKey {
		largeKey[i] = byte(i % 256)
	}
	for i := range largeValue {
		largeValue[i] = byte(i % 256)
	}

	originalRecord := Record{
		Type:  OpPut,
		Key:   largeKey,
		Value: largeValue,
	}

	w := NewWriter(tempFile.Name())
	err = w.Append(originalRecord)
	if err != nil {
		t.Fatal()
	}
	w.Close()

	r := NewReader(tempFile.Name())
	defer r.Close()

	record, hasNext, err := r.Next()
	if err != nil {
		t.Fatal()
	}
	if !hasNext {
		t.Fatal()
	}

	if record.Type != originalRecord.Type {
		t.Fatal()
	}
	if !bytes.Equal(record.Key, originalRecord.Key) {
		t.Fatal()
	}
	if !bytes.Equal(record.Value, originalRecord.Value) {
		t.Fatal()
	}
}
