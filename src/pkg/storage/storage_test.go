package storage

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestFilesystemBackend_Store tests storing content.
func TestFilesystemBackend_Store(t *testing.T) {
	// Create temp directory for testing
	tmpDir := t.TempDir()

	cfg := &FilesystemConfig{
		BasePath:         tmpDir,
		CreateDirectories: true,
	}

	backend, err := NewFilesystemBackend(cfg)
	if err != nil {
		t.Fatalf("NewFilesystemBackend failed: %v", err)
	}

	ctx := context.Background()
	content := []byte("test artifact content")
	location := "tenant1/invoice_xml/inv1/art1.xml"

	size, err := backend.Store(ctx, location, content)
	if err != nil {
		t.Fatalf("Store failed: %v", err)
	}

	if size != int64(len(content)) {
		t.Errorf("expected size %d, got %d", len(content), size)
	}

	// Verify file exists
	exists, err := backend.Exists(ctx, location)
	if err != nil {
		t.Fatalf("Exists check failed: %v", err)
	}
	if !exists {
		t.Error("file should exist after Store")
	}
}

// TestFilesystemBackend_Store_Immutability tests that storing to the same location twice fails.
func TestFilesystemBackend_Store_Immutability(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := &FilesystemConfig{
		BasePath:         tmpDir,
		CreateDirectories: true,
	}

	backend, err := NewFilesystemBackend(cfg)
	if err != nil {
		t.Fatalf("NewFilesystemBackend failed: %v", err)
	}

	ctx := context.Background()
	content := []byte("test artifact content")
	location := "tenant1/invoice_xml/inv1/art1.xml"

	// First store should succeed
	_, err = backend.Store(ctx, location, content)
	if err != nil {
		t.Fatalf("First Store failed: %v", err)
	}

	// Second store should fail with ErrAlreadyExists
	_, err = backend.Store(ctx, location, []byte("new content"))
	if err != ErrAlreadyExists {
		t.Errorf("expected ErrAlreadyExists, got: %v", err)
	}
}

// TestFilesystemBackend_Retrieve tests retrieving content.
func TestFilesystemBackend_Retrieve(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := &FilesystemConfig{
		BasePath:         tmpDir,
		CreateDirectories: true,
	}

	backend, err := NewFilesystemBackend(cfg)
	if err != nil {
		t.Fatalf("NewFilesystemBackend failed: %v", err)
	}

	ctx := context.Background()
	content := []byte("test artifact content")
	location := "tenant1/invoice_xml/inv1/art1.xml"

	// Store content
	_, err = backend.Store(ctx, location, content)
	if err != nil {
		t.Fatalf("Store failed: %v", err)
	}

	// Retrieve content
	retrieved, err := backend.Retrieve(ctx, location)
	if err != nil {
		t.Fatalf("Retrieve failed: %v", err)
	}

	if string(retrieved) != string(content) {
		t.Errorf("retrieved content mismatch: got %s, want %s", retrieved, content)
	}
}

// TestFilesystemBackend_Retrieve_NotFound tests retrieving non-existent content.
func TestFilesystemBackend_Retrieve_NotFound(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := &FilesystemConfig{
		BasePath:         tmpDir,
		CreateDirectories: true,
	}

	backend, err := NewFilesystemBackend(cfg)
	if err != nil {
		t.Fatalf("NewFilesystemBackend failed: %v", err)
	}

	ctx := context.Background()
	location := "tenant1/invoice_xml/inv1/nonexistent.xml"

	_, err = backend.Retrieve(ctx, location)
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound, got: %v", err)
	}
}

// TestFilesystemBackend_StoreReader tests storing content from a reader.
func TestFilesystemBackend_StoreReader(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := &FilesystemConfig{
		BasePath:         tmpDir,
		CreateDirectories: true,
	}

	backend, err := NewFilesystemBackend(cfg)
	if err != nil {
		t.Fatalf("NewFilesystemBackend failed: %v", err)
	}

	ctx := context.Background()
	content := []byte("test artifact content from reader")
	location := "tenant1/invoice_xml/inv1/art2.xml"

	size, err := backend.StoreReader(ctx, location, newMockReader(content))
	if err != nil {
		t.Fatalf("StoreReader failed: %v", err)
	}

	if size != int64(len(content)) {
		t.Errorf("expected size %d, got %d", len(content), size)
	}

	// Verify content
	retrieved, err := backend.Retrieve(ctx, location)
	if err != nil {
		t.Fatalf("Retrieve failed: %v", err)
	}

	if string(retrieved) != string(content) {
		t.Errorf("retrieved content mismatch")
	}
}

// TestFilesystemBackend_RetrieveReader tests retrieving content as a reader.
func TestFilesystemBackend_RetrieveReader(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := &FilesystemConfig{
		BasePath:         tmpDir,
		CreateDirectories: true,
	}

	backend, err := NewFilesystemBackend(cfg)
	if err != nil {
		t.Fatalf("NewFilesystemBackend failed: %v", err)
	}

	ctx := context.Background()
	content := []byte("test artifact content")
	location := "tenant1/invoice_xml/inv1/art1.xml"

	// Store content
	_, err = backend.Store(ctx, location, content)
	if err != nil {
		t.Fatalf("Store failed: %v", err)
	}

	// Retrieve reader
	rc, err := backend.RetrieveReader(ctx, location)
	if err != nil {
		t.Fatalf("RetrieveReader failed: %v", err)
	}
	defer rc.Close()

	retrieved := make([]byte, len(content))
	n, err := rc.Read(retrieved)
	if err != nil {
		t.Fatalf("Read from reader failed: %v", err)
	}

	if n != len(content) {
		t.Errorf("expected to read %d bytes, got %d", len(content), n)
	}

	if string(retrieved) != string(content) {
		t.Errorf("retrieved content mismatch")
	}
}

// TestFilesystemBackend_Delete tests deleting content.
func TestFilesystemBackend_Delete(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := &FilesystemConfig{
		BasePath:         tmpDir,
		CreateDirectories: true,
	}

	backend, err := NewFilesystemBackend(cfg)
	if err != nil {
		t.Fatalf("NewFilesystemBackend failed: %v", err)
	}

	ctx := context.Background()
	content := []byte("test artifact content")
	location := "tenant1/invoice_xml/inv1/art1.xml"

	// Store content
	_, err = backend.Store(ctx, location, content)
	if err != nil {
		t.Fatalf("Store failed: %v", err)
	}

	// Delete without force should fail
	err = backend.Delete(ctx, location, false)
	if err == nil {
		t.Error("expected error when deleting without force")
	}

	// Delete with force should succeed
	err = backend.Delete(ctx, location, true)
	if err != nil {
		t.Fatalf("Delete with force failed: %v", err)
	}

	// Verify file is gone
	exists, _ := backend.Exists(ctx, location)
	if exists {
		t.Error("file should not exist after Delete")
	}
}

// TestFilesystemBackend_BasePath tests BasePath returns correct path.
func TestFilesystemBackend_BasePath(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := &FilesystemConfig{
		BasePath: tmpDir,
	}

	backend, err := NewFilesystemBackend(cfg)
	if err != nil {
		t.Fatalf("NewFilesystemBackend failed: %v", err)
	}

	if backend.BasePath() != tmpDir {
		t.Errorf("BasePath returned %s, want %s", backend.BasePath(), tmpDir)
	}
}

// TestFilesystemBackend_DirectoryCreation tests automatic directory creation.
func TestFilesystemBackend_DirectoryCreation(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := &FilesystemConfig{
		BasePath:         tmpDir,
		CreateDirectories: true,
	}

	backend, err := NewFilesystemBackend(cfg)
	if err != nil {
		t.Fatalf("NewFilesystemBackend failed: %v", err)
	}

	ctx := context.Background()
	content := []byte("test content")
	location := "tenant1/reports/2026/01/report.xml"

	_, err = backend.Store(ctx, location, content)
	if err != nil {
		t.Fatalf("Store failed: %v", err)
	}

	// Verify intermediate directories were created
	fullPath := filepath.Join(tmpDir, location)
	dir := filepath.Dir(fullPath)
	info, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("failed to stat directory: %v", err)
	}

	if !info.IsDir() {
		t.Error("expected directory to be created")
	}
}

// TestFilesystemBackend_NoDirectoryCreation tests that store fails when directories don't exist.
func TestFilesystemBackend_NoDirectoryCreation(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := &FilesystemConfig{
		BasePath:         tmpDir,
		CreateDirectories: false,
	}

	backend, err := NewFilesystemBackend(cfg)
	if err != nil {
		t.Fatalf("NewFilesystemBackend failed: %v", err)
	}

	ctx := context.Background()
	content := []byte("test content")
	location := "tenant1/reports/2026/01/report.xml"

	_, err = backend.Store(ctx, location, content)
	if err == nil {
		t.Error("expected error when CreateDirectories is false and directory doesn't exist")
	}
}

// TestFilesystemBackend_Concurrent tests concurrent operations.
func TestFilesystemBackend_Concurrent(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := &FilesystemConfig{
		BasePath:         tmpDir,
		CreateDirectories: true,
	}

	backend, err := NewFilesystemBackend(cfg)
	if err != nil {
		t.Fatalf("NewFilesystemBackend failed: %v", err)
	}

	ctx := context.Background()

	// Run concurrent stores
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func(i int) {
			content := []byte("test content")
			location := filepath.Join("tenant1", "invoice_xml", "inv1", "art"+string(rune(i))+".xml")
			_, err := backend.Store(ctx, location, content)
			if err != nil && err != ErrAlreadyExists {
				t.Errorf("concurrent store failed: %v", err)
			}
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("concurrent operations timed out")
		}
	}
}

// mockReader is a simple reader for testing.
type mockReader struct {
	data []byte
	pos  int
}

func newMockReader(data []byte) *mockReader {
	return &mockReader{data: data}
}

func (r *mockReader) Read(p []byte) (n int, err error) {
	if r.pos >= len(r.data) {
		return 0, nil
	}
	n = copy(p, r.data[r.pos:])
	r.pos += n
	if r.pos >= len(r.data) {
		err = nil
	}
	return n, nil
}
