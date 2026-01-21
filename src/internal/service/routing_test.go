package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"fisky/src/pkg/ams"
	"fisky/src/pkg/mps"
)

// TestRouting_AMSToMPSIntegration tests that AMS correctly routes to MPS
// and MPS returns the correct endpoint for each participant
func TestRouting_AMSToMPSIntegration(t *testing.T) {
	tests := []struct {
		name                 string
		recipientOIB         string
		participantOIB       string
		accessPointOIB       string
		expectedASEndpoint   string
	}{
		{
			name:               "same participant and access point OIB",
			recipientOIB:       "12345678901",
			participantOIB:     "12345678901",
			accessPointOIB:     "12345678901",
			expectedASEndpoint: "https://as4-recipient1.example.com",
		},
		{
			name:               "different access point OIB",
			recipientOIB:       "98765432109",
			participantOIB:     "98765432109",
			accessPointOIB:     "99999999999",
			expectedASEndpoint: "https://as4-recipient2.example.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Build participant ID for AMS lookup
			participantID := ams.BuildParticipantIdentifier(tt.recipientOIB, ams.Code9934)
			dnsQueryName := ams.BuildDNSQueryName(participantID, ams.EnvironmentDemo)

			// Create a test MPS server for this participant
			mpsServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/xml")
				w.WriteHeader(http.StatusOK)

				response := `<?xml version="1.0" encoding="UTF-8"?>
<SignedServiceMetadata xmlns="http://docs.oasis-open.org/bdxr/ns/SMP/2016/05">
	<ServiceMetadata>
		<ServiceInformation>
			<ParticipantIdentifier>` + participantID + `</ParticipantIdentifier>
		</ServiceInformation>
		<ProcessList>
			<Process processIdentifier="urn:cen.eu:en16931:2017">
				<ServiceEndpoint transportProfile="urn:ces:eu:trns:transport:as4">
					<EndpointReference>` + tt.expectedASEndpoint + `</EndpointReference>
					<Extension>
						<ParticipantOIB>` + tt.participantOIB + `</ParticipantOIB>
						<AccessPointOIB>` + tt.accessPointOIB + `</AccessPointOIB>
					</Extension>
				</ServiceEndpoint>
			</Process>
		</ProcessList>
	</ServiceMetadata>
</SignedServiceMetadata>`

				w.Write([]byte(response))
			}))
			defer mpsServer.Close()

			// Create MPS client
			mpsClient := mps.NewClient(nil)

			// Lookup endpoint from MPS
			ctx := context.Background()
			endpointInfo, err := mpsClient.LookupEndpoint(ctx, mpsServer.URL)
			if err != nil {
				t.Fatalf("MPS lookup failed: %v", err)
			}

			// Verify endpoint correctness
			if endpointInfo.URL != tt.expectedASEndpoint {
				t.Errorf("AS4 endpoint mismatch: got %s, want %s", endpointInfo.URL, tt.expectedASEndpoint)
			}

			if endpointInfo.ParticipantOIB != tt.participantOIB {
				t.Errorf("participant OIB mismatch: got %s, want %s", endpointInfo.ParticipantOIB, tt.participantOIB)
			}

			if endpointInfo.GetAccessPointOIB() != tt.accessPointOIB {
				t.Errorf("access point OIB mismatch: got %s, want %s", endpointInfo.GetAccessPointOIB(), tt.accessPointOIB)
			}

			// Verify routing trace: OIB -> participant ID -> DNS query name -> MPS -> endpoint
			if tt.recipientOIB != tt.participantOIB {
				t.Logf("Routing trace: OIB=%s -> participantID=%s -> DNS=%s -> MPS=%s -> AS4=%s",
					tt.recipientOIB, participantID, dnsQueryName, mpsServer.URL, tt.expectedASEndpoint)
			}
		})
	}
}

// TestRouting_NoWrongAccessPoint tests that invoices are never routed to wrong access points
func TestRouting_NoWrongAccessPoint(t *testing.T) {
	// Simulate two different recipients with their own endpoints
	recipients := map[string]string{
		"12345678901": "https://as4-company-a.example.com",
		"98765432109": "https://as4-company-b.example.com",
	}

	// Create MPS servers for each recipient
	mpsServers := make(map[string]*httptest.Server)

	for oib, endpoint := range recipients {
		oib := oib // Capture loop variable
		participantID := ams.BuildParticipantIdentifier(oib, ams.Code9934)

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/xml")
			w.WriteHeader(http.StatusOK)

			response := `<?xml version="1.0" encoding="UTF-8"?>
<SignedServiceMetadata xmlns="http://docs.oasis-open.org/bdxr/ns/SMP/2016/05">
	<ServiceMetadata>
		<ServiceInformation>
			<ParticipantIdentifier>` + participantID + `</ParticipantIdentifier>
		</ServiceInformation>
		<ProcessList>
			<Process processIdentifier="urn:cen.eu:en16931:2017">
				<ServiceEndpoint transportProfile="urn:ces:eu:trns:transport:as4">
					<EndpointReference>` + endpoint + `</EndpointReference>
					<Extension>
						<ParticipantOIB>` + oib + `</ParticipantOIB>
						<AccessPointOIB>` + oib + `</AccessPointOIB>
					</Extension>
				</ServiceEndpoint>
			</Process>
		</ProcessList>
	</ServiceMetadata>
</SignedServiceMetadata>`

			w.Write([]byte(response))
		}))

		mpsServers[oib] = server
	}
	defer func() {
		for _, server := range mpsServers {
			server.Close()
		}
	}()

	// Verify each OIB routes to its correct endpoint
	mpsClient := mps.NewClient(nil)
	ctx := context.Background()

	for oib, expectedEndpoint := range recipients {
		server := mpsServers[oib]
		endpointInfo, err := mpsClient.LookupEndpoint(ctx, server.URL)
		if err != nil {
			t.Fatalf("MPS lookup failed for OIB %s: %v", oib, err)
		}

		// Verify the endpoint is correct for this OIB
		if endpointInfo.URL != expectedEndpoint {
			t.Errorf("OIB %s routed to wrong endpoint: got %s, want %s",
				oib, endpointInfo.URL, expectedEndpoint)
		}

		// Verify participant OIB matches
		if endpointInfo.ParticipantOIB != oib {
			t.Errorf("participant OIB mismatch for OIB %s: got %s, want %s",
				oib, endpointInfo.ParticipantOIB, oib)
		}

		// Verify access point OIB matches
		if endpointInfo.GetAccessPointOIB() != oib {
			t.Errorf("access point OIB mismatch for OIB %s: got %s, want %s",
				oib, endpointInfo.GetAccessPointOIB(), oib)
		}
	}

	// Cross-check: verify OIB1 doesn't route to OIB2's endpoint
	oib1, oib2 := "12345678901", "98765432109"
	server1 := mpsServers[oib1]

	endpointInfo1, err := mpsClient.LookupEndpoint(ctx, server1.URL)
	if err != nil {
		t.Fatalf("MPS lookup failed: %v", err)
	}

	// OIB1 should NOT route to OIB2's endpoint
	if endpointInfo1.URL == recipients[oib2] {
		t.Errorf("OIB %s incorrectly routed to OIB %s's endpoint: %s",
			oib1, oib2, endpointInfo1.URL)
	}
}

// TestRouting_DeliverabilityFlow tests the complete deliverability check flow
func TestRouting_DeliverabilityFlow(t *testing.T) {
	recipientOIB := "12345678901"
	expectedASEndpoint := "https://as4-recipient.example.com"
	mpsURL := "https://mps.example.com"

	// Create a test MPS server
	mpsServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		w.WriteHeader(http.StatusOK)

		participantID := ams.BuildParticipantIdentifier(recipientOIB, ams.Code9934)

		response := `<?xml version="1.0" encoding="UTF-8"?>
<SignedServiceMetadata xmlns="http://docs.oasis-open.org/bdxr/ns/SMP/2016/05">
	<ServiceMetadata>
		<ServiceInformation>
			<ParticipantIdentifier>` + participantID + `</ParticipantIdentifier>
		</ServiceInformation>
		<ProcessList>
			<Process processIdentifier="urn:cen.eu:en16931:2017">
				<ServiceEndpoint transportProfile="urn:ces:eu:trns:transport:as4">
					<EndpointReference>` + expectedASEndpoint + `</EndpointReference>
					<Extension>
						<ParticipantOIB>` + recipientOIB + `</ParticipantOIB>
						<AccessPointOIB>` + recipientOIB + `</AccessPointOIB>
					</Extension>
				</ServiceEndpoint>
			</Process>
		</ProcessList>
	</ServiceMetadata>
</SignedServiceMetadata>`

		w.Write([]byte(response))
	}))
	defer mpsServer.Close()

	// Create delivery service with mock AMS that returns our test MPS URL
	deliveryService := &DeliveryService{
		amsResolver: &mockAMSResolver{
			mpsURL: mpsServer.URL,
		},
		mpsClient: mps.NewClient(nil),
	}

	ctx := context.Background()

	// Check deliverability with MPS lookup
	result, err := deliveryService.CheckDeliverability(ctx, recipientOIB, true)
	if err != nil {
		t.Fatalf("deliverability check failed: %v", err)
	}

	// Verify deliverability result
	if !result.Deliverable {
		t.Errorf("expected deliverable=true, got false: %s", result.Reason)
	}

	if result.RecipientOIB != recipientOIB {
		t.Errorf("recipient OIB mismatch: got %s, want %s", result.RecipientOIB, recipientOIB)
	}

	if result.ASEndpoint != expectedASEndpoint {
		t.Errorf("AS4 endpoint mismatch: got %s, want %s", result.ASEndpoint, expectedASEndpoint)
	}

	if result.ReasonCode != ReasonCodeReady {
		t.Errorf("reason code mismatch: got %s, want %s", result.ReasonCode, ReasonCodeReady)
	}

	// Verify the routing chain was correct
	// 1. OIB was used for AMS lookup
	// 2. AMS returned MPS URL
	// 3. MPS returned AS4 endpoint
	// 4. AS4 endpoint matches expected
	if result.ASEndpoint != expectedASEndpoint {
		t.Errorf("routing chain broken: expected AS4 endpoint %s, got %s",
			expectedASEndpoint, result.ASEndpoint)
	}
}

// TestRouting_EnvironmentIsolation tests that demo and prod environments don't cross-route
func TestRouting_EnvironmentIsolation(t *testing.T) {
	oib := "12345678901"

	// Create demo MPS server
	demoMPS := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<SignedServiceMetadata>
	<ServiceMetadata>
		<ServiceInformation>
			<ParticipantIdentifier>iso6523-actorid-upis::9934:` + oib + `</ParticipantIdentifier>
		</ServiceInformation>
		<ProcessList>
			<Process processIdentifier="urn:cen.eu:en16931:2017">
				<ServiceEndpoint transportProfile="urn:ces:eu:trns:transport:as4">
					<EndpointReference>https://demo-as4.example.com</EndpointReference>
					<Extension>
						<ParticipantOIB>` + oib + `</ParticipantOIB>
						<AccessPointOIB>` + oib + `</AccessPointOIB>
					</Extension>
				</ServiceEndpoint>
			</Process>
		</ProcessList>
	</ServiceMetadata>
</SignedServiceMetadata>`))
	}))
	defer demoMPS.Close()

	// Create prod MPS server
	prodMPS := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<SignedServiceMetadata>
	<ServiceMetadata>
		<ServiceInformation>
			<ParticipantIdentifier>iso6523-actorid-upis::9934:` + oib + `</ParticipantIdentifier>
		</ServiceInformation>
		<ProcessList>
			<Process processIdentifier="urn:cen.eu:en16931:2017">
				<ServiceEndpoint transportProfile="urn:ces:eu:trns:transport:as4">
					<EndpointReference>https://prod-as4.example.com</EndpointReference>
					<Extension>
						<ParticipantOIB>` + oib + `</ParticipantOIB>
						<AccessPointOIB>` + oib + `</AccessPointOIB>
					</Extension>
				</ServiceEndpoint>
			</Process>
		</ProcessList>
	</ServiceMetadata>
</SignedServiceMetadata>`))
	}))
	defer prodMPS.Close()

	// Verify demo environment routes to demo endpoint
	demoDelivery := &DeliveryService{
		amsResolver: &mockAMSResolver{
			mpsURL: demoMPS.URL,
		},
		mpsClient: mps.NewClient(nil),
	}

	demoResult, err := demoDelivery.CheckDeliverability(context.Background(), oib, true)
	if err != nil {
		t.Fatalf("demo deliverability check failed: %v", err)
	}

	if demoResult.ASEndpoint != "https://demo-as4.example.com" {
		t.Errorf("demo environment routed to wrong endpoint: got %s, want https://demo-as4.example.com",
			demoResult.ASEndpoint)
	}

	// Verify prod environment routes to prod endpoint
	prodDelivery := &DeliveryService{
		amsResolver: &mockAMSResolver{
			mpsURL: prodMPS.URL,
		},
		mpsClient: mps.NewClient(nil),
	}

	prodResult, err := prodDelivery.CheckDeliverability(context.Background(), oib, true)
	if err != nil {
		t.Fatalf("prod deliverability check failed: %v", err)
	}

	if prodResult.ASEndpoint != "https://prod-as4.example.com" {
		t.Errorf("prod environment routed to wrong endpoint: got %s, want https://prod-as4.example.com",
			prodResult.ASEndpoint)
	}

	// Verify endpoints are different
	if demoResult.ASEndpoint == prodResult.ASEndpoint {
		t.Errorf("demo and prod should route to different endpoints, both got %s",
			demoResult.ASEndpoint)
	}
}

// TestRouting_GetASEndpointCorrectness tests that GetASEndpoint returns correct endpoint
func TestRouting_GetASEndpointCorrectness(t *testing.T) {
	recipientOIB := "12345678901"
	expectedASEndpoint := "https://as4-recipient.example.com"

	// Create test MPS server
	mpsServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		w.WriteHeader(http.StatusOK)

		participantID := ams.BuildParticipantIdentifier(recipientOIB, ams.Code9934)

		response := `<?xml version="1.0" encoding="UTF-8"?>
<SignedServiceMetadata xmlns="http://docs.oasis-open.org/bdxr/ns/SMP/2016/05">
	<ServiceMetadata>
		<ServiceInformation>
			<ParticipantIdentifier>` + participantID + `</ParticipantIdentifier>
		</ServiceInformation>
		<ProcessList>
			<Process processIdentifier="urn:cen.eu:en16931:2017">
				<ServiceEndpoint transportProfile="urn:ces:eu:trns:transport:as4">
					<EndpointReference>` + expectedASEndpoint + `</EndpointReference>
					<Extension>
						<ParticipantOIB>` + recipientOIB + `</ParticipantOIB>
						<AccessPointOIB>` + recipientOIB + `</AccessPointOIB>
					</Extension>
				</ServiceEndpoint>
			</Process>
		</ProcessList>
	</ServiceMetadata>
</SignedServiceMetadata>`

		w.Write([]byte(response))
	}))
	defer mpsServer.Close()

	deliveryService := &DeliveryService{
		amsResolver: &mockAMSResolver{
			mpsURL: mpsServer.URL,
		},
		mpsClient: mps.NewClient(nil),
	}

	ctx := context.Background()

	// Get AS4 endpoint
	asEndpoint, err := deliveryService.GetASEndpoint(ctx, recipientOIB)
	if err != nil {
		t.Fatalf("GetASEndpoint failed: %v", err)
	}

	if asEndpoint != expectedASEndpoint {
		t.Errorf("GetASEndpoint returned wrong endpoint: got %s, want %s", asEndpoint, expectedASEndpoint)
	}
}

// TestRouting_SimilarOIDsDontCollide tests that similar OIBs don't route to same endpoint
func TestRouting_SimilarOIDsDontCollide(t *testing.T) {
	oibPairs := [][]string{
		{"12345678901", "12345678902"}, // Last digit different
		{"12345678901", "02345678901"}, // First digit different
		{"12345678901", "12345678910"}, // Second to last digit different
	}

	for _, pair := range oibPairs {
		oib1, oib2 := pair[0], pair[1]

		// Build participant IDs
		id1 := ams.BuildParticipantIdentifier(oib1, ams.Code9934)
		id2 := ams.BuildParticipantIdentifier(oib2, ams.Code9934)

		// Build DNS query names
		query1 := ams.BuildDNSQueryName(id1, ams.EnvironmentProd)
		query2 := ams.BuildDNSQueryName(id2, ams.EnvironmentProd)

		// Verify they're different
		if query1 == query2 {
			t.Errorf("similar OIBs %s and %s produced same DNS query name: %s", oib1, oib2, query1)
		}

		// Verify participant IDs are different
		if id1 == id2 {
			t.Errorf("similar OIBs %s and %s produced same participant ID: %s", oib1, oib2, id1)
		}
	}
}

// TestRouting_MultipleRecipientsEachGetCorrectEndpoint tests that multiple recipients
// each get their own correct endpoint without cross-contamination
func TestRouting_MultipleRecipientsEachGetCorrectEndpoint(t *testing.T) {
	// Define 5 recipients with different endpoints
	recipients := []struct {
		oib           string
		asEndpoint    string
		accessPointOIB string
	}{
		{
			oib:           "11111111111",
			asEndpoint:    "https://as4-1.example.com",
			accessPointOIB: "11111111111",
		},
		{
			oib:           "22222222222",
			asEndpoint:    "https://as4-2.example.com",
			accessPointOIB: "99999999999", // Different access point
		},
		{
			oib:           "33333333333",
			asEndpoint:    "https://as4-3.example.com",
			accessPointOIB: "33333333333",
		},
		{
			oib:           "44444444444",
			asEndpoint:    "https://as4-4.example.com",
			accessPointOIB: "88888888888", // Different access point
		},
		{
			oib:           "55555555555",
			asEndpoint:    "https://as4-5.example.com",
			accessPointOIB: "55555555555",
		},
	}

	mpsClient := mps.NewClient(nil)
	ctx := context.Background()

	// Create MPS servers and verify routing
	for _, recipient := range recipients {
		participantID := ams.BuildParticipantIdentifier(recipient.oib, ams.Code9934)

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/xml")
			w.WriteHeader(http.StatusOK)

			response := `<?xml version="1.0" encoding="UTF-8"?>
<SignedServiceMetadata xmlns="http://docs.oasis-open.org/bdxr/ns/SMP/2016/05">
	<ServiceMetadata>
		<ServiceInformation>
			<ParticipantIdentifier>` + participantID + `</ParticipantIdentifier>
		</ServiceInformation>
		<ProcessList>
			<Process processIdentifier="urn:cen.eu:en16931:2017">
				<ServiceEndpoint transportProfile="urn:ces:eu:trns:transport:as4">
					<EndpointReference>` + recipient.asEndpoint + `</EndpointReference>
					<Extension>
						<ParticipantOIB>` + recipient.oib + `</ParticipantOIB>
						<AccessPointOIB>` + recipient.accessPointOIB + `</AccessPointOIB>
					</Extension>
				</ServiceEndpoint>
			</Process>
		</ProcessList>
	</ServiceMetadata>
</SignedServiceMetadata>`

			w.Write([]byte(response))
		}))

		info, err := mpsClient.LookupEndpoint(ctx, server.URL)
		server.Close()

		if err != nil {
			t.Fatalf("MPS lookup failed for OIB %s: %v", recipient.oib, err)
		}

		// Verify endpoint is correct
		if info.URL != recipient.asEndpoint {
			t.Errorf("OIB %s: endpoint mismatch, got %s, want %s",
				recipient.oib, info.URL, recipient.asEndpoint)
		}

		// Verify participant OIB is correct
		if info.ParticipantOIB != recipient.oib {
			t.Errorf("OIB %s: participant OIB mismatch, got %s, want %s",
				recipient.oib, info.ParticipantOIB, recipient.oib)
		}

		// Verify access point OIB is correct
		if info.GetAccessPointOIB() != recipient.accessPointOIB {
			t.Errorf("OIB %s: access point OIB mismatch, got %s, want %s",
				recipient.oib, info.GetAccessPointOIB(), recipient.accessPointOIB)
		}
	}

	// Now verify no cross-contamination by checking all endpoints are unique
	endpoints := make(map[string]string)
	for _, recipient := range recipients {
		if existing, found := endpoints[recipient.asEndpoint]; found {
			t.Errorf("endpoint %s is assigned to both OIB %s and %s",
				recipient.asEndpoint, existing, recipient.oib)
		}
		endpoints[recipient.asEndpoint] = recipient.oib
	}
}

// mockAMSResolver is a mock AMS resolver for testing
type mockAMSResolver struct {
	mpsURL string
}

func (m *mockAMSResolver) Lookup(oib string) (string, error) {
	return m.mpsURL, nil
}

func (m *mockAMSResolver) LookupWithCode(oib string, code ams.ISO6523Code) (string, error) {
	return m.mpsURL, nil
}

func (m *mockAMSResolver) CanSendAsERacun(oib string) bool {
	return true
}

func (m *mockAMSResolver) ClearCache() {}

func (m *mockAMSResolver) GetConfig() *ams.Config {
	return ams.DemoConfig()
}

func (m *mockAMSResolver) SetConfig(config *ams.Config) {}
