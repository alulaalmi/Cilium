package ipcache

import (
	"sync"
)

// IPIdentityMapping represents the cached identity for an IP address.
type IPIdentityMapping struct {
	IP              string
	Identity        string
	ResourceVersion uint64
}

// IPCache manages the IP-to-identity mappings.
type IPCache struct {
	mu      sync.RWMutex
	cache   map[string]IPIdentityMapping
	ebpfMap map[string]string
}

// NewIPCache creates a new IPCache.
func NewIPCache() *IPCache {
	return &IPCache{
		cache:   make(map[string]IPIdentityMapping),
		ebpfMap: make(map[string]string),
	}
}

// UpsertIP inserts or updates the identity mapping for an IP address.
// It returns true if the update was applied, and false if it was discarded as stale.
func (c *IPCache) UpsertIP(ip string, identity string, resourceVersion uint64) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	if existing, exists := c.cache[ip]; exists {
		if resourceVersion < existing.ResourceVersion {
			// Discard stale event
			return false
		}
	}

	c.cache[ip] = IPIdentityMapping{
		IP:              ip,
		Identity:        identity,
		ResourceVersion: resourceVersion,
	}
	// Atomic/sequenced eBPF map update
	c.ebpfMap[ip] = identity
	return true
}

// DeleteIP deletes the identity mapping for an IP address.
// It returns true if the deletion was applied, and false if it was discarded as stale.
func (c *IPCache) DeleteIP(ip string, resourceVersion uint64) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	if existing, exists := c.cache[ip]; exists {
		if resourceVersion < existing.ResourceVersion {
			// Discard stale delete event
			return false
		}
	}

	delete(c.cache, ip)
	delete(c.ebpfMap, ip)
	return true
}

// LookupIP returns the identity and resource version for a given IP address.
func (c *IPCache) LookupIP(ip string) (string, uint64, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	mapping, exists := c.cache[ip]
	if !exists {
		return "", 0, false
	}
	return mapping.Identity, mapping.ResourceVersion, true
}

// GetEBPFIdentity returns the identity mapped in the eBPF map for a given IP.
func (c *IPCache) GetEBPFIdentity(ip string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	identity, exists := c.ebpfMap[ip]
	return identity, exists
}
