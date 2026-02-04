package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
)

var (
	// ErrNotFound is returned when an artifact is not found.
	ErrNotFound = errors.New("artifact not found")

	// ErrAlreadyExists is returned when attempting to overwrite an existing artifact.
	ErrAlreadyExists = errors.New("artifact already exists")

	// ErrInvalidLocation is returned when the storage location is invalid.
	ErrInvalidLocation = errors.New("invalid storage location")
)

// Backend defines the interface for artifact storage backends.
// Implementations must ensure immutability - once an artifact is stored,
// it cannot be modified or deleted through normal operations.
type Backend interface {
	// Store stores content at the given location and returns the number of bytes written.
	// Returns ErrAlreadyExists if content already exists at the location.
	Store(ctx context.Context, location string, content []byte) (int64, error)

	// StoreReader stores content from a reader at the given location.
	// Returns ErrAlreadyExists if content already exists at the location.
	StoreReader(ctx context.Context, location string, r io.Reader) (int64, error)

	// Retrieve retrieves content from the given location.
	// Returns ErrNotFound if content does not exist at the location.
	Retrieve(ctx context.Context, location string) ([]byte, error)

	// RetrieveReader retrieves a reader for content at the given location.
	// The caller must close the reader.
	// Returns ErrNotFound if content does not exist at the location.
	RetrieveReader(ctx context.Context, location string) (io.ReadCloser, error)

	// Exists checks if content exists at the given location.
	Exists(ctx context.Context, location string) (bool, error)

	// Delete removes content at the given location.
	// Note: This should be restricted to admin operations only.
	// For immutable artifacts, this should return an error unless force is true.
	Delete(ctx context.Context, location string, force bool) error

	// BasePath returns the base path for this storage backend.
	BasePath() string
}

// FilesystemBackend implements Backend using the local filesystem.
// Artifacts are stored in a directory structure: BasePath/TenantID/Type/EntityID/ArtifactID
type FilesystemBackend struct {
	basePath string
	mu       sync.RWMutex
	// createDirectories controls whether directories are created automatically.
	createDirectories bool
}

// FilesystemConfig holds configuration for FilesystemBackend.
type FilesystemConfig struct {
	// BasePath is the root directory for artifact storage.
	BasePath string

	// CreateDirectories controls whether directories are created automatically.
	// If false, Store operations will fail if directories don't exist.
	CreateDirectories bool
}

// NewFilesystemBackend creates a new filesystem storage backend.
func NewFilesystemBackend(cfg *FilesystemConfig) (*FilesystemBackend, error) {
	if cfg.BasePath == "" {
		return nil, fmt.Errorf("BasePath is required")
	}

	// Normalize and validate the base path
	basePath := filepath.Clean(cfg.BasePath)

	// Ensure base directory exists
	if err := os.MkdirAll(basePath, 0750); err != nil {
		return nil, fmt.Errorf("failed to create base directory: %w", err)
	}

	return &FilesystemBackend{
		basePath:         basePath,
		createDirectories: cfg.CreateDirectories,
	}, nil
}

// Store stores content at the given location.
// Returns ErrAlreadyExists if a file already exists at the location.
func (b *FilesystemBackend) Store(ctx context.Context, location string, content []byte) (int64, error) {
	return b.StoreReader(ctx, location, &bytesReader{data: content})
}

// StoreReader stores content from a reader at the given location.
// Returns ErrAlreadyExists if a file already exists at the location.
func (b *FilesystemBackend) StoreReader(ctx context.Context, location string, r io.Reader) (int64, error) {
	fullPath := b.fullPath(location)

	// Ensure the directory exists
	if b.createDirectories {
		dir := filepath.Dir(fullPath)
		if err := os.MkdirAll(dir, 0750); err != nil {
			return 0, fmt.Errorf("failed to create directory: %w", err)
		}
	}

	// Check if file already exists (immutability check)
	b.mu.RLock()
	_, err := os.Stat(fullPath)
	b.mu.RUnlock()
	if err == nil {
		return 0, ErrAlreadyExists
	}
	if !errors.Is(err, os.ErrNotExist) {
		return 0, fmt.Errorf("failed to check if file exists: %w", err)
	}

	// Create the file (exclusive create)
	b.mu.Lock()
	defer b.mu.Unlock()

	file, err := os.OpenFile(fullPath, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0640)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return 0, ErrAlreadyExists
		}
		return 0, fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	// Write content
	written, err := io.Copy(file, r)
	if err != nil {
		// Remove partial file on write error
		os.Remove(fullPath)
		return 0, fmt.Errorf("failed to write content: %w", err)
	}

	return written, nil
}

// Retrieve retrieves content from the given location.
// Returns ErrNotFound if the file does not exist.
func (b *FilesystemBackend) Retrieve(ctx context.Context, location string) ([]byte, error) {
	fullPath := b.fullPath(location)

	b.mu.RLock()
	defer b.mu.RUnlock()

	content, err := os.ReadFile(fullPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	return content, nil
}

// RetrieveReader retrieves a reader for content at the given location.
// Returns ErrNotFound if the file does not exist.
func (b *FilesystemBackend) RetrieveReader(ctx context.Context, location string) (io.ReadCloser, error) {
	fullPath := b.fullPath(location)

	b.mu.RLock()
	defer b.mu.RUnlock()

	file, err := os.Open(fullPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to open file: %w", err)
	}

	return file, nil
}

// Exists checks if content exists at the given location.
func (b *FilesystemBackend) Exists(ctx context.Context, location string) (bool, error) {
	fullPath := b.fullPath(location)

	b.mu.RLock()
	defer b.mu.RUnlock()

	_, err := os.Stat(fullPath)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return false, fmt.Errorf("failed to check file existence: %w", err)
}

// Delete removes content at the given location.
// For immutable artifacts, force must be true to allow deletion.
func (b *FilesystemBackend) Delete(ctx context.Context, location string, force bool) error {
	if !force {
		return fmt.Errorf("cannot delete immutable artifact (use force=true for admin operations)")
	}

	fullPath := b.fullPath(location)

	b.mu.Lock()
	defer b.mu.Unlock()

	if err := os.Remove(fullPath); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ErrNotFound
		}
		return fmt.Errorf("failed to delete file: %w", err)
	}

	return nil
}

// BasePath returns the base path for this filesystem backend.
func (b *FilesystemBackend) BasePath() string {
	return b.basePath
}

// fullPath returns the full filesystem path for a location.
func (b *FilesystemBackend) fullPath(location string) string {
	return filepath.Join(b.basePath, location)
}

// bytesReader converts a byte slice to an io.Reader with position tracking.
type bytesReader struct {
	data []byte
	pos  int
}

func (b *bytesReader) Read(p []byte) (int, error) {
	if b.pos >= len(b.data) {
		return 0, io.EOF
	}
	n := copy(p, b.data[b.pos:])
	b.pos += n
	return n, nil
}
