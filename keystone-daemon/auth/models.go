package auth

import "time"

// APIKey is a stored API key.
type APIKey struct {
	ID          uint   `gorm:"primaryKey;autoIncrement"`
	Description string `gorm:"not null"`
	KeyHash     string `gorm:"not null;uniqueIndex"`
	CreatedAt   time.Time
	ExpiresAt   *time.Time `gorm:"index"` // Nil values never expire.
}

// TableName sets the table name.
func (APIKey) TableName() string {
	return "api_keys"
}
