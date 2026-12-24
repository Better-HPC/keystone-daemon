package auth

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// migrations upgrade existing databases. Append only; pair every model change
// with a migration. IDs use YYYYMMDDNNNN.
var migrations = []*gormigrate.Migration{}

// initSchema creates the current schema in a new database.
func initSchema(tx *gorm.DB) error {
	return tx.AutoMigrate(&APIKey{})
}

// migrate initializes or upgrades the schema.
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
