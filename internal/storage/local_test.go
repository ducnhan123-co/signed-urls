package storage

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go-crawl/internal/config"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupLocalStorage(t *testing.T) *LocalStorage {
	tmpDir := t.TempDir()
	cfg := &config.MinIOConfig{
		LocalPath: tmpDir,
	}
	store, err := NewLocalStorage(cfg)
	require.NoError(t, err)
	return store
}

func TestLocalStorage_UploadAndGet(t *testing.T) {
	store := setupLocalStorage(t)
	ctx := context.Background()

	data := "hello world test image content"
	err := store.Upload(ctx, "test/news/1/thumb.jpg", strings.NewReader(data), int64(len(data)), "image/jpeg")
	require.NoError(t, err)

	exists, err := store.ObjectExists(ctx, "test/news/1/thumb.jpg")
	require.NoError(t, err)
	assert.True(t, exists)

	reader, err := store.GetObject(ctx, "test/news/1/thumb.jpg")
	require.NoError(t, err)
	defer reader.Close()

	content, err := os.ReadFile(store.fullPath("test/news/1/thumb.jpg"))
	require.NoError(t, err)
	assert.Equal(t, data, string(content))
}

func TestLocalStorage_ObjectExists_NotFound(t *testing.T) {
	store := setupLocalStorage(t)
	ctx := context.Background()

	exists, err := store.ObjectExists(ctx, "nonexistent/file.jpg")
	require.NoError(t, err)
	assert.False(t, exists)
}

func TestLocalStorage_Delete(t *testing.T) {
	store := setupLocalStorage(t)
	ctx := context.Background()

	data := "test content"
	err := store.Upload(ctx, "test/delete/file.jpg", strings.NewReader(data), int64(len(data)), "image/jpeg")
	require.NoError(t, err)

	exists, _ := store.ObjectExists(ctx, "test/delete/file.jpg")
	assert.True(t, exists)

	err = store.Delete(ctx, "test/delete/file.jpg")
	require.NoError(t, err)

	exists, _ = store.ObjectExists(ctx, "test/delete/file.jpg")
	assert.False(t, exists)
}

func TestLocalStorage_Upload_NestedPath(t *testing.T) {
	store := setupLocalStorage(t)
	ctx := context.Background()

	data := "nested path test"
	err := store.Upload(ctx, "news/42/thumb.jpg", strings.NewReader(data), int64(len(data)), "image/jpeg")
	require.NoError(t, err)

	exists, err := store.ObjectExists(ctx, "news/42/thumb.jpg")
	require.NoError(t, err)
	assert.True(t, exists)

	reader, err := store.GetObject(ctx, "news/42/thumb.jpg")
	require.NoError(t, err)
	defer reader.Close()

	content, err := os.ReadFile(store.fullPath("news/42/thumb.jpg"))
	require.NoError(t, err)
	assert.Equal(t, data, string(content))
}

func TestLocalStorage_FullPath(t *testing.T) {
	tmpDir := t.TempDir()
	store := &LocalStorage{basePath: tmpDir}

	expected := filepath.Join(tmpDir, "a/b/c.jpg")
	got := store.fullPath("a/b/c.jpg")
	assert.Equal(t, expected, got)
}
