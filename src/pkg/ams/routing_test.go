package ams

import (
	"crypto/sha256"
	"encoding/base32"
	"strings"
	"testing"
)

// TestRouting_ParticipantIDUniqueness tests that different OIBs produce different participant IDs
func TestRouting_ParticipantIDUniqueness(t *testing.T) {
	oibs := []string{
		"12345678901",
		"12345678902",
		"98765432109",
		"11111111111",
		"99999999999",
	}

	ids := make(map[string]string)
	for _, oib := range oibs {
		participantID := BuildParticipantIdentifier(oib, Code9934)
		// Check that same OIB always produces same ID
		if BuildParticipantIdentifier(oib, Code9934) != participantID {
			t.Errorf("participant ID for OIB %s is not deterministic", oib)
		}
		// Check that different OIBs produce different IDs
		if existing, found := ids[participantID]; found {
			t.Errorf("OIB %s and %s produced same participant ID: %s", existing, oib, participantID)
		}
		ids[participantID] = oib
	}
}

// TestRouting_DNSQueryNameDeterminism tests that DNS query names are deterministic
func TestRouting_DNSQueryNameDeterminism(t *testing.T) {
	participantID := "iso6523-actorid-upis::9934:12345678901"
	env := EnvironmentProd

	// Generate multiple times and verify they're identical
	results := make([]string, 10)
	for i := 0; i < 10; i++ {
		results[i] = BuildDNSQueryName(participantID, env)
	}

	for i := 1; i < len(results); i++ {
		if results[i] != results[0] {
			t.Errorf("DNS query name is not deterministic: got %s, want %s", results[i], results[0])
		}
	}
}

// TestRouting_DNSQueryNameCorrectness tests that DNS query names are constructed correctly
func TestRouting_DNSQueryNameCorrectness(t *testing.T) {
	tests := []struct {
		name          string
		oib           string
		env           Environment
		wantContains  []string
		dontContain   []string
	}{
		{
			name: "production environment",
			oib:  "12345678901",
			env:  EnvironmentProd,
		wantContains: []string{
				"iso6523-actorid-upis",
				"prod.ams.porezna-uprava.hr",
			},
		dontContain: []string{
			"demo",
		},
		},
		{
			name: "demo environment",
			oib:  "12345678901",
			env:  EnvironmentDemo,
		wantContains: []string{
				"iso6523-actorid-upis",
				"demo.ams.porezna-uprava.hr",
			},
		dontContain: []string{
			"prod",
		},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			participantID := BuildParticipantIdentifier(tt.oib, Code9934)
			queryName := BuildDNSQueryName(participantID, tt.env)

			// Check required substrings
			for _, mustContain := range tt.wantContains {
				if !strings.Contains(queryName, mustContain) {
					t.Errorf("DNS query name does not contain %s: %s", mustContain, queryName)
				}
			}

			// Check forbidden substrings
			for _, mustNotContain := range tt.dontContain {
				if strings.Contains(queryName, mustNotContain) {
					t.Errorf("DNS query name should not contain %s: %s", mustNotContain, queryName)
				}
			}

			// Verify no padding characters
			if strings.Contains(queryName, "=") {
				t.Errorf("DNS query name should not contain padding characters: %s", queryName)
			}
		})
	}
}

// TestRouting_EnvironmentIsolation tests that demo and prod environments don't interfere
func TestRouting_EnvironmentIsolation(t *testing.T) {
	oib := "12345678901"
	participantID := BuildParticipantIdentifier(oib, Code9934)

	demoQuery := BuildDNSQueryName(participantID, EnvironmentDemo)
	prodQuery := BuildDNSQueryName(participantID, EnvironmentProd)

	// The only difference should be demo vs prod in the domain
	if demoQuery == prodQuery {
		t.Error("demo and prod DNS query names should be different")
	}

	// Verify demo has demo domain
	if !strings.Contains(demoQuery, "demo.ams.porezna-uprava.hr") {
		t.Errorf("demo query should contain demo domain: %s", demoQuery)
	}

	// Verify prod has prod domain
	if !strings.Contains(prodQuery, "prod.ams.porezna-uprava.hr") {
		t.Errorf("prod query should contain prod domain: %s", prodQuery)
	}

	// Verify demo doesn't have prod domain
	if strings.Contains(demoQuery, "prod.ams.porezna-uprava.hr") {
		t.Errorf("demo query should not contain prod domain: %s", demoQuery)
	}

	// Verify prod doesn't have demo domain
	if strings.Contains(prodQuery, "demo.ams.porezna-uprava.hr") {
		t.Errorf("prod query should not contain demo domain: %s", prodQuery)
	}
}

// TestRouting_HashUniqueness tests that different OIBs produce different hashes
func TestRouting_HashUniqueness(t *testing.T) {
	oibs := []string{
		"12345678901",
		"12345678902", // Single digit difference
		"98765432109",
	}

	hashes := make(map[string]string)
	for _, oib := range oibs {
		participantID := BuildParticipantIdentifier(oib, Code9934)
		queryName := BuildDNSQueryName(participantID, EnvironmentProd)

		// Extract the hash part (first part before first dot)
		parts := strings.SplitN(queryName, ".", 2)
		if len(parts) < 2 {
			t.Fatalf("unexpected DNS query name format: %s", queryName)
		}
		hash := parts[0]

		// Check that different OIBs produce different hashes
		if existing, found := hashes[hash]; found {
			t.Errorf("OIB %s and %s produced same hash: %s", existing, oib, hash)
		}
		hashes[hash] = oib
	}
}

// TestRouting_SimilarOIDsDontCollide tests that similar OIBs don't produce similar routing
func TestRouting_SimilarOIDsDontCollide(t *testing.T) {
	pairs := [][]string{
		{"12345678901", "12345678902"},
		{"12345678901", "02345678901"},
		{"12345678901", "12345678910"},
	}

	for _, pair := range pairs {
		oib1, oib2 := pair[0], pair[1]

		id1 := BuildParticipantIdentifier(oib1, Code9934)
		id2 := BuildParticipantIdentifier(oib2, Code9934)

		if id1 == id2 {
			t.Errorf("similar OIBs %s and %s produced same participant ID: %s", oib1, oib2, id1)
		}

		query1 := BuildDNSQueryName(id1, EnvironmentProd)
		query2 := BuildDNSQueryName(id2, EnvironmentProd)

		if query1 == query2 {
			t.Errorf("similar OIBs %s and %s produced same DNS query name: %s", oib1, oib2, query1)
		}
	}
}

// TestRouting_ISO6523CodeVariation tests that different ISO6523 codes produce different routing
func TestRouting_ISO6523CodeVariation(t *testing.T) {
	oib := "12345678901"

	codes := []ISO6523Code{
		Code9934,
		"0088", // GLN
		"0191", // DE
	}

	ids := make(map[string]string)
	for _, code := range codes {
		participantID := BuildParticipantIdentifier(oib, code)

		// Verify the code is in the participant ID
		if !strings.Contains(participantID, string(code)) {
			t.Errorf("participant ID does not contain ISO6523 code %s: %s", code, participantID)
		}

		// Verify different codes produce different IDs
		if existing, found := ids[participantID]; found {
			t.Errorf("code %s and %s produced same participant ID: %s", existing, code, participantID)
		}
		ids[participantID] = string(code)
	}

	// Verify all IDs are different
	if len(ids) != len(codes) {
		t.Error("different ISO6523 codes should produce different participant IDs")
	}
}

// TestRouting_DNSQueryNameFormat verifies the exact format of DNS query names
func TestRouting_DNSQueryNameFormat(t *testing.T) {
	oib := "12345678901"
	participantID := BuildParticipantIdentifier(oib, Code9934)
	queryName := BuildDNSQueryName(participantID, EnvironmentProd)

	// Expected format: <hash>.iso6523-actorid-upis.prod.ams.porezna-uprava.hr
	// where <hash> is base32 encoded SHA-256 hash without padding

	// Verify it has the right number of parts
	parts := strings.Split(queryName, ".")
	if len(parts) != 4 {
		t.Errorf("expected 4 parts in DNS query name, got %d: %s", len(parts), queryName)
	}

	// Verify the parts
	hashPart := parts[0]
	schemePart := parts[1]
	domainPart := strings.Join(parts[2:], ".")

	if schemePart != "iso6523-actorid-upis" {
		t.Errorf("expected scheme 'iso6523-actorid-upis', got %s", schemePart)
	}

	if domainPart != "prod.ams.porezna-uprava.hr" {
		t.Errorf("expected domain 'prod.ams.porezna-uprava.hr', got %s", domainPart)
	}

	// Verify hash is valid base32 without padding
	if strings.Contains(hashPart, "=") {
		t.Errorf("hash part should not contain padding: %s", hashPart)
	}

	// Verify we can decode the hash
	_, err := base32.StdEncoding.DecodeString(hashPart + strings.Repeat("=", (8-len(hashPart)%8)%8))
	if err != nil {
		t.Errorf("hash part is not valid base32: %s (%v)", hashPart, err)
	}
}

// TestRouting_HashCorrectness verifies the hash is computed correctly
func TestRouting_HashCorrectness(t *testing.T) {
	oib := "12345678901"
	participantID := BuildParticipantIdentifier(oib, Code9934)

	// Compute expected hash
	expectedHash := sha256.Sum256([]byte(participantID))
	expectedHashBase32 := base32.StdEncoding.EncodeToString(expectedHash[:])

	// Strip padding
	expectedHashStripped := expectedHashBase32
	for len(expectedHashStripped) > 0 && expectedHashStripped[len(expectedHashStripped)-1] == '=' {
		expectedHashStripped = expectedHashStripped[:len(expectedHashStripped)-1]
	}

	// Build DNS query name
	queryName := BuildDNSQueryName(participantID, EnvironmentProd)

	// Extract hash part
	parts := strings.SplitN(queryName, ".", 2)
	if len(parts) < 2 {
		t.Fatalf("unexpected DNS query name format: %s", queryName)
	}
	actualHash := parts[0]

	if actualHash != expectedHashStripped {
		t.Errorf("hash mismatch: got %s, want %s", actualHash, expectedHashStripped)
	}
}

// TestRouting_EdgeCases tests edge cases in routing
func TestRouting_EdgeCases(t *testing.T) {
	tests := []struct {
		name string
		oib  string
		want string
	}{
		{
			name: "all same digits",
			oib:  "11111111111",
		want: "iso6523-actorid-upis::9934:11111111111",
		},
		{
			name: "all zeros",
			oib:  "00000000000",
		want: "iso6523-actorid-upis::9934:00000000000",
		},
		{
			name: "sequential",
			oib:  "12345678901",
		want: "iso6523-actorid-upis::9934:12345678901",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			participantID := BuildParticipantIdentifier(tt.oib, Code9934)
			if participantID != tt.want {
				t.Errorf("BuildParticipantIdentifier(%s) = %s, want %s", tt.oib, participantID, tt.want)
			}

			// Verify DNS query name is generated
			queryName := BuildDNSQueryName(participantID, EnvironmentProd)
			if queryName == "" {
				t.Error("DNS query name should not be empty")
			}
		})
	}
}

// TestRouting_NoCrossEnvironmentRouting tests that demo OIBs don't accidentally route to prod
func TestRouting_NoCrossEnvironmentRouting(t *testing.T) {
	oib := "12345678901"
	participantID := BuildParticipantIdentifier(oib, Code9934)

	demoQuery := BuildDNSQueryName(participantID, EnvironmentDemo)
	prodQuery := BuildDNSQueryName(participantID, EnvironmentProd)

	// Both should have the same hash (same participant ID)
	demoParts := strings.SplitN(demoQuery, ".", 2)
	prodParts := strings.SplitN(prodQuery, ".", 2)

	if demoParts[0] != prodParts[0] {
		t.Error("hash should be the same across environments")
	}

	// But different domains
	if demoParts[1] == prodParts[1] {
		t.Error("domains should be different across environments")
	}
}
