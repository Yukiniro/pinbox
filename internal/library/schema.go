package library

const (
	formatKey     = "format"
	formatValue   = "pinbox-library"
	schemaKey     = "schema_version"
	schemaVersion = 1
)

const schemaSQL = `
CREATE TABLE IF NOT EXISTS meta (
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS spaces (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL UNIQUE,
	sort_order INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS tags (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS assets (
	id TEXT PRIMARY KEY,
	kind TEXT NOT NULL,
	title TEXT NOT NULL DEFAULT '',
	body TEXT NOT NULL DEFAULT '',
	notes TEXT NOT NULL DEFAULT '',
	rel_path TEXT NOT NULL DEFAULT '',
	space_id TEXT REFERENCES spaces(id) ON DELETE SET NULL,
	mime TEXT NOT NULL DEFAULT '',
	width INTEGER NOT NULL DEFAULT 0,
	height INTEGER NOT NULL DEFAULT 0,
	duration_ms INTEGER NOT NULL DEFAULT 0,
	dominant_colors TEXT NOT NULL DEFAULT '[]',
	source TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS asset_tags (
	asset_id TEXT NOT NULL REFERENCES assets(id) ON DELETE CASCADE,
	tag_id TEXT NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
	PRIMARY KEY (asset_id, tag_id)
);

CREATE VIRTUAL TABLE IF NOT EXISTS assets_fts USING fts5(
	asset_id UNINDEXED,
	title,
	body,
	notes,
	tags,
	space,
	tokenize = 'unicode61'
);
`
