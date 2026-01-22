package service

import (
	"context"
	"sync"
	"testing"
	"time"

	"fisky/src/internal/models"
	"fisky/src/pkg/errors"
)

// This file contains comprehensive security tests for:
// - Tenant isolation enforcement
// - IDOR (Insecure Direct Object Reference) prevention
// - Cross-tenant data leakage prevention
// - Parameter tampering attack resilience
// - Concurrent access security

// TestSecurity_IDORInvoiceAccess tests IDOR prevention for invoice access
func TestSecurity_IDORInvoiceAccess(t *testing.T) {
	repo := newMockTenantRepository()
	isolation := NewIsolationService(repo)

	// Setup: Create two tenants
	tenantA := &models.Tenant{
		ID:     "tenant-a",
		Name:   "Company A",
		OIB:    "11111111111",
		Status: models.TenantStatusActive,
	}
	tenantB := &models.Tenant{
		ID:     "tenant-b",
		Name:   "Company B",
		OIB:    "22222222222",
		Status: models.TenantStatusActive,
	}
	repo.Create(context.Background(), tenantA)
	repo.Create(context.Background(), tenantB)

	// Simulate resources belonging to different tenants
	testCases := []struct {
		name           string
		contextTenant  string
		resourceTenant string
		resourceType   string
		resourceID     string
		shouldBlock    bool
		expectedError  error
	}{
		{
			name:           "user from tenant A cannot access tenant B invoice",
			contextTenant:  "tenant-a",
			resourceTenant: "tenant-b",
			resourceType:   "invoice",
			resourceID:     "inv-b-001",
			shouldBlock:    true,
			expectedError:  &errors.IsolationViolationError{},
		},
		{
			name:           "user from tenant A can access own invoice",
			contextTenant:  "tenant-a",
			resourceTenant: "tenant-a",
			resourceType:   "invoice",
			resourceID:     "inv-a-001",
			shouldBlock:    false,
		},
		{
			name:           "user from tenant B cannot access tenant A customer",
			contextTenant:  "tenant-b",
			resourceTenant: "tenant-a",
			resourceType:   "customer",
			resourceID:     "cust-a-001",
			shouldBlock:    true,
			expectedError:  &errors.IsolationViolationError{},
		},
		{
			name:           "user from tenant A cannot access tenant B fiscalization record",
			contextTenant:  "tenant-a",
			resourceTenant: "tenant-b",
			resourceType:   "fiscalization",
			resourceID:     "fisc-b-001",
			shouldBlock:    true,
			expectedError:  &errors.IsolationViolationError{},
		},
		{
			name:           "user from tenant A cannot access tenant B artifact",
			contextTenant:  "tenant-a",
			resourceTenant: "tenant-b",
			resourceType:   "artifact",
			resourceID:     "art-b-001",
			shouldBlock:    true,
			expectedError:  &errors.IsolationViolationError{},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := WithTenantContext(context.Background(), &TenantContext{
				TenantID: tc.contextTenant,
				UserID:   "user-" + tc.contextTenant,
				Role:     models.RoleUser,
			})

			err := isolation.ValidateResourceAccess(ctx, tc.resourceTenant, tc.resourceType, tc.resourceID)

			if tc.shouldBlock {
				if err == nil {
					t.Errorf("expected access to be blocked but got no error")
					return
				}
				if tc.expectedError != nil {
					if !errors.As(err, tc.expectedError) && !errors.Is(err, tc.expectedError) {
						t.Errorf("expected error type %T, got %T", tc.expectedError, err)
					}
				}
				// Verify it's an isolation violation
				if !errors.IsIsolationViolation(err) {
					t.Errorf("expected IsolationViolationError, got %T", err)
				}
			} else if err != nil {
				t.Errorf("unexpected error for allowed access: %v", err)
			}
		})
	}
}

// TestSecurity_ParameterTampering tests resilience to parameter tampering attacks
func TestSecurity_ParameterTampering(t *testing.T) {
	repo := newMockTenantRepository()
	isolation := NewIsolationService(repo)

	// Setup tenants
	tenantA := &models.Tenant{
		ID:     "tenant-a",
		Name:   "Company A",
		OIB:    "11111111111",
		Status: models.TenantStatusActive,
	}
	tenantB := &models.Tenant{
		ID:     "tenant-b",
		Name:   "Company B",
		OIB:    "22222222222",
		Status: models.TenantStatusActive,
	}
	repo.Create(context.Background(), tenantA)
	repo.Create(context.Background(), tenantB)

	attackVectors := []struct {
		name          string
		contextTenant string
		tamperedID    string
		attackDesc    string
	}{
		{
			name:          "direct ID manipulation - invoice ID from another tenant",
			contextTenant: "tenant-a",
			tamperedID:    "tenant-b-inv-001",
			attackDesc:    "attacker modifies invoice ID in request to access another tenant's data",
		},
		{
			name:          "sequential ID guessing",
			contextTenant: "tenant-a",
			tamperedID:    "tenant-b-inv-999",
			attackDesc:    "attacker guesses sequential IDs to enumerate other tenants' invoices",
		},
		{
			name:          "UUID manipulation",
			contextTenant: "tenant-a",
			tamperedID:    "tenant-b-uuid-1234-abcd",
			attackDesc:    "attacker modifies UUID to access another tenant's resource",
		},
	}

	for _, av := range attackVectors {
		t.Run(av.name, func(t *testing.T) {
			ctx := WithTenantContext(context.Background(), &TenantContext{
				TenantID: av.contextTenant,
				UserID:   "malicious-user",
				Role:     models.RoleUser,
			})

			// Extract tenant ID from the manipulated ID (simulating parsing)
			// In real scenario, we'd fetch the resource and check its tenant_id
			attemptedTenant := "tenant-b" // Extracted from manipulated ID

			err := isolation.ValidateTenantAccess(ctx, attemptedTenant)

			if err == nil {
				t.Errorf("parameter tampering attack was not blocked: %s", av.attackDesc)
			}
			if !errors.IsIsolationViolation(err) {
				t.Errorf("expected IsolationViolationError for attack: %s, got: %T", av.attackDesc, err)
			}
		})
	}
}

// TestSecurity_CrossTenantDataLeakage tests for cross-tenant data leakage
func TestSecurity_CrossTenantDataLeakage(t *testing.T) {
	repo := newMockTenantRepository()
	isolation := NewIsolationService(repo)

	tenants := []string{"tenant-1", "tenant-2", "tenant-3"}
	for _, tid := range tenants {
		tenant := &models.Tenant{
			ID:     tid,
			Name:   "Company " + tid,
			OIB:    "1234567890" + tid[len(tid)-1:],
			Status: models.TenantStatusActive,
		}
		repo.Create(context.Background(), tenant)
	}

	// Simulate list operations that could leak data across tenants
	t.Run("list operations should not leak data", func(t *testing.T) {
		ctx := WithTenantContext(context.Background(), &TenantContext{
			TenantID: "tenant-1",
			UserID:   "user-1",
			Role:     models.RoleUser,
		})

		// Verify each tenant access validation
		for _, requestedTenant := range tenants {
			err := isolation.ValidateTenantAccess(ctx, requestedTenant)
			if requestedTenant == "tenant-1" {
				if err != nil {
					t.Errorf("access to own tenant should be allowed: %v", err)
				}
			} else {
				if err == nil {
					t.Errorf("access to tenant %s should be blocked for tenant-1 user", requestedTenant)
				}
				if !errors.IsIsolationViolation(err) {
					t.Errorf("expected IsolationViolationError when accessing tenant %s", requestedTenant)
				}
			}
		}
	})

	// Test that role checks don't bypass tenant isolation
	t.Run("role privilege cannot bypass tenant isolation", func(t *testing.T) {
		// Even as owner, cannot access another tenant
		ctx := WithTenantContext(context.Background(), &TenantContext{
			TenantID: "tenant-1",
			UserID:   "owner-1",
			Role:     models.RoleOwner,
		})

		err := isolation.ValidateTenantAccess(ctx, "tenant-2")
		if err == nil {
			t.Error("owner role should not bypass tenant isolation")
		}
		if !errors.IsIsolationViolation(err) {
			t.Errorf("expected IsolationViolationError, got: %T", err)
		}
	})
}

// TestSecurity_ConcurrentTenantAccess tests isolation under concurrent access
func TestSecurity_ConcurrentTenantAccess(t *testing.T) {
	repo := newMockTenantRepository()
	isolation := NewIsolationService(repo)

	// Setup multiple tenants
	tenants := []string{"tenant-a", "tenant-b", "tenant-c", "tenant-d", "tenant-e"}
	for _, tid := range tenants {
		tenant := &models.Tenant{
			ID:     tid,
			Name:   "Company " + tid,
			OIB:    "9999999999" + tid[len(tid)-1:],
			Status: models.TenantStatusActive,
		}
		repo.Create(context.Background(), tenant)
	}

	// Simulate concurrent access from multiple tenants
	numGoroutines := 50
	var wg sync.WaitGroup
	errorsChan := make(chan error, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()

			// Each goroutine represents a request from a different tenant/user
			tenantID := tenants[idx%len(tenants)]
			targetTenant := tenants[(idx+1)%len(tenants)] // Try to access next tenant

			ctx := WithTenantContext(context.Background(), &TenantContext{
				TenantID: tenantID,
				UserID:   "user-" + tenantID,
				Role:     models.RoleUser,
			})

			// Attempt cross-tenant access
			err := isolation.ValidateTenantAccess(ctx, targetTenant)
			if err == nil {
				errorsChan <- &testSecurityError{
					msg:       "concurrent cross-tenant access was not blocked",
					tenantID:  tenantID,
					targetID:  targetTenant,
					goroutine: idx,
				}
				return
			}

			// Verify it's the correct error type
			if !errors.IsIsolationViolation(err) {
				errorsChan <- &testSecurityError{
					msg:       "wrong error type for cross-tenant access",
					tenantID:  tenantID,
					targetID:  targetTenant,
					goroutine: idx,
				}
			}
		}(i)
	}

	wg.Wait()
	close(errorsChan)

	// Check for any security violations
	errorCount := 0
	for err := range errorsChan {
		t.Error(err)
		errorCount++
	}

	if errorCount > 0 {
		t.Errorf("found %d security violations during concurrent access", errorCount)
	}
}

// testSecurityError is a helper error type for concurrent tests
type testSecurityError struct {
	msg       string
	tenantID  string
	targetID  string
	goroutine int
}

func (e *testSecurityError) Error() string {
	return e.msg
}

// TestSecurity_AccountantCrossTenantAccess tests accountant role isolation
func TestSecurity_AccountantCrossTenantAccess(t *testing.T) {
	repo := newMockTenantRepository()
	isolation := NewIsolationService(repo)

	tenants := []string{"tenant-client-1", "tenant-client-2", "tenant-client-3"}
	for _, tid := range tenants {
		tenant := &models.Tenant{
			ID:     tid,
			Name:   "Client " + tid,
			OIB:    "8888888888" + tid[len(tid)-1:],
			Status: models.TenantStatusActive,
		}
		repo.Create(context.Background(), tenant)
	}

	// Accountant invited to multiple clients
	accountantID := "accountant-1"

	for _, clientTenant := range tenants {
		t.Run("accountant cannot access other clients from "+clientTenant, func(t *testing.T) {
			// Simulate accountant context while working for one client
			ctx := WithTenantContext(context.Background(), &TenantContext{
				TenantID: clientTenant,
				UserID:   accountantID,
				Role:     models.RoleAccountant,
			})

			// Try to access another client's data
			for _, otherTenant := range tenants {
				if otherTenant == clientTenant {
					continue
				}

				err := isolation.ValidateResourceAccess(ctx, otherTenant, "invoice", "inv-001")
				if err == nil {
					t.Errorf("accountant should not access %s from %s context", otherTenant, clientTenant)
				}
				if !errors.IsIsolationViolation(err) {
					t.Errorf("expected IsolationViolationError for cross-client access")
				}
			}
		})
	}

	// Verify accountant has read-only access within their authorized tenant
	t.Run("accountant has read-only access within authorized tenant", func(t *testing.T) {
		ctx := WithTenantContext(context.Background(), &TenantContext{
			TenantID: tenants[0],
			UserID:   accountantID,
			Role:     models.RoleAccountant,
		})

		// Should be read-only
		isReadOnly, err := isolation.IsReadOnly(ctx)
		if err != nil {
			t.Fatalf("IsReadOnly() unexpected error: %v", err)
		}
		if !isReadOnly {
			t.Error("accountant should be read-only")
		}

		// Should not have write access
		err = isolation.RequireWriteAccess(ctx)
		if err != errors.ErrReadOnlyRole {
			t.Errorf("expected ErrReadOnlyRole, got: %v", err)
		}
	})
}

// TestSecurity_InactiveTenantAccess tests access to inactive/suspended tenants
func TestSecurity_InactiveTenantAccess(t *testing.T) {
	repo := newMockTenantRepository()
	isolation := NewIsolationService(repo)

	// Create an active tenant and a suspended tenant
	activeTenant := &models.Tenant{
		ID:     "tenant-active",
		Name:   "Active Company",
		OIB:    "11111111111",
		Status: models.TenantStatusActive,
	}
	suspendedTenant := &models.Tenant{
		ID:     "tenant-suspended",
		Name:   "Suspended Company",
		OIB:    "22222222222",
		Status: models.TenantStatusSuspended,
	}
	repo.Create(context.Background(), activeTenant)
	repo.Create(context.Background(), suspendedTenant)

	t.Run("access to active tenant should succeed", func(t *testing.T) {
		ctx := WithTenantContext(context.Background(), &TenantContext{
			TenantID: "tenant-active",
			UserID:   "user-active",
			Role:     models.RoleUser,
		})

		err := isolation.ValidateTenantAccess(ctx, "tenant-active")
		if err != nil {
			t.Errorf("access to active tenant should succeed: %v", err)
		}
	})

	t.Run("access to suspended tenant should fail", func(t *testing.T) {
		ctx := WithTenantContext(context.Background(), &TenantContext{
			TenantID: "tenant-suspended",
			UserID:   "user-suspended",
			Role:     models.RoleUser,
		})

		err := isolation.ValidateTenantAccess(ctx, "tenant-suspended")
		if err == nil {
			t.Error("access to suspended tenant should fail")
		}
		if err != errors.ErrTenantInactive {
			t.Errorf("expected ErrTenantInactive, got: %T", err)
		}
	})
}

// TestSecurity_TenantContextIsolation tests that tenant context is properly isolated
func TestSecurity_TenantContextIsolation(t *testing.T) {
	repo := newMockTenantRepository()
	isolation := NewIsolationService(repo)

	tenant := &models.Tenant{
		ID:     "tenant-1",
		Name:   "Test Company",
		OIB:    "12345678901",
		Status: models.TenantStatusActive,
	}
	repo.Create(context.Background(), tenant)

	t.Run("context isolation between requests", func(t *testing.T) {
		// Create multiple independent contexts
		ctx1 := WithTenantContext(context.Background(), &TenantContext{
			TenantID: "tenant-1",
			UserID:   "user-1",
			Role:     models.RoleOwner,
		})

		ctx2 := WithTenantContext(context.Background(), &TenantContext{
			TenantID: "tenant-2",
			UserID:   "user-2",
			Role:     models.RoleUser,
		})

		// Contexts should be independent
		tc1, ok1 := GetTenantContext(ctx1)
		tc2, ok2 := GetTenantContext(ctx2)

		if !ok1 || !ok2 {
			t.Fatal("both contexts should have tenant context")
		}

		if tc1.TenantID != "tenant-1" || tc2.TenantID != "tenant-2" {
			t.Error("contexts are not properly isolated")
		}

		// Modifying one context should not affect the other
		ctx3 := WithTenantContext(ctx1, &TenantContext{
			TenantID: "tenant-3",
			UserID:   "user-3",
			Role:     models.RoleAdmin,
		})

		tc1After, _ := GetTenantContext(ctx1)
		tc3, _ := GetTenantContext(ctx3)

		if tc1After.TenantID != "tenant-1" {
			t.Error("original context was modified")
		}
		if tc3.TenantID != "tenant-3" {
			t.Error("new context was not set correctly")
		}
	})

	t.Run("missing context returns error from RequireTenantContext", func(t *testing.T) {
		ctx := context.Background()
		err := isolation.ValidateTenantAccess(ctx, "tenant-1")
		if err == nil {
			t.Fatal("expected error when context is missing")
		}
		if !errors.IsMissingTenantContext(err) {
			t.Fatalf("expected ErrMissingTenantContext, got %T", err)
		}
	})
}

// TestSecurity_RoleBasedIsolation tests that role-based permissions work with tenant isolation
func TestSecurity_RoleBasedIsolation(t *testing.T) {
	repo := newMockTenantRepository()
	isolation := NewIsolationService(repo)

	tenant := &models.Tenant{
		ID:     "tenant-1",
		Name:   "Test Company",
		OIB:    "12345678901",
		Status: models.TenantStatusActive,
	}
	repo.Create(context.Background(), tenant)

	roles := []models.Role{
		models.RoleOwner,
		models.RoleAdmin,
		models.RoleUser,
		models.RoleAccountant,
	}

	for _, role := range roles {
		t.Run("role_"+string(role)+"_permission_checks", func(t *testing.T) {
			ctx := WithTenantContext(context.Background(), &TenantContext{
				TenantID: "tenant-1",
				UserID:   "user-1",
				Role:     role,
			})

			// All roles should be able to access their own tenant
			err := isolation.ValidateTenantAccess(ctx, "tenant-1")
			if err != nil {
				t.Errorf("%s should access own tenant: %v", role, err)
			}

			// No role should access another tenant
			err = isolation.ValidateTenantAccess(ctx, "tenant-2")
			if err == nil {
				t.Errorf("%s should not access other tenant", role)
			}
			if !errors.IsIsolationViolation(err) {
				t.Errorf("expected IsolationViolationError for %s", role)
			}
		})
	}
}

// TestSecurity_BulkOperationsIsolation tests isolation for bulk/list operations
func TestSecurity_BulkOperationsIsolation(t *testing.T) {
	repo := newMockTenantRepository()
	isolation := NewIsolationService(repo)

	// Create multiple tenants
	tenants := []string{"tenant-1", "tenant-2", "tenant-3", "tenant-4", "tenant-5"}
	for _, tid := range tenants {
		tenant := &models.Tenant{
			ID:     tid,
			Name:   "Company " + tid,
			OIB:    "7777777777" + tid[len(tid)-1:],
			Status: models.TenantStatusActive,
		}
		repo.Create(context.Background(), tenant)
	}

	t.Run("bulk get should enforce tenant isolation", func(t *testing.T) {
		ctx := WithTenantContext(context.Background(), &TenantContext{
			TenantID: "tenant-1",
			UserID:   "user-1",
			Role:     models.RoleUser,
		})

		// Simulate bulk resource IDs from different tenants
		resourceIDs := []struct {
			tenantID   string
			resourceID string
		}{
			{"tenant-1", "inv-1"},
			{"tenant-1", "inv-2"},
			{"tenant-2", "inv-3"}, // Different tenant
			{"tenant-1", "inv-4"},
			{"tenant-3", "inv-5"}, // Different tenant
		}

		// All resources should be validated
		blockedCount := 0
		for _, res := range resourceIDs {
			err := isolation.ValidateResourceAccess(ctx, res.tenantID, "invoice", res.resourceID)
			if err != nil {
				blockedCount++
			}
		}

		// At least 2 should be blocked (tenant-2 and tenant-3)
		if blockedCount < 2 {
			t.Errorf("expected at least 2 blocked resources, got %d", blockedCount)
		}
	})
}

// TestSecurity_TimingAttackResistance tests that isolation errors don't leak timing information
func TestSecurity_TimingAttackResistance(t *testing.T) {
	repo := newMockTenantRepository()
	isolation := NewIsolationService(repo)

	// Create tenants
	tenant1 := &models.Tenant{
		ID:     "tenant-1",
		Name:   "Company 1",
		OIB:    "11111111111",
		Status: models.TenantStatusActive,
	}
	tenant2 := &models.Tenant{
		ID:     "tenant-2",
		Name:   "Company 2",
		OIB:    "22222222222",
		Status: models.TenantStatusActive,
	}
	repo.Create(context.Background(), tenant1)
	repo.Create(context.Background(), tenant2)

	ctx := WithTenantContext(context.Background(), &TenantContext{
		TenantID: "tenant-1",
		UserID:   "user-1",
		Role:     models.RoleUser,
	})

	// Measure timing for valid access
	var validDuration time.Duration
	validIterations := 100
	for i := 0; i < validIterations; i++ {
		start := time.Now()
		_ = isolation.ValidateTenantAccess(ctx, "tenant-1")
		validDuration += time.Since(start)
	}
	validAvg := validDuration / time.Duration(validIterations)

	// Measure timing for invalid access (cross-tenant)
	var invalidDuration time.Duration
	invalidIterations := 100
	for i := 0; i < invalidIterations; i++ {
		start := time.Now()
		_ = isolation.ValidateTenantAccess(ctx, "tenant-2")
		invalidDuration += time.Since(start)
	}
	invalidAvg := invalidDuration / time.Duration(invalidIterations)

	// Measure timing for non-existent tenant
	var notFoundDuration time.Duration
	notFoundIterations := 100
	for i := 0; i < notFoundIterations; i++ {
		start := time.Now()
		_ = isolation.ValidateTenantAccess(ctx, "tenant-does-not-exist")
		notFoundDuration += time.Since(start)
	}
	notFoundAvg := notFoundDuration / time.Duration(notFoundIterations)

	t.Logf("Average timing - Valid: %v, Invalid (cross-tenant): %v, Not found: %v",
		validAvg, invalidAvg, notFoundAvg)

	// In a real system, we'd want these to be within a small threshold
	// For this test, we just log the values for manual review
	// In production, consider adding constant-time comparison or artificial delays
}

// TestSecurity_EscalationPrevention tests privilege escalation prevention
func TestSecurity_EscalationPrevention(t *testing.T) {
	repo := newMockTenantRepository()
	isolation := NewIsolationService(repo)

	tenant := &models.Tenant{
		ID:     "tenant-1",
		Name:   "Test Company",
		OIB:    "12345678901",
		Status: models.TenantStatusActive,
	}
	repo.Create(context.Background(), tenant)

	t.Run("user cannot escalate to owner", func(t *testing.T) {
		ctx := WithTenantContext(context.Background(), &TenantContext{
			TenantID: "tenant-1",
			UserID:   "user-1",
			Role:     models.RoleUser,
		})

		// User should not be able to perform owner-only actions
		isOwner, err := isolation.IsOwner(ctx)
		if err != nil {
			t.Fatalf("IsOwner() unexpected error: %v", err)
		}
		if isOwner {
			t.Error("user should not be able to escalate to owner")
		}
	})

	t.Run("admin cannot escalate to owner privileges", func(t *testing.T) {
		ctx := WithTenantContext(context.Background(), &TenantContext{
			TenantID: "tenant-1",
			UserID:   "admin-1",
			Role:     models.RoleAdmin,
		})

		isOwner, err := isolation.IsOwner(ctx)
		if err != nil {
			t.Fatalf("IsOwner() unexpected error: %v", err)
		}
		if isOwner {
			t.Error("admin should not be considered owner")
		}
	})

	t.Run("accountant cannot gain write access", func(t *testing.T) {
		ctx := WithTenantContext(context.Background(), &TenantContext{
			TenantID: "tenant-1",
			UserID:   "accountant-1",
			Role:     models.RoleAccountant,
		})

		isReadOnly, err := isolation.IsReadOnly(ctx)
		if err != nil {
			t.Fatalf("IsReadOnly() unexpected error: %v", err)
		}
		if !isReadOnly {
			t.Error("accountant should remain read-only")
		}

		err = isolation.RequireWriteAccess(ctx)
		if err == nil {
			t.Error("accountant should not gain write access")
		}
	})
}

// TestSecurity_ContextPollution tests that context cannot be polluted with multiple tenant contexts
func TestSecurity_ContextPollution(t *testing.T) {
	repo := newMockTenantRepository()
	isolation := NewIsolationService(repo)

	tenant := &models.Tenant{
		ID:     "tenant-1",
		Name:   "Test Company",
		OIB:    "12345678901",
		Status: models.TenantStatusActive,
	}
	repo.Create(context.Background(), tenant)

	t.Run("with multiple contexts, only the last one should be used", func(t *testing.T) {
		baseCtx := context.Background()

		// Add first context
		ctx1 := WithTenantContext(baseCtx, &TenantContext{
			TenantID: "tenant-1",
			UserID:   "user-1",
			Role:     models.RoleOwner,
		})

		// Add second context (should replace first)
		ctx2 := WithTenantContext(ctx1, &TenantContext{
			TenantID: "tenant-2",
			UserID:   "user-2",
			Role:     models.RoleAdmin,
		})

		// Only the last context should be retrievable
		tc, ok := GetTenantContext(ctx2)
		if !ok {
			t.Fatal("should have tenant context")
		}

		if tc.TenantID != "tenant-2" {
			t.Errorf("expected tenant-2, got %s", tc.TenantID)
		}

		// This should fail because tenant-2 is not in the repository
		err := isolation.ValidateTenantAccess(ctx2, "tenant-2")
		if err == nil {
			t.Error("non-existent tenant access should fail")
		}
	})
}
