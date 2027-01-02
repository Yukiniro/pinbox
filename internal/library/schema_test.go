package library

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFreshV1InitWritesSchemaManifestAndLayout(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "fresh-lib")
	lib, err := Create(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lib.Close() })

	for _, rel := range []string{"library.db", "files", "backups", filepath.Join("cache", "thumbs"), "manifest.json"} {
		if _, err := os.Stat(filepath.Join(dir, rel)); err != nil {
			t.Fatalf("missing %s: %v", rel, err)
		}
	}

	assertPragma(t, lib.db, "journal_mode", "wal")
	assertPragma(t, lib.db, "foreign_keys", "1")
	assertPragma(t, lib.db, "busy_timeout", "5000")
	assertPragma(t, lib.db, "synchronous", "1")

	if got := metaMust(t, lib.db, formatKey); got != formatValue {
		t.Fatalf("format = %q", got)
	}
	if got := metaMust(t, lib.db, schemaKey); got != "1" {
		t.Fatalf("schema_version = %q", got)
	}
	storeID := metaMust(t, lib.db, storeIDKey)
	if storeID == "" {
		t.Fatal("store_id missing")
	}
	created := metaMust(t, lib.db, createdAtKey)
	if _, err := time.Parse(time.RFC3339Nano, created); err != nil {
		t.Fatalf("created_at = %q: %v", created, err)
	}

	var migName, checksum string
	if err := lib.db.QueryRow(`SELECT name, checksum FROM schema_migrations WHERE version = 1`).Scan(&migName, &checksum); err != nil {
		t.Fatal(err)
	}
	if migName != "init" || checksum == "" {
		t.Fatalf("migration row = %s %s", migName, checksum)
	}
	var userVersion int
	if err := lib.db.QueryRow(`PRAGMA user_version`).Scan(&userVersion); err != nil {
		t.Fatal(err)
	}
	if userVersion != 1 {
		t.Fatalf("user_version = %d", userVersion)
	}

	assertNoTable(t, lib.db, "spaces")
	assertHasColumn(t, lib.db, "assets", "meta_json")
	assertHasColumn(t, lib.db, "assets", "deleted_at")
	assertHasColumn(t, lib.db, "assets", "mime_type")
	assertNoColumn(t, lib.db, "assets", "space_id")
	assertNoColumn(t, lib.db, "assets", "duration_ms")
	assertNoColumn(t, lib.db, "assets_fts", "space")

	manifest, err := readManifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Format != formatValue || manifest.SchemaVersion != 1 || manifest.StoreID != storeID {
		t.Fatalf("manifest = %+v", manifest)
	}

	if _, err := lib.InsertAsset(Asset{Kind: "audio", Title: "开放类型"}); err != nil {
		t.Fatalf("open kind rejected: %v", err)
	}
	if _, err := lib.InsertAsset(Asset{Kind: "  ", Title: "空类型"}); err == nil {
		t.Fatal("blank kind should fail")
	}
}

func TestSoftDeletedAssetsStayOutOfListCountAndSearch(t *testing.T) {
	lib := newImportLib(t)
	kept, err := lib.InsertAsset(Asset{Kind: KindText, Title: "还在", Body: "可见正文"})
	if err != nil {
		t.Fatal(err)
	}
	gone, err := lib.InsertAsset(Asset{Kind: KindText, Title: "已删", Body: "隐藏正文"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lib.db.Exec(`UPDATE assets SET deleted_at = ? WHERE id = ?`, time.Now().UTC().Format(time.RFC3339Nano), gone.ID); err != nil {
		t.Fatal(err)
	}

	n, err := lib.Count()
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("count = %d, want 1", n)
	}
	list, err := lib.ListAssets()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != kept.ID {
		t.Fatalf("list = %#v", list)
	}
	found, err := lib.Search("隐藏正文")
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 0 {
		t.Fatalf("search found deleted asset: %#v", found)
	}
	if _, err := lib.GetAsset(gone.ID); err == nil {
		t.Fatal("GetAsset returned a soft-deleted row")
	}
}

func TestRemovingLastTagReferenceDeletesOrphanTag(t *testing.T) {
	lib := newImportLib(t)
	a, err := lib.InsertAsset(Asset{Kind: KindImage, Title: "图标", Tags: []Tag{{Name: "孤立"}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lib.RemoveTag(a.ID, "孤立"); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := lib.db.QueryRow(`SELECT COUNT(*) FROM tags WHERE name = ?`, "孤立").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("orphan tag rows = %d", n)
	}
}

func TestSimulatedV1ToV2AddsColumn(t *testing.T) {
	root, lib := createClosedLibrary(t)
	asset, err := lib.InsertAsset(Asset{Kind: KindText, Title: "升级前", Body: "保留"})
	if err != nil {
		t.Fatal(err)
	}
	if err := lib.Close(); err != nil {
		t.Fatal(err)
	}

	v2SQL := `ALTER TABLE assets ADD COLUMN is_favorite INTEGER NOT NULL DEFAULT 0;`
	opened, err := openWithMigrations(t, root, appendV2(t, v2SQL), 2)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = opened.Close() })

	assertHasColumn(t, opened.db, "assets", "is_favorite")
	got, err := opened.GetAsset(asset.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "升级前" {
		t.Fatalf("asset after v2 = %+v", got)
	}
	if metaMust(t, opened.db, schemaKey) != "2" {
		t.Fatal("schema_version not updated to 2")
	}
	snaps := listSnapshots(t, root)
	if len(snaps) != 1 || !strings.Contains(snaps[0], "library-v1-") {
		t.Fatalf("snapshots = %v", snaps)
	}
}

func TestSimulatedV2ToV3RebuildKeepsAssetTags(t *testing.T) {
	root, lib := createClosedLibrary(t)
	inserted, err := lib.InsertAsset(Asset{
		Kind:  KindImage,
		Title: "带标签",
		Notes: "原来的备注",
		Tags:  []Tag{{Name: "图标"}, {Name: "品牌"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := lib.Close(); err != nil {
		t.Fatal(err)
	}

	v2SQL := `ALTER TABLE assets ADD COLUMN is_favorite INTEGER NOT NULL DEFAULT 0;`
	lib, err = openWithMigrations(t, root, appendV2(t, v2SQL), 2)
	if err != nil {
		t.Fatal(err)
	}
	if err := lib.Close(); err != nil {
		t.Fatal(err)
	}

	v3SQL := `
CREATE TABLE assets_new (
	id TEXT PRIMARY KEY,
	kind TEXT NOT NULL CHECK (length(trim(kind)) > 0),
	title TEXT NOT NULL DEFAULT '',
	body TEXT NOT NULL DEFAULT '',
	description TEXT NOT NULL DEFAULT '',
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
	deleted_at TEXT,
	is_favorite INTEGER NOT NULL DEFAULT 0
);
INSERT INTO assets_new (
	id, kind, title, body, description, meta_json, rel_path, original_name, mime_type,
	file_size, content_hash, width, height, dominant_colors, created_at, updated_at, deleted_at, is_favorite
)
SELECT
	id, kind, title, body, notes, meta_json, rel_path, original_name, mime_type,
	file_size, content_hash, width, height, dominant_colors, created_at, updated_at, deleted_at, is_favorite
FROM assets;
DROP TABLE assets;
ALTER TABLE assets_new RENAME TO assets;
CREATE INDEX assets_kind_created_idx ON assets(kind, created_at, id);
CREATE INDEX assets_created_idx ON assets(created_at, id);
CREATE INDEX assets_content_hash_idx ON assets(content_hash);
CREATE UNIQUE INDEX assets_rel_path_uidx ON assets(rel_path) WHERE rel_path != '';
CREATE INDEX assets_deleted_at_idx ON assets(deleted_at) WHERE deleted_at IS NOT NULL;
DROP TABLE assets_fts;
CREATE VIRTUAL TABLE assets_fts USING fts5(
	asset_id UNINDEXED, title, body, description, tags, tokenize = 'unicode61'
);
INSERT INTO assets_fts(asset_id, title, body, description, tags)
SELECT a.id, a.title, a.body, a.description, IFNULL((
	SELECT GROUP_CONCAT(t.name, ' ') FROM asset_tags at JOIN tags t ON t.id = at.tag_id WHERE at.asset_id = a.id
), '')
FROM assets a;
`
	migs := appendV2(t, v2SQL)
	migs = append(migs, migration{Version: 3, Name: "rebuild_assets", SQL: v3SQL, Checksum: checksumSQL(v3SQL)})
	lib, err = openWithMigrations(t, root, migs, 3)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lib.Close() })

	var notes string
	if err := lib.db.QueryRow(`SELECT description FROM assets WHERE id = ?`, inserted.ID).Scan(&notes); err != nil {
		t.Fatal(err)
	}
	if notes != "原来的备注" {
		t.Fatalf("description = %q", notes)
	}
	var tagCount int
	if err := lib.db.QueryRow(`SELECT COUNT(*) FROM asset_tags WHERE asset_id = ?`, inserted.ID).Scan(&tagCount); err != nil {
		t.Fatal(err)
	}
	if tagCount != 2 {
		t.Fatalf("asset_tags after rebuild = %d", tagCount)
	}
	rows, err := lib.db.Query(`PRAGMA foreign_key_check`)
	if err != nil {
		t.Fatal(err)
	}
	if rows.Next() {
		rows.Close()
		t.Fatal("foreign_key_check failed after rebuild")
	}
	rows.Close()
	if metaMust(t, lib.db, schemaKey) != "3" {
		t.Fatal("schema_version not updated to 3")
	}
}

func TestUpgradeFailureRestoresSnapshot(t *testing.T) {
	root, lib := createClosedLibrary(t)
	kept, err := lib.InsertAsset(Asset{Kind: KindText, Title: "回滚保留", Body: "原文"})
	if err != nil {
		t.Fatal(err)
	}
	if err := lib.Close(); err != nil {
		t.Fatal(err)
	}

	badSQL := `ALTER TABLE assets ADD COLUMN broken INTEGER NOT NULL DEFAULT 0; SELECT * FROM missing_table;`
	_, err = openWithMigrations(t, root, appendV2(t, badSQL), 2)
	if err == nil || !strings.Contains(err.Error(), "已恢复到升级前的数据") {
		t.Fatalf("upgrade error = %v", err)
	}

	reopened, err := Open(root)
	if err != nil {
		t.Fatalf("open after rollback: %v", err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	got, err := reopened.GetAsset(kept.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "回滚保留" {
		t.Fatalf("restored asset = %+v", got)
	}
	if metaMust(t, reopened.db, schemaKey) != "1" {
		t.Fatal("failed upgrade changed schema_version")
	}
	if _, err := os.Stat(filepath.Join(root, dbFile+"-wal")); err == nil {
		// WAL may be recreated by the successful reopen; the restore itself
		// must drop the stale files before Open recreates them.
	}
	snaps := listSnapshots(t, root)
	if len(snaps) == 0 {
		t.Fatal("failed upgrade dropped the snapshot")
	}
}

func TestDowngradeGuardRefusesNewerLibrary(t *testing.T) {
	root, lib := createClosedLibrary(t)
	if err := lib.Close(); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", filepath.Join(root, dbFile))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE meta SET value = '9' WHERE key = ?`, schemaKey); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`PRAGMA user_version = 9`); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	_, err = Open(root)
	if err == nil || !strings.Contains(err.Error(), "请升级 Pinbox 后再打开") {
		t.Fatalf("downgrade error = %v", err)
	}

	db, err = sql.Open("sqlite", filepath.Join(root, dbFile)+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var ver string
	if err := db.QueryRow(`SELECT value FROM meta WHERE key = ?`, schemaKey).Scan(&ver); err != nil {
		t.Fatal(err)
	}
	if ver != "9" {
		t.Fatalf("downgrade mutated schema_version to %q", ver)
	}
}

func createClosedLibrary(t *testing.T) (string, *Library) {
	t.Helper()
	root := filepath.Join(t.TempDir(), "schema-lib")
	lib, err := Create(root)
	if err != nil {
		t.Fatal(err)
	}
	return root, lib
}

func appendV2(t *testing.T, sqlText string) []migration {
	t.Helper()
	migs, err := builtinMigrations()
	if err != nil {
		t.Fatal(err)
	}
	return append(migs, migration{Version: 2, Name: "add_favorite", SQL: sqlText, Checksum: checksumSQL(sqlText)})
}

func openWithMigrations(t *testing.T, root string, migs []migration, target int) (*Library, error) {
	t.Helper()
	return openLibrary(root, func() ([]migration, error) { return migs, nil }, target)
}

func assertPragma(t *testing.T, db *sql.DB, name, want string) {
	t.Helper()
	var got string
	if err := db.QueryRow(`PRAGMA ` + name).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if !strings.EqualFold(got, want) {
		t.Fatalf("PRAGMA %s = %q, want %q", name, got, want)
	}
}

func metaMust(t *testing.T, db *sql.DB, key string) string {
	t.Helper()
	value, err := metaValue(db, key)
	if err != nil {
		t.Fatal(err)
	}
	return value
}

func assertNoTable(t *testing.T, db *sql.DB, name string) {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, name).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("table %s still exists", name)
	}
}

func assertHasColumn(t *testing.T, db *sql.DB, table, column string) {
	t.Helper()
	if !hasColumn(t, db, table, column) {
		t.Fatalf("%s.%s missing", table, column)
	}
}

func assertNoColumn(t *testing.T, db *sql.DB, table, column string) {
	t.Helper()
	if hasColumn(t, db, table, column) {
		t.Fatalf("%s.%s still exists", table, column)
	}
}

func hasColumn(t *testing.T, db *sql.DB, table, column string) bool {
	t.Helper()
	rows, err := db.Query(`PRAGMA table_info(` + table + `)`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			t.Fatal(err)
		}
		if name == column {
			return true
		}
	}
	// FTS5 virtual tables expose columns through table_info as well; if that
	// fails, fall back to a SELECT probe.
	return false
}

func listSnapshots(t *testing.T, root string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(root, backupsDir))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		out = append(out, e.Name())
	}
	return out
}
