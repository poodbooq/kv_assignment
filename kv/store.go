package kv

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Store is an in-memory key-value store with optional TTL support.
// All methods must be safe for concurrent use.
type Store interface {
	// Set stores a key-value pair with an optional TTL.
	// If ttl <= 0, the key never expires.
	Set(key, value string, ttl time.Duration)

	// Get retrieves a value by key.
	// Returns ("", false) if the key doesn't exist or has expired.
	Get(key string) (string, bool)

	// Delete removes a key from the store.
	Delete(key string)

	// Exists checks if a key exists and is not expired.
	Exists(key string) bool

	// SetNX sets a key only if it does Not eXist.
	// Returns true if the key was set, false if it already existed.
	SetNX(key, value string, ttl time.Duration) bool

	// TTL returns the remaining time-to-live for a key.
	// Returns (0, false) if key doesn't exist or has no expiration.
	// Returns (duration, true) if key exists and has TTL set.
	TTL(key string) (time.Duration, bool)

	// Expire sets or updates the TTL on an existing key.
	// Returns true if the key exists and TTL was set, false otherwise.
	// If ttl <= 0, the expiration is removed (key becomes permanent).
	Expire(key string, ttl time.Duration) bool

	// Incr increments the integer value of a key by 1.
	Incr(key string) (int64, error)

	// Decr decrements the integer value of a key by 1.
	Decr(key string) (int64, error)

	// Keys returns all keys matching the given pattern.
	// Supports '*' as wildcard (e.g., "user:*" matches "user:1", "user:abc").
	// Use "*" to get all keys.
	// Only returns non-expired keys.
	Keys(pattern string) []string
}

var (
	ErrParseInt64 = errors.New("failed to parse int64 from string")
	ErrExpiration = errors.New("expiration")
	ErrKeyExists  = errors.New("key doesn't exists")
)

func NewStore() Store {
	return &MemoryStore{
		data: map[string]Item{},
		mu:   sync.Mutex{},
	}
}

type Item struct {
	value string
	ttl   int64
}

type MemoryStore struct {
	data map[string]Item
	mu   sync.Mutex
}

func (m *MemoryStore) Set(key, value string, ttl time.Duration) {
	m.mu.Lock()

	defer m.mu.Unlock()

	res := Item{value: value}

	if ttl <= 0 {
		res.ttl = 0
	} else {
		res.ttl = time.Now().Add(ttl).Unix()
	}

	m.data[key] = res
}

func (m *MemoryStore) Get(key string) (string, bool) {
	m.mu.Lock()

	defer m.mu.Unlock()

	if value, ok := m.data[key]; ok {
		if time.Now().Unix() <= value.ttl || value.ttl <= 0 {
			return value.value, true
		}

		delete(m.data, key)

		return "", false
	}

	return "", false
}

func (m *MemoryStore) Delete(key string) {
	m.mu.Lock()

	defer m.mu.Unlock()

	delete(m.data, key)
}

func (m *MemoryStore) Exists(key string) bool {
	m.mu.Lock()

	defer m.mu.Unlock()

	if value, ok := m.data[key]; ok {
		if time.Now().Unix() <= value.ttl || value.ttl <= 0 {
			return true
		}

		delete(m.data, key)

		return false
	}

	return false

}

func (m *MemoryStore) SetNX(key, value string, ttl time.Duration) bool {
	m.mu.Lock()

	defer m.mu.Unlock()

	if value, ok := m.data[key]; ok && time.Now().Unix() <= value.ttl || value.ttl <= 0 {
		return false
	}

	m.data[key] = Item{
		value: value,
		ttl:   time.Now().Add(ttl).Unix(),
	}

	return true
}

func (m *MemoryStore) TTL(key string) (time.Duration, bool) {
	m.mu.Lock()

	defer m.mu.Unlock()

	if value, ok := m.data[key]; ok {
		if time.Now().Unix() >= value.ttl || value.ttl <= 0 {
			delete(m.data, key)

			return 0, false
		}

		if value.ttl <= 0 {
			return 0, false
		}

		return time.Duration(time.Now().Unix()-value.ttl) * time.Nanosecond, true
	}

	return 0, false
}

func (m *MemoryStore) Expire(key string, ttl time.Duration) bool {
	m.mu.Lock()

	defer m.mu.Unlock()

	if value, ok := m.data[key]; ok {
		if time.Now().Unix() >= value.ttl || value.ttl != 0 {
			delete(m.data, key)

			return false
		}

		if value.ttl <= 0 {
			value.ttl = 0
		} else {
			value.ttl = time.Now().Add(ttl).Unix()
		}

		return true
	}

	return false
}

func (m *MemoryStore) Incr(key string) (int64, error) {
	m.mu.Lock()

	defer m.mu.Unlock()

	if value, ok := m.data[key]; ok {
		if time.Now().Unix() >= value.ttl || value.ttl != 0 {
			delete(m.data, key)

			return 0, fmt.Errorf("[INCR] key is expire: %w", ErrExpiration)
		}

		parsedValue, err := strconv.ParseInt(value.value, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("[INCR] parse value to int64: %w", ErrParseInt64)
		}

		parsedValue++

		value.value = strconv.FormatInt(parsedValue, 10)
		m.data[key] = value

		return parsedValue, nil
	}

	return 0, fmt.Errorf("[INCR] didn't find by key: %w", ErrKeyExists)
}

func (m *MemoryStore) Decr(key string) (int64, error) {
	m.mu.Lock()

	defer m.mu.Unlock()

	if value, ok := m.data[key]; ok {
		if time.Now().Unix() >= value.ttl || value.ttl != 0 {
			delete(m.data, key)

			return 0, fmt.Errorf("[DECR] key is expire: %w", ErrExpiration)
		}

		parsedValue, err := strconv.ParseInt(value.value, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("[DECR] parse value to int64: %w", ErrParseInt64)
		}

		parsedValue--

		value.value = strconv.FormatInt(parsedValue, 10)
		m.data[key] = value

		return parsedValue, nil
	}

	return 0, fmt.Errorf("[DECR] didn't find by key: %w", ErrKeyExists)
}

func (m *MemoryStore) Keys(pattern string) []string {
	if pattern == "" {
		return nil
	}

	m.mu.Lock()

	defer m.mu.Unlock()

	res := make([]string, 0)

	for key, value := range m.data {
		if value.ttl <= 0 {
			if pattern == "*" {
				res = append(res, key)
			} else {
				if pattern, ok := strings.CutPrefix(pattern, "*"); ok && strings.Contains(key, pattern) {
					res = append(res, key)
				} else if pattern, ok := strings.CutSuffix(pattern, "*"); ok && strings.HasPrefix(key, pattern) {
					res = append(res, key)
				} else if key == pattern {
					res = append(res, key)
				}
			}
		}
	}

	return nil
}
