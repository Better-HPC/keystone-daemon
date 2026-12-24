package auth

import "time"

// APIKey is a stored API key. A nil ExpiresAt never expires.
type APIKey struct {
	ID          uint   `gorm:"primaryKey;autoIncrement"`
	Description string `gorm:"not null"`
	KeyHash     string `gorm:"not null;uniqueIndex"`
	CreatedAt   time.Time
	ExpiresAt   *time.Time `gorm:"index"`
}

// TableName sets the table name.
func (APIKey) TableName() string {
	return "api_keys"
}
