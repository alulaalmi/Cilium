package endpointmanager

import (
	"errors"
	"testing"
)

type mockAPIServer struct {
	identities map[string]string
}

func (m *mockAPIServer) GetIPIdentity(ip string) (string, error) {
	identity, exists := m.identities[ip]
	if !exists {
		return "", errors.New("IP not found")
	}
	return identity, nil
}

func TestEndpointCreationStaleIdentityPrevention(t *testing.T) {
	apiServer := &mockAPIServer{
		identities: map[string]string{
			"10.0.0.1": "IdentityB", // Current state in API server
		},
	}

	em := NewEndpointManager(apiServer)

	// Simulate endpoint creation with a stale cached identity "IdentityA"
	ep, err := em.CreateEndpoint(1, "10.0.0.1", "IdentityA")
	if err != nil {
		t.Fatalf("Failed to create endpoint: %v", err)
	}

	// Assert that the endpoint was created with the validated identity "IdentityB"
	if ep.Identity != "IdentityB" {
		t.Fatalf("Expected endpoint identity to be validated and updated to IdentityB, got %s", ep.Identity)
	}
}
