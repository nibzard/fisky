package ubl

import (
	"fmt"
	"sync"
)

// Profile represents a UBL profile configuration for eRačun generation.
// Profiles allow versioning of CustomizationID, ProfileID, and national extensions.
type Profile struct {
	// Unique identifier for this profile configuration
	ID string

	// CustomizationID identifies the specific customization of UBL being used
	// For Croatia eRačun, this follows the EN 16931 profile format
	CustomizationID string

	// ProfileID identifies the business process profile
	// For Croatia, this follows the national eRačun profile
	ProfileID string

	// Namespace definitions for XML generation
	Namespaces Namespaces

	// Country code for national extensions (e.g., "HR" for Croatia)
	CountryCode string

	// Participant ID scheme for OIB (ISO6523 code 9934)
	ParticipantIDScheme string
}

// Namespaces defines the XML namespaces for UBL document generation
type Namespaces struct {
	// Main UBL namespace
	UBL string

	// cac: Common Aggregate Components
	CAC string

	// cbc: Common Basic Components
	CBC string

	// National extensions namespace (optional)
	Extension string

	// Additional namespaces for specific profiles
	Additional map[string]string
}

// croatiaERacunProfile returns the Croatia eRačun profile for production
func croatiaERacunProfile() *Profile {
	return &Profile{
		ID:          "croatia-eracun-1.0",
		CustomizationID: "urn:cen.eu:en16931:2017#compliant#urn:fdc:peppol.eu:2017:poacc:billing:3.0",
		ProfileID:   "urn:fdc:peppol.eu:2017:poacc:billing:01:1.0",
		CountryCode: "HR",
		ParticipantIDScheme: "0192", // ISO6523 ICD for OIB in Croatia
		Namespaces: Namespaces{
			UBL:  "urn:oasis:names:specification:ubl:schema:xsd:Invoice-2",
			CAC:  "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2",
			CBC:  "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2",
			Extension: "urn:finance:te:eracun:schema:ares:2021",
			Additional: map[string]string{
				"xsi": "http://www.w3.org/2001/XMLSchema-instance",
				"ext": "urn:finance:te:eracun:schema:ares:2021",
			},
		},
	}
}

// croatiaERacunDemoProfile returns the Croatia eRačun profile for demo/testing
func croatiaERacunDemoProfile() *Profile {
	return &Profile{
		ID:          "croatia-eracun-demo-1.0",
		CustomizationID: "urn:cen.eu:en16931:2017#compliant#urn:fdc:peppol.eu:2017:poacc:billing:3.0",
		ProfileID:   "urn:fdc:peppol.eu:2017:poacc:billing:01:1.0",
		CountryCode: "HR",
		ParticipantIDScheme: "0192", // ISO6523 ICD for OIB in Croatia
		Namespaces: Namespaces{
			UBL:  "urn:oasis:names:specification:ubl:schema:xsd:Invoice-2",
			CAC:  "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2",
			CBC:  "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2",
			Extension: "urn:finance:te:eracun:schema:ares:2021",
			Additional: map[string]string{
				"xsi": "http://www.w3.org/2001/XMLSchema-instance",
				"ext": "urn:finance:te:eracun:schema:ares:2021",
			},
		},
	}
}

// ProfileRegistry manages available UBL profiles
type ProfileRegistry struct {
	mu       sync.RWMutex
	profiles map[string]*Profile
}

// NewProfileRegistry creates a new profile registry with default profiles
func NewProfileRegistry() *ProfileRegistry {
	r := &ProfileRegistry{
		profiles: make(map[string]*Profile),
	}

	// Register default profiles
	r.Register(croatiaERacunProfile())
	r.Register(croatiaERacunDemoProfile())

	return r
}

// Register adds a profile to the registry
func (r *ProfileRegistry) Register(profile *Profile) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.profiles[profile.ID] = profile
}

// Get retrieves a profile by ID
func (r *ProfileRegistry) Get(id string) (*Profile, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	profile, ok := r.profiles[id]
	if !ok {
		return nil, fmt.Errorf("profile not found: %s", id)
	}

	return profile, nil
}

// GetDefault returns the default Croatia eRačun profile
func (r *ProfileRegistry) GetDefault() *Profile {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Default to production profile
	if profile, ok := r.profiles["croatia-eracun-1.0"]; ok {
		return profile
	}
	// Fallback to first available
	for _, profile := range r.profiles {
		return profile
	}
	return nil
}

// GetForEnvironment returns the appropriate profile for demo or production
func (r *ProfileRegistry) GetForEnvironment(demo bool) (*Profile, error) {
	if demo {
		return r.Get("croatia-eracun-demo-1.0")
	}
	return r.Get("croatia-eracun-1.0")
}

// Default global profile registry
var defaultRegistry = NewProfileRegistry()

// GetProfile returns a profile from the default registry
func GetProfile(id string) (*Profile, error) {
	return defaultRegistry.Get(id)
}

// GetDefaultProfile returns the default profile
func GetDefaultProfile() *Profile {
	return defaultRegistry.GetDefault()
}

// RegisterProfile registers a profile in the default registry
func RegisterProfile(profile *Profile) {
	defaultRegistry.Register(profile)
}
