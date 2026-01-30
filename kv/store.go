package kv

import "time"

// Store is an in-memory key-value store with optional TTL support.
// All methods must be safe for concurrent use.
type Store interface {
	// Set stores a key-value pair with an optional TTL.
	// If ttl <= 0, the key never expires.
	Set(key, value string, ttl time.Duration)

	// Get retrieves a value by key.
	// Returns ("", false) if the key doesn't exist or has expired.
	Get(key string) (string, bool)

	// TTL returns the remaining time-to-live for a key.
	// Returns (0, false) if key doesn't exist or has no expiration.
	// Returns (duration, true) if key exists and has TTL set.
	TTL(key string) (time.Duration, bool)

	// Expire sets or updates the TTL on an existing key.
	// Returns true if the key exists and TTL was set, false otherwise.
	// If ttl <= 0, the expiration is removed (key becomes permanent).
	Expire(key string, ttl time.Duration) bool

	// Keys returns all keys matching the given pattern.
	// Supports '*' as wildcard (e.g., "user:*" matches "user:1", "user:abc").
	// Use "*" to get all keys.
	// Only returns non-expired keys.
	Keys(pattern string) []string
}

type store struct {
	// implement me!
}

func (s *store) Set(key, value string, ttl time.Duration) {
	panic("implement")
}

func (s *store) Get(key string) (string, bool) {
	panic("implement")
}

func (s *store) TTL(key string) (time.Duration, bool) {
	panic("implement")
}

func (s *store) Expire(key string, ttl time.Duration) bool {
	panic("implement")
}

func (s *store) Keys(pattern string) []string {
	panic("implement")
}

func NewStore() *store {
	return &store{}
}
