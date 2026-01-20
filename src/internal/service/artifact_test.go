package service

import (
	"context"
	"io"
	"testing"
	"time"

	"fisky/src/internal/models"
	"fisky/src/internal/repo"
	"fisky/src/pkg/storage"
)

// mockArtifactRepository is a mock implementation of ArtifactRepository.
type mockArtifactRepository struct {
	artifacts map[string]*models.Artifact
	createErr error
	getErr    error
}

func newMockArtifactRepository() *mockArtifactRepository {
	return &mockArtifactRepository{
		artifacts: make(map[string]*models.Artifact),
	}
}

func (m *mockArtifactRepository) Create(ctx context.Context, artifact *models.Artifact) error {
	if m.createErr != nil {
		return m.createErr
	}
	m.artifacts[artifact.ID] = artifact
	return nil
}

func (m *mockArtifactRepository) GetByID(ctx context.Context, id string) (*models.Artifact, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	artifact, ok := m.artifacts[id]
	if !ok {
		return nil, storage.ErrNotFound
	}
	return artifact, nil
}

func (m *mockArtifactRepository) GetByLocation(ctx context.Context, tenantID, location string) (*models.Artifact, error) {
	for _, a := range m.artifacts {
		if a.TenantID == tenantID && a.Location == location {
			return a, nil
		}
	}
	return nil, storage.ErrNotFound
}

func (m *mockArtifactRepository) List(ctx context.Context, filter repo.ArtifactFilter) ([]*models.Artifact, error) {
	var result []*models.Artifact
	for _, a := range m.artifacts {
		result = append(result, a)
	}
	return result, nil
}

func (m *mockArtifactRepository) ListByEntity(ctx context.Context, tenantID, entityType, entityID string) ([]*models.Artifact, error) {
	var result []*models.Artifact
	for _, a := range m.artifacts {
		if a.TenantID == tenantID && a.EntityType == entityType && a.EntityID == entityID {
			result = append(result, a)
		}
	}
	return result, nil
}

func (m *mockArtifactRepository) GetLatestByType(ctx context.Context, tenantID, entityType, entityID string, artifactType models.ArtifactType) (*models.Artifact, error) {
	var latest *models.Artifact
	for _, a := range m.artifacts {
		if a.TenantID == tenantID && a.EntityType == entityType && a.EntityID == entityID && a.Type == artifactType {
			if latest == nil || a.Version > latest.Version {
				latest = a
			}
		}
	}
	if latest == nil {
		return nil, storage.ErrNotFound
	}
	return latest, nil
}

// mockTenantService is a mock implementation of TenantService.
type mockTenantService struct {
	exists bool
	existsErr error
}

func (m *mockTenantService) Exists(ctx context.Context, tenantID string) (bool, error) {
	if m.existsErr != nil {
		return false, m.existsErr
	}
	return m.exists, nil
}

// mockStorageBackend is a mock implementation of storage.Backend.
type mockStorageBackend struct {
	storage   map[string][]byte
	storeErr  error
	retrieveErr error
}

func newMockStorageBackend() *mockStorageBackend {
	return &mockStorageBackend{
		storage: make(map[string][]byte),
	}
}

func (m *mockStorageBackend) Store(ctx context.Context, location string, content []byte) (int64, error) {
	if m.storeErr != nil {
		return 0, m.storeErr
	}
	if _, exists := m.storage[location]; exists {
		return 0, storage.ErrAlreadyExists
	}
	m.storage[location] = content
	return int64(len(content)), nil
}

func (m *mockStorageBackend) StoreReader(ctx context.Context, location string, r io.Reader) (int64, error) {
	content, err := io.ReadAll(r)
	if err != nil {
		return 0, err
	}
	return m.Store(ctx, location, content)
}

func (m *mockStorageBackend) Retrieve(ctx context.Context, location string) ([]byte, error) {
	if m.retrieveErr != nil {
		return nil, m.retrieveErr
	}
	content, exists := m.storage[location]
	if !exists {
		return nil, storage.ErrNotFound
	}
	return content, nil
}

func (m *mockStorageBackend) RetrieveReader(ctx context.Context, location string) (io.ReadCloser, error) {
	content, err := m.Retrieve(ctx, location)
	if err != nil {
		return nil, err
	}
	return &mockReadCloser{content: content}, nil
}

func (m *mockStorageBackend) Exists(ctx context.Context, location string) (bool, error) {
	_, exists := m.storage[location]
	return exists, nil
}

func (m *mockStorageBackend) Delete(ctx context.Context, location string, force bool) error {
	if !force {
		return io.ErrClosedPipe // Use this as a generic error for "not allowed"
	}
	delete(m.storage, location)
	return nil
}

func (m *mockStorageBackend) BasePath() string {
	return "/mock/storage"
}

type mockReadCloser struct {
	content []byte
	pos     int
}

func (m *mockReadCloser) Read(p []byte) (n int, err error) {
	if m.pos >= len(m.content) {
		return 0, io.EOF
	}
	n = copy(p, m.content[m.pos:])
	m.pos += n
	return n, nil
}

func (m *mockReadCloser) Close() error {
	return nil
}

// TestArtifactService_Store tests storing an artifact.
func TestArtifactService_Store(t *testing.T) {
	ctx := context.Background()
	repo := newMockArtifactRepository()
	backend := newMockStorageBackend()
	tenantSvc := &mockTenantService{exists: true}
	hasher := &models.SHA256Hasher{}

	svc := NewArtifactService(repo, backend, hasher, tenantSvc)

	content := []byte("test invoice XML content")
	opts := StoreOptions{
		TenantID:   "tenant1",
		Type:       models.ArtifactTypeInvoiceXML,
		EntityID:   "invoice1",
		EntityType: "invoice",
		ContentType: "application/xml",
		Filename:   "invoice1.xml",
		Metadata: &models.ArtifactMetadata{
			InvoiceNumber: "INV-001",
		},
	}

	artifact, err := svc.Store(ctx, opts, content)
	if err != nil {
		t.Fatalf("Store failed: %v", err)
	}

	if artifact.ID == "" {
		t.Error("artifact ID should not be empty")
	}
	if artifact.TenantID != "tenant1" {
		t.Errorf("expected TenantID tenant1, got %s", artifact.TenantID)
	}
	if artifact.Type != models.ArtifactTypeInvoiceXML {
		t.Errorf("expected Type invoice_xml, got %s", artifact.Type)
	}
	if artifact.EntityID != "invoice1" {
		t.Errorf("expected EntityID invoice1, got %s", artifact.EntityID)
	}
	if artifact.Hash == "" {
		t.Error("hash should not be empty")
	}
	if artifact.Size != int64(len(content)) {
		t.Errorf("expected size %d, got %d", len(content), artifact.Size)
	}
}

// TestArtifactService_Store_TenantNotFound tests that store fails when tenant doesn't exist.
func TestArtifactService_Store_TenantNotFound(t *testing.T) {
	ctx := context.Background()
	repo := newMockArtifactRepository()
	backend := newMockStorageBackend()
	tenantSvc := &mockTenantService{exists: false}
	hasher := &models.SHA256Hasher{}

	svc := NewArtifactService(repo, backend, hasher, tenantSvc)

	content := []byte("test content")
	opts := StoreOptions{
		TenantID:   "nonexistent",
		Type:       models.ArtifactTypeInvoiceXML,
		EntityID:   "invoice1",
		EntityType: "invoice",
		ContentType: "application/xml",
	}

	_, err := svc.Store(ctx, opts, content)
	if err == nil {
		t.Error("expected error when tenant doesn't exist")
	}
}

// TestArtifactService_Retrieve tests retrieving an artifact.
func TestArtifactService_Retrieve(t *testing.T) {
	ctx := context.Background()
	repo := newMockArtifactRepository()
	backend := newMockStorageBackend()
	tenantSvc := &mockTenantService{exists: true}
	hasher := &models.SHA256Hasher{}

	svc := NewArtifactService(repo, backend, hasher, tenantSvc)

	content := []byte("test invoice XML content")
	opts := StoreOptions{
		TenantID:   "tenant1",
		Type:       models.ArtifactTypeInvoiceXML,
		EntityID:   "invoice1",
		EntityType: "invoice",
		ContentType: "application/xml",
	}

	// Store artifact
	artifact, err := svc.Store(ctx, opts, content)
	if err != nil {
		t.Fatalf("Store failed: %v", err)
	}

	// Retrieve artifact
	retrievedArtifact, retrievedContent, err := svc.Retrieve(ctx, "tenant1", artifact.ID)
	if err != nil {
		t.Fatalf("Retrieve failed: %v", err)
	}

	if retrievedArtifact.ID != artifact.ID {
		t.Errorf("expected artifact ID %s, got %s", artifact.ID, retrievedArtifact.ID)
	}
	if string(retrievedContent) != string(content) {
		t.Error("retrieved content doesn't match original")
	}
}

// TestArtifactService_Retrieve_WrongTenant tests that retrieval fails for wrong tenant.
func TestArtifactService_Retrieve_WrongTenant(t *testing.T) {
	ctx := context.Background()
	repo := newMockArtifactRepository()
	backend := newMockStorageBackend()
	tenantSvc := &mockTenantService{exists: true}
	hasher := &models.SHA256Hasher{}

	svc := NewArtifactService(repo, backend, hasher, tenantSvc)

	content := []byte("test content")
	opts := StoreOptions{
		TenantID:   "tenant1",
		Type:       models.ArtifactTypeInvoiceXML,
		EntityID:   "invoice1",
		EntityType: "invoice",
		ContentType: "application/xml",
	}

	artifact, err := svc.Store(ctx, opts, content)
	if err != nil {
		t.Fatalf("Store failed: %v", err)
	}

	// Try to retrieve with different tenant
	_, _, err = svc.Retrieve(ctx, "tenant2", artifact.ID)
	if err == nil {
		t.Error("expected error when retrieving with wrong tenant")
	}
}

// TestArtifactService_ListByEntity tests listing artifacts by entity.
func TestArtifactService_ListByEntity(t *testing.T) {
	ctx := context.Background()
	repo := newMockArtifactRepository()
	backend := newMockStorageBackend()
	tenantSvc := &mockTenantService{exists: true}
	hasher := &models.SHA256Hasher{}

	svc := NewArtifactService(repo, backend, hasher, tenantSvc)

	// Store multiple artifacts
	opts1 := StoreOptions{
		TenantID:   "tenant1",
		Type:       models.ArtifactTypeInvoiceXML,
		EntityID:   "invoice1",
		EntityType: "invoice",
		ContentType: "application/xml",
	}
	opts2 := StoreOptions{
		TenantID:   "tenant1",
		Type:       models.ArtifactTypeAS4Receipt,
		EntityID:   "invoice1",
		EntityType: "invoice",
		ContentType: "application/xml",
	}
	opts3 := StoreOptions{
		TenantID:   "tenant1",
		Type:       models.ArtifactTypeInvoiceXML,
		EntityID:   "invoice2",
		EntityType: "invoice",
		ContentType: "application/xml",
	}

	_, _ = svc.Store(ctx, opts1, []byte("content1"))
	_, _ = svc.Store(ctx, opts2, []byte("content2"))
	_, _ = svc.Store(ctx, opts3, []byte("content3"))

	// List artifacts for invoice1
	artifacts, err := svc.ListByEntity(ctx, "tenant1", "invoice", "invoice1")
	if err != nil {
		t.Fatalf("ListByEntity failed: %v", err)
	}

	if len(artifacts) != 2 {
		t.Errorf("expected 2 artifacts for invoice1, got %d", len(artifacts))
	}
}

// TestArtifactService_VerifyIntegrity tests artifact integrity verification.
func TestArtifactService_VerifyIntegrity(t *testing.T) {
	ctx := context.Background()
	repo := newMockArtifactRepository()
	backend := newMockStorageBackend()
	tenantSvc := &mockTenantService{exists: true}
	hasher := &models.SHA256Hasher{}

	svc := NewArtifactService(repo, backend, hasher, tenantSvc)

	content := []byte("test content for integrity")
	opts := StoreOptions{
		TenantID:   "tenant1",
		Type:       models.ArtifactTypeInvoiceXML,
		EntityID:   "invoice1",
		EntityType: "invoice",
		ContentType: "application/xml",
	}

	artifact, err := svc.Store(ctx, opts, content)
	if err != nil {
		t.Fatalf("Store failed: %v", err)
	}

	// Verify integrity
	valid, err := svc.VerifyIntegrity(ctx, "tenant1", artifact.ID)
	if err != nil {
		t.Fatalf("VerifyIntegrity failed: %v", err)
	}
	if !valid {
		t.Error("integrity verification should succeed")
	}
}

// TestSHA256Hasher tests the SHA256 hasher implementation.
func TestSHA256Hasher(t *testing.T) {
	hasher := &models.SHA256Hasher{}

	content := []byte("test content for hashing")

	// Test Hash
	hash, err := hasher.Hash(content)
	if err != nil {
		t.Fatalf("Hash failed: %v", err)
	}
	if hash == "" {
		t.Error("hash should not be empty")
	}

	// Test Verify
	if !hasher.Verify(content, hash) {
		t.Error("Verify should return true for correct hash")
	}

	// Test Verify with wrong hash
	if hasher.Verify(content, "wronghash") {
		t.Error("Verify should return false for incorrect hash")
	}

	// Test that hash is deterministic
	hash2, err := hasher.Hash(content)
	if err != nil {
		t.Fatalf("second Hash failed: %v", err)
	}
	if hash != hash2 {
		t.Error("hash should be deterministic")
	}
}

// TestArtifactStorageLocation tests storage location generation.
func TestArtifactStorageLocation(t *testing.T) {
	loc := models.NewArtifactStorageLocation(
		"/var/lib/fisky/artifacts",
		"tenant1",
		models.ArtifactTypeInvoiceXML,
		"invoice1",
		"art123",
		"invoice1.xml",
	)

	expectedPath := "/var/lib/fisky/artifacts/tenant1/invoice_xml/invoice1/art123-invoice1.xml"
	if loc.Path() != expectedPath {
		t.Errorf("expected path %s, got %s", expectedPath, loc.Path())
	}

	expectedKey := "tenant1/invoice_xml/invoice1/art123-invoice1.xml"
	if loc.Key() != expectedKey {
		t.Errorf("expected key %s, got %s", expectedKey, loc.Key())
	}
}

// TestArtifactService_VersionIncrement tests that versions increment correctly.
func TestArtifactService_VersionIncrement(t *testing.T) {
	ctx := context.Background()
	repo := newMockArtifactRepository()
	backend := newMockStorageBackend()
	tenantSvc := &mockTenantService{exists: true}
	hasher := &models.SHA256Hasher{}

	svc := NewArtifactService(repo, backend, hasher, tenantSvc)

	opts := StoreOptions{
		TenantID:   "tenant1",
		Type:       models.ArtifactTypeInvoiceXML,
		EntityID:   "invoice1",
		EntityType: "invoice",
		ContentType: "application/xml",
	}

	// Store first artifact
	artifact1, err := svc.Store(ctx, opts, []byte("content1"))
	if err != nil {
		t.Fatalf("first Store failed: %v", err)
	}
	if artifact1.Version != 1 {
		t.Errorf("expected version 1, got %d", artifact1.Version)
	}

	// Store second artifact of same type
	opts.Filename = "invoice1-v2.xml"
	artifact2, err := svc.Store(ctx, opts, []byte("content2"))
	if err != nil {
		t.Fatalf("second Store failed: %v", err)
	}
	if artifact2.Version != 2 {
		t.Errorf("expected version 2, got %d", artifact2.Version)
	}
}

// TestArtifactService_StoreReader tests storing from a reader.
func TestArtifactService_StoreReader(t *testing.T) {
	ctx := context.Background()
	repo := newMockArtifactRepository()
	backend := newMockStorageBackend()
	tenantSvc := &mockTenantService{exists: true}
	hasher := &models.SHA256Hasher{}

	svc := NewArtifactService(repo, backend, hasher, tenantSvc)

	content := []byte("test content from reader")
	opts := StoreOptions{
		TenantID:   "tenant1",
		Type:       models.ArtifactTypeInvoiceXML,
		EntityID:   "invoice1",
		EntityType: "invoice",
		ContentType: "application/xml",
	}

	artifact, err := svc.StoreReader(ctx, opts, &mockReader{content})
	if err != nil {
		t.Fatalf("StoreReader failed: %v", err)
	}

	if artifact.Size != int64(len(content)) {
		t.Errorf("expected size %d, got %d", len(content), artifact.Size)
	}
}

type mockReader struct {
	content []byte
}

func (m *mockReader) Read(p []byte) (n int, err error) {
	if len(m.content) == 0 {
		return 0, io.EOF
	}
	n = copy(p, m.content)
	m.content = m.content[n:]
	return n, nil
}
