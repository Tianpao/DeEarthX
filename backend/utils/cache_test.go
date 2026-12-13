package utils

import (
	"testing"
	"time"
)

func TestCacheScopeAndTTL(t *testing.T) {
	forever := NewCache(0)
	forever.Set("key", 42)
	if value, ok := forever.Get("key"); !ok || value != 42 {
		t.Fatal(value, ok)
	}
	if _, ok := NewCache(0).Get("key"); ok {
		t.Fatal("cache leaked across owners")
	}
	expiring := NewCache(time.Minute)
	expiring.Set("key", 42)
	// Control expiry without timing-sensitive sleeps.
	expiring.mu.Lock()
	entry := expiring.items["key"]
	entry.expiresAt = time.Now().Add(-time.Second)
	expiring.items["key"] = entry
	expiring.mu.Unlock()
	if _, ok := expiring.Get("key"); ok {
		t.Fatal("expired cache hit")
	}
}
