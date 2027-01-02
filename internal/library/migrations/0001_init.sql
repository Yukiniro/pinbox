CREATE TABLE meta (
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL
);

CREATE TABLE schema_migrations (
	version INTEGER PRIMARY KEY,
	name TEXT NOT NULL,
	checksum TEXT NOT NULL,
	applied_at TEXT NOT NULL,
	app_version TEXT NOT NULL
);

CREATE TABLE assets (
	id TEXT PRIMARY KEY,
	kind TEXT NOT NULL CHECK (length(trim(kind)) > 0),
	title TEXT NOT NULL DEFAULT '',
	body TEXT NOT NULL DEFAULT '',
	notes TEXT NOT NULL DEFAULT '',
	meta_json TEXT NOT NULL DEFAULT '{}' CHECK (json_valid(meta_json) AND json_type(meta_json) = 'object'),
	rel_path TEXT NOT NULL DEFAULT '',
	original_name TEXT NOT NULL DEFAULT '',
	mime_type TEXT NOT NULL DEFAULT '',
	file_size INTEGER NOT NULL DEFAULT 0,
	content_hash TEXT NOT NULL DEFAULT '',
	width INTEGER NOT NULL DEFAULT 0,
	height INTEGER NOT NULL DEFAULT 0,
	dominant_colors TEXT NOT NULL DEFAULT '[]',
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	deleted_at TEXT
);

CREATE INDEX assets_kind_created_idx ON assets(kind, created_at, id);
CREATE INDEX assets_created_idx ON assets(created_at, id);
CREATE INDEX assets_content_hash_idx ON assets(content_hash);
CREATE UNIQUE INDEX assets_rel_path_uidx ON assets(rel_path) WHERE rel_path != '';
CREATE INDEX assets_deleted_at_idx ON assets(deleted_at) WHERE deleted_at IS NOT NULL;

CREATE TABLE tags (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL UNIQUE,
	created_at TEXT NOT NULL
);

CREATE TABLE asset_tags (
	asset_id TEXT NOT NULL,
	tag_id TEXT NOT NULL,
	PRIMARY KEY (asset_id, tag_id),
	FOREIGN KEY (asset_id) REFERENCES assets(id) ON DELETE CASCADE,
	FOREIGN KEY (tag_id) REFERENCES tags(id) ON DELETE CASCADE
);

CREATE INDEX asset_tags_tag_asset_idx ON asset_tags(tag_id, asset_id);

CREATE VIRTUAL TABLE assets_fts USING fts5(
	asset_id UNINDEXED,
	title,
	body,
	notes,
	tags,
	tokenize = 'unicode61'
);
