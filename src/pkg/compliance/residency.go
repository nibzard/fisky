package compliance

import (
	"net"
	"net/url"
	"strings"

	apperrors "fisky/src/pkg/errors"
)

// ResidencyMode defines how data residency enforcement is handled.
type ResidencyMode string

const (
	// ResidencyModeDisabled disables residency enforcement.
	ResidencyModeDisabled ResidencyMode = "disabled"
	// ResidencyModeEUOnly enforces EU-only processing and storage.
	ResidencyModeEUOnly ResidencyMode = "eu_only"
)

// ResidencyPolicy defines allowed regions and endpoints for data residency enforcement.
type ResidencyPolicy struct {
	Mode                  ResidencyMode `json:"mode"`
	AllowedHosts          []string      `json:"allowed_hosts,omitempty"`
	AllowedHostSuffixes   []string      `json:"allowed_host_suffixes,omitempty"`
	AllowedRegions        []string      `json:"allowed_regions,omitempty"`
	AllowedRegionPrefixes []string      `json:"allowed_region_prefixes,omitempty"`
	AllowPrivateNetwork   bool          `json:"allow_private_network"`
	AllowLoopback         bool          `json:"allow_loopback"`
}

// EUOnlyPolicy returns a default EU-only residency policy.
func EUOnlyPolicy() *ResidencyPolicy {
	return &ResidencyPolicy{
		Mode:                ResidencyModeEUOnly,
		AllowedHostSuffixes: []string{".hr", ".eu"},
		AllowedRegions:      defaultEURegions(),
		AllowPrivateNetwork: true,
		AllowLoopback:       true,
	}
}

// CheckEndpoint validates an endpoint URL against the residency policy.
func (p *ResidencyPolicy) CheckEndpoint(endpoint string) error {
	if p == nil || p.Mode == ResidencyModeDisabled {
		return nil
	}

	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" {
		return apperrors.NewDataResidencyViolation("endpoint", "endpoint is empty")
	}

	parsed, err := url.Parse(endpoint)
	if err != nil || parsed.Hostname() == "" {
		return apperrors.NewDataResidencyViolation(endpoint, "invalid endpoint URL")
	}

	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return apperrors.NewDataResidencyViolation(endpoint, "unsupported endpoint scheme")
	}

	host := strings.ToLower(parsed.Hostname())
	if host == "localhost" {
		if p.AllowLoopback {
			return nil
		}
		return apperrors.NewDataResidencyViolation(endpoint, "loopback endpoint is not allowed")
	}

	if ip := net.ParseIP(host); ip != nil {
		if ip.IsLoopback() {
			if p.AllowLoopback {
				return nil
			}
			return apperrors.NewDataResidencyViolation(endpoint, "loopback endpoint is not allowed")
		}
		if isPrivateIP(ip) && p.AllowPrivateNetwork {
			return nil
		}
		return apperrors.NewDataResidencyViolation(endpoint, "ip address is not allowed by residency policy")
	}

	if p.isHostAllowed(host) {
		return nil
	}

	return apperrors.NewDataResidencyViolation(endpoint, "host is not in allowed EU list")
}

// IsRegionAllowed checks whether a storage region is allowed.
func (p *ResidencyPolicy) IsRegionAllowed(region string) bool {
	if p == nil || p.Mode == ResidencyModeDisabled {
		return true
	}

	normalized := strings.ToLower(strings.TrimSpace(region))
	if normalized == "" {
		return false
	}

	for _, allowed := range p.AllowedRegions {
		if normalized == normalizeValue(allowed) {
			return true
		}
	}

	for _, prefix := range p.AllowedRegionPrefixes {
		if strings.HasPrefix(normalized, normalizeValue(prefix)) {
			return true
		}
	}

	return false
}

func (p *ResidencyPolicy) isHostAllowed(host string) bool {
	normalized := normalizeValue(host)

	for _, allowed := range p.AllowedHosts {
		if normalized == normalizeValue(allowed) {
			return true
		}
	}

	for _, suffix := range p.AllowedHostSuffixes {
		s := strings.TrimPrefix(normalizeValue(suffix), ".")
		if s == "" {
			continue
		}
		if normalized == s || strings.HasSuffix(normalized, "."+s) {
			return true
		}
	}

	return false
}

func isPrivateIP(ip net.IP) bool {
	if ip == nil {
		return false
	}
	if ip.IsPrivate() {
		return true
	}
	return ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast()
}

func normalizeValue(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func defaultEURegions() []string {
	return []string{
		"eu-central-1",
		"eu-central-2",
		"eu-north-1",
		"eu-south-1",
		"eu-south-2",
		"eu-west-1",
		"eu-west-3",
		"europe-central2",
		"europe-north1",
		"europe-southwest1",
		"europe-west1",
		"europe-west3",
		"europe-west4",
		"europe-west6",
		"europe-west8",
		"europe-west9",
		"europe-west10",
		"europe-west12",
		"northeurope",
		"westeurope",
		"francecentral",
		"francesouth",
		"germanywestcentral",
		"germanynorth",
		"norwayeast",
		"norwaywest",
		"swedencentral",
		"swedensouth",
		"switzerlandnorth",
		"switzerlandwest",
		"polandcentral",
		"italynorth",
		"spaincentral",
	}
}
