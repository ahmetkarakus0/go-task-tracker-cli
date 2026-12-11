package filemanager

import (
	"encoding/json"
	"os"
)

type FileManager[T any] struct {
	Path string
}

const (
	OS_FILE_PERMISSION = 0644
)

func NewFileManager[T any](path string) *FileManager[T] {
	return &FileManager[T]{Path: path}
}

func (f *FileManager[T]) Read() (T, error) {
	var zero T

	data, err := os.ReadFile(f.Path)
	if err != nil {
		return zero, nil
	}

	var result T
	if err := json.Unmarshal(data, &result); err != nil {
		return zero, err
	}

	return result, nil
}

func (f *FileManager[T]) Write(data T) error {
	bytes, err := json.Marshal(data)
	if err != nil {
		return err
	}

	if err := os.WriteFile(f.Path, bytes, OS_FILE_PERMISSION); err != nil {
		return err
	}

	return nil
}
