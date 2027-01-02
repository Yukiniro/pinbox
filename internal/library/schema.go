package library

import "embed"

const (
	formatKey     = "format"
	formatValue   = "pinbox-library"
	schemaKey     = "schema_version"
	storeIDKey    = "store_id"
	createdAtKey  = "created_at"
	schemaVersion = 1
)

//go:embed migrations/*.sql
var migrationFS embed.FS
