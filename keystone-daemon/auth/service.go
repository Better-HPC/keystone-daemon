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

// ErrInvalidKey means an API key is unknown or expired.
var ErrInvalidKey = errors.New("invalid API key")

// ErrKeyNotFound means an API key does not exist.
var ErrKeyNotFound = errors.New("API key not found")

// KeyStore manages API keys, including creation, storage, retrieval, validation, and deletion.
type KeyStore struct {
	db *gorm.DB
}

// NewKeyStore opens the key database at path, creating it if needed.
//
// Callers are responsible for calling Close on the returned service.
func NewKeyStore(path string) (*KeyStore, error) {
	conn, err := openDatabase(path)
	if err != nil {
		return nil, err
	}

	return &KeyStore{db: conn}, nil
}

// Close releases the database connection.
func (s *KeyStore) Close() error {
	return closeDatabase(s.db)
}

// Create generates a new key, persists it to storage, and returns it as plaintext.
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
func (s *KeyStore) List() ([]APIKey, error) {
	var keys []APIKey
	if err := s.db.Order("created_at").Find(&keys).Error; err != nil {
		return nil, fmt.Errorf("could not list API keys: %w", err)
	}

	return keys, nil
}

// Delete deletes one or more API keys by their ID.
//
// API keys are deleted atomically. Deletion either succeeds for all
// keys or none of them.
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
