package endpointmanager

import (
	"errors"
	"sync"
)

// Endpoint represents a local Cilium endpoint.
type Endpoint struct {
	ID       uint16
	IP       string
	Identity string
}

// APIServerState represents the current state of the API server for validation.
type APIServerState interface {
	GetIPIdentity(ip string) (string, error)
}

// EndpointManager manages local Cilium endpoints.
type EndpointManager struct {
	mu        sync.RWMutex
	endpoints map[uint16]*Endpoint
	apiServer APIServerState
}

// NewEndpointManager creates a new EndpointManager.
func NewEndpointManager(apiServer APIServerState) *EndpointManager {
	return &EndpointManager{
		endpoints: make(map[uint16]*Endpoint),
		apiServer: apiServer,
	}
}

// CreateEndpoint creates a new endpoint and validates its identity against the API server.
func (em *EndpointManager) CreateEndpoint(id uint16, ip string, cachedIdentity string) (*Endpoint, error) {
	em.mu.Lock()
	defer em.mu.Unlock()

	// Double-Check on Endpoint Creation:
	// Verify that any existing cached identity for that IP is validated against the API server's current state.
	currentIdentity, err := em.apiServer.GetIPIdentity(ip)
	if err != nil {
		return nil, err
	}

	if currentIdentity != cachedIdentity {
		// Stale identity detected, use the validated identity from the API server
		cachedIdentity = currentIdentity
	}

	ep := &Endpoint{
		ID:       id,
		IP:       ip,
		Identity: cachedIdentity,
	}
	em.endpoints[id] = ep
	return ep, nil
}

// GetEndpoint returns the endpoint with the given ID.
func (em *EndpointManager) GetEndpoint(id uint16) (*Endpoint, bool) {
	em.mu.RLock()
	defer em.mu.RUnlock()

	ep, exists := em.endpoints[id]
	return ep, exists
}
