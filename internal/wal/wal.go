package wal

import (
	"encoding/binary"
	"errors"
	"io"
	"os"
)

// ErrNotImplemented используется в заготовке практики Дня 2.
var ErrNotImplemented = errors.New("wal: функция не реализована")

// OpType — тип операции в WAL (Put или Delete).
type OpType byte

const (
	OpPut    OpType = 1
	OpDelete OpType = 2
)

// Record — запись в логе.
// Используется для восстановления Memtable после сбоя (Crash Recovery).
type Record struct {
	Type  OpType
	Key   []byte
	Value []byte // только для Put
}

// Writer — append-only запись в лог.
// Гарантирует, что данные записаны до того, как мы подтвердим успешность операции пользователю.
type Writer struct {
	file *os.File
}

func NewWriter(filename string) *Writer {
	file, _ := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	return &Writer{file: file}
}

func (w *Writer) Append(record Record) error {
	err := binary.Write(w.file, binary.BigEndian, record.Type)
	if err != nil {
		return err
	}

	err = binary.Write(w.file, binary.BigEndian, int32(len(record.Key)))
	if err != nil {
		return err
	}
	_, err = w.file.Write(record.Key)
	if err != nil {
		return err
	}

	if record.Type == OpPut {
		err = binary.Write(w.file, binary.BigEndian, int32(len(record.Value)))
		if err != nil {
			return err
		}
		_, err = w.file.Write(record.Value)
		if err != nil {
			return err
		}
	} else {
		err = binary.Write(w.file, binary.BigEndian, int32(0))
		if err != nil {
			return err
		}
	}

	return w.file.Sync()
}

func (w *Writer) Close() error {
	return w.file.Close()
}

// Reader — последовательное чтение лога при старте системы.
type Reader struct {
	file *os.File
}

func NewReader(filename string) *Reader {
	file, _ := os.OpenFile(filename, os.O_RDONLY, 0o644)
	return &Reader{file: file}
}

func (r *Reader) Next() (Record, bool, error) {
	var record Record
	var keyLen, valueLen int32

	err := binary.Read(r.file, binary.BigEndian, &record.Type)
	if err != nil {
		if errors.Is(err, io.EOF) {
			return record, false, nil
		}
		return record, false, err
	}

	err = binary.Read(r.file, binary.BigEndian, &keyLen)
	if err != nil {
		return record, false, err
	}
	record.Key = make([]byte, keyLen)
	_, err = r.file.Read(record.Key)
	if err != nil {
		return record, false, err
	}

	err = binary.Read(r.file, binary.BigEndian, &valueLen)
	if err != nil {
		return record, false, err
	}

	if valueLen > 0 {
		record.Value = make([]byte, valueLen)
		_, err = r.file.Read(record.Value)
		if err != nil {
			return record, false, err
		}
	} else {
		record.Value = nil
	}

	return record, true, nil
}

func (r *Reader) Close() error {
	return r.file.Close()
}
