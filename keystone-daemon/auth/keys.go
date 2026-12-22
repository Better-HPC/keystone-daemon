// Package auth manages API keys. Only SHA-256 hashes of keys are stored.
package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/Better-HPC/keystone-daemon/db"
)

// ErrInvalidKey means a key is unknown or expired.
var ErrInvalidKey = errors.New("invalid API key")

// ErrKeyNotFound means an ID does not exist.
var ErrKeyNotFound = errors.New("API key not found")

// Create stores a new key and returns its plaintext. A zero expiresAt never expires.
func Create(conn *gorm.DB, description string, expiresAt time.Time) (*db.APIKey, string, error) {
	if description == "" {
		return nil, "", errors.New("the key description must not be empty")
	}

	now := time.Now().UTC()
	if !expiresAt.IsZero() && !expiresAt.After(now) {
		return nil, "", errors.New("the key expiration must be in the future")
	}

	key := rand.Text()
	record := &db.APIKey{
		Description: description,
		KeyHash:     hashKey(key),
		CreatedAt:   now,
	}

	if !expiresAt.IsZero() {
		expires := expiresAt.UTC()
		record.ExpiresAt = &expires
	}

	if err := conn.Create(record).Error; err != nil {
		return nil, "", fmt.Errorf("could not store API key: %w", err)
	}

	return record, key, nil
}

// List returns all keys, oldest first.
func List(conn *gorm.DB) ([]db.APIKey, error) {
	var keys []db.APIKey
	if err := conn.Order("created_at").Find(&keys).Error; err != nil {
		return nil, fmt.Errorf("could not list API keys: %w", err)
	}

	return keys, nil
}

// Delete removes keys by ID atomically.
func Delete(conn *gorm.DB, ids ...uint) error {
	return conn.Transaction(func(tx *gorm.DB) error {
		for _, id := range ids {
			result := tx.Delete(&db.APIKey{}, "id = ?", id)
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

// Validate returns the record for a valid, unexpired key.
func Validate(conn *gorm.DB, key string) (*db.APIKey, error) {
	// Must be UTC to match stored timestamps
	now := time.Now().UTC()

	var record db.APIKey
	err := conn.Where(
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

// hashKey returns the hex SHA-256 of a key.
func hashKey(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}
