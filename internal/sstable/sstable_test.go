package sstable

import (
	"bytes"
	"os"
	"testing"
)

func TestSSTableOperations(t *testing.T) {
	tempFile, err := os.CreateTemp("", "sstable_test_*.db")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tempFile.Name())
	defer tempFile.Close()

	sstable := NewSSTable(tempFile, 1024)

	testData := []KeyValue{
		{Key: []byte("key1"), Value: []byte("value1")},
		{Key: []byte("key2"), Value: []byte("value2")},
		{Key: []byte("key3"), Value: []byte("value3")},
	}

	err = sstable.WriteBlock(testData)
	if err != nil {
		t.Fatal(err)
	}

	err = sstable.BuildSparseIndex()
	if err != nil {
		t.Fatal(err)
	}

	for _, kv := range testData {
		value := sstable.GetValue(kv.Key)
		if value == nil {
			t.Error()
		} else if !bytes.Equal(value, kv.Value) {
			t.Error()
		}
	}

	nonExistingValue := sstable.GetValue([]byte("non_existing_key"))
	if nonExistingValue != nil {
		t.Error()
	}

	err = sstable.Close()
	if err != nil {
		t.Error()
	}
}

func TestBinarySearchInBlock(t *testing.T) {
	tempFile, err := os.CreateTemp("", "sstable_binary_test_*.db")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tempFile.Name())
	defer tempFile.Close()

	sstable := NewSSTable(tempFile, 1024)

	sortedData := []KeyValue{
		{Key: []byte("apple"), Value: []byte("fruit1")},
		{Key: []byte("banana"), Value: []byte("fruit2")},
		{Key: []byte("cherry"), Value: []byte("fruit3")},
		{Key: []byte("date"), Value: []byte("fruit4")},
		{Key: []byte("elderberry"), Value: []byte("fruit5")},
	}

	err = sstable.WriteBlock(sortedData)
	if err != nil {
		t.Fatal(err)
	}

	err = sstable.BuildSparseIndex()
	if err != nil {
		t.Fatal(err)
	}

	for _, kv := range sortedData {
		value := sstable.binarySearchInBlock(sstable.sparseIndexs[0], kv.Key)
		if value == nil {
			t.Error()
		} else if !bytes.Equal(value, kv.Value) {
			t.Error()
		}
	}

	nonExisting := sstable.binarySearchInBlock(sstable.sparseIndexs[0], []byte("grape"))
	if nonExisting != nil {
		t.Error()
	}
}

func TestEdgeCases(t *testing.T) {
	tempFile, err := os.CreateTemp("", "sstable_empty_test_*.db")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tempFile.Name())
	defer tempFile.Close()

	emptySSTable := NewSSTable(tempFile, 1024)

	value := emptySSTable.GetValue([]byte("any_key"))
	if value != nil {
		t.Error()
	}

	err = emptySSTable.BuildSparseIndex()
	if err != nil {
		t.Error()
	}

	err = emptySSTable.Close()
	if err != nil {
		t.Error()
	}
}
