// Package auth stores and validates API keys.
package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// ErrInvalidKey indicates an API key is unknown or expired.
var ErrInvalidKey = errors.New("invalid API key")

// ErrKeyNotFound indicates an API key does not exist.
var ErrKeyNotFound = errors.New("API key not found")

// KeyStore provides CRUD operations for API keys.
type KeyStore struct {
	db *gorm.DB
}

// NewKeyStore initializes and returns a new KeyStore.
//
// The underlying authentication database is automatically created if it
// does not exist. Callers are responsible for calling KeyStore.Close once
// the store is no longer needed.
func NewKeyStore(path string) (*KeyStore, error) {
	conn, err := openDatabase(path)
	if err != nil {
		return nil, err
	}

	return &KeyStore{db: conn}, nil
}

// Close releases the database connection for the Keystore.
//
// The key store cannot be reopened once closed.
func (s *KeyStore) Close() error {
	return closeDatabase(s.db)
}

// Create generates a new key, persists it to storage, and returns it as plaintext.
//
// Returns both the stored record and the plaintext key. The plaintext value
// cannot be retrieved again. A zero expiration time creates a key that never
// expires.
func (s *KeyStore) Create(description string, expiresAt time.Time) (*APIKey, string, error) {
	key := rand.Text()
	record := &APIKey{
		Description: description,
		KeyHash:     hashKey(key),
		CreatedAt:   time.Now().UTC(),
	}

	if !expiresAt.IsZero() {
		expires := expiresAt.UTC()
		record.ExpiresAt = &expires
	}

	if err := s.db.Create(record).Error; err != nil {
		return nil, "", fmt.Errorf("could not create API key: %w", err)
	}

	return record, key, nil
}

// List returns all API keys ordered by descending age.
//
// Returned values include expired keys and are sorted by their creation time.
func (s *KeyStore) List() ([]APIKey, error) {
	var keys []APIKey
	if err := s.db.Order("created_at").Find(&keys).Error; err != nil {
		return nil, fmt.Errorf("could not list API keys: %w", err)
	}

	return keys, nil
}

// Delete deletes one or more API keys by their ID.
//
// Deletion either succeeds for all identified keys or none of them.
// An ErrKeyNotFound is returned if any provided ID does not match
// an existing key.
func (s *KeyStore) Delete(ids ...uint) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		for _, id := range ids {
			result := tx.Delete(&APIKey{}, id)
			if result.Error != nil {
				return fmt.Errorf("could not delete API key %d: %w", id, result.Error)
			}

			if result.RowsAffected == 0 {
				return fmt.Errorf("%w: %d", ErrKeyNotFound, id)
			}
		}

		return nil
	})
}

// Validate checks whether an API key is valid and unexpired.
//
// If a matching record is found, it is returned. If a record is not found,
// or if the key is expired, an ErrInvalidKey is returned instead.
func (s *KeyStore) Validate(key string) (*APIKey, error) {
	// Must be UTC to match stored timestamps
	now := time.Now().UTC()

	var record APIKey
	err := s.db.Where(
		"key_hash = ? AND (expires_at IS NULL OR expires_at > ?)",
		hashKey(key), now,
	).Take(&record).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrInvalidKey
	}

	if err != nil {
		return nil, fmt.Errorf("could not validate API key: %w", err)
	}

	return &record, nil
}

// hashKey returns the SHA-256 hex of a string value.
func hashKey(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}
