package main

import (
	"fmt"

	"github.com/alulaalmi/Cilium/pkg/endpointmanager"
	"github.com/alulaalmi/Cilium/pkg/ipcache"
)

type simpleAPIServer struct{}

func (s *simpleAPIServer) GetIPIdentity(ip string) (string, error) {
	return "IdentityB", nil
}

func main() {
	fmt.Println("Cilium Identity Cache Race Condition Fix Demo")

	// Initialize IPCache
	cache := ipcache.NewIPCache()
	ip := "10.0.0.1"

	// 1. Pod 1 created
	cache.UpsertIP(ip, "IdentityA", 100)
	fmt.Printf("Pod 1 created: IP %s -> IdentityA (RV 100)\n", ip)

	// 2. Pod 2 recreated immediately
	cache.UpsertIP(ip, "IdentityB", 101)
	fmt.Printf("Pod 2 recreated: IP %s -> IdentityB (RV 101)\n", ip)

	// 3. Delayed Delete event for Pod 1 arrives
	applied := cache.DeleteIP(ip, 100)
	fmt.Printf("Delayed Delete for Pod 1 (RV 100) applied: %t\n", applied)

	// 4. Verify current identity
	identity, _, _ := cache.LookupIP(ip)
	fmt.Printf("Current cached identity for %s: %s\n", ip, identity)

	// 5. Endpoint creation double-check
	apiServer := &simpleAPIServer{}
	em := endpointmanager.NewEndpointManager(apiServer)
	ep, err := em.CreateEndpoint(1, ip, "IdentityA") // passing stale identity
	if err == nil {
		fmt.Printf("Endpoint created with validated identity: %s\n", ep.Identity)
	}
}
