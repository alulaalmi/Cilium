package ipcache

import (
	"testing"
)

func TestIPCacheOutofOrderEvents(t *testing.T) {
	cache := NewIPCache()

	ip := "10.0.0.1"

	// 1. Inject Upsert event for IP X with Identity A (Pod 1, RV 100)
	success := cache.UpsertIP(ip, "IdentityA", 100)
	if !success {
		t.Fatalf("Expected initial Upsert to succeed")
	}

	identity, rv, exists := cache.LookupIP(ip)
	if !exists || identity != "IdentityA" || rv != 100 {
		t.Fatalf("Expected IdentityA with RV 100, got %s with RV %d", identity, rv)
	}

	// 2. Inject Upsert event for IP X with Identity B (Pod 2, recreated, RV 101)
	success = cache.UpsertIP(ip, "IdentityB", 101)
	if !success {
		t.Fatalf("Expected second Upsert to succeed")
	}

	identity, rv, exists = cache.LookupIP(ip)
	if !exists || identity != "IdentityB" || rv != 101 {
		t.Fatalf("Expected IdentityB with RV 101, got %s with RV %d", identity, rv)
	}

	// 3. Inject delayed Delete event for IP X with Identity A (Pod 1's cleanup, RV 100)
	success = cache.DeleteIP(ip, 100)
	if success {
		t.Fatalf("Expected delayed Delete with lower RV to be discarded")
	}

	// 4. Assert that the cache retains Identity B for IP X
	identity, rv, exists = cache.LookupIP(ip)
	if !exists || identity != "IdentityB" || rv != 101 {
		t.Fatalf("Expected cache to retain IdentityB with RV 101, got %s with RV %d", identity, rv)
	}

	ebpfIdentity, exists := cache.GetEBPFIdentity(ip)
	if !exists || ebpfIdentity != "IdentityB" {
		t.Fatalf("Expected eBPF map to retain IdentityB, got %s", ebpfIdentity)
	}
}
