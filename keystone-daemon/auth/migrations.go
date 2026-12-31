package auth

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// migrations defines the order in which database migrations are applied.
// Migration IDs follow the format YYYYMMDDNNNN.
var migrations = []*gormigrate.Migration{}

// initSchema applies the current schema to a new database.
func initSchema(tx *gorm.DB) error {
	return tx.AutoMigrate(&APIKey{})
}

// migrate initializes or upgrades the schema in an existing database.
func migrate(conn *gorm.DB) error {
	options := *gormigrate.DefaultOptions
	options.UseTransaction = true
	options.ValidateUnknownMigrations = true

	m := gormigrate.New(conn, &options, migrations)
	m.InitSchema(initSchema)
	if err := m.Migrate(); err != nil {
		return fmt.Errorf("could not migrate database schema: %w", err)
	}

	return nil
}
