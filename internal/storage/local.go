package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"go-crawl/internal/config"
)

type LocalStorage struct {
	basePath string
}

func NewLocalStorage(cfg *config.MinIOConfig) (*LocalStorage, error) {
	if cfg.LocalPath == "" {
		cfg.LocalPath = "./data/storage"
	}
	if err := os.MkdirAll(cfg.LocalPath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create storage directory: %w", err)
	}
	return &LocalStorage{basePath: cfg.LocalPath}, nil
}

func (s *LocalStorage) fullPath(key string) string {
	return filepath.Join(s.basePath, key)
}

func (s *LocalStorage) Upload(ctx context.Context, key string, reader io.Reader, size int64, contentType string) error {
	path := s.fullPath(key)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer f.Close()
	_, err = io.Copy(f, reader)
	return err
}

func (s *LocalStorage) GetObject(ctx context.Context, key string) (io.ReadCloser, error) {
	return os.Open(s.fullPath(key))
}

func (s *LocalStorage) ObjectExists(ctx context.Context, key string) (bool, error) {
	_, err := os.Stat(s.fullPath(key))
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (s *LocalStorage) Delete(ctx context.Context, key string) error {
	return os.Remove(s.fullPath(key))
}
