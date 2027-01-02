package library

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

const alive = `deleted_at IS NULL`

// Count returns the number of live assets. A new library is always 0.
func (l *Library) Count() (int, error) {
	if l == nil || l.db == nil {
		return 0, ErrClosed
	}
	var n int
	err := l.db.QueryRow(`SELECT COUNT(*) FROM assets WHERE ` + alive).Scan(&n)
	return n, err
}

// ListAssets returns every live asset in stable created order.
func (l *Library) ListAssets() ([]Asset, error) {
	return l.list(`SELECT id FROM assets WHERE ` + alive + ` ORDER BY created_at ASC, id ASC`)
}

// GetAsset loads one live asset by ID.
func (l *Library) GetAsset(id string) (Asset, error) {
	assets, err := l.list(`SELECT id FROM assets WHERE id = ? AND `+alive, id)
	if err != nil {
		return Asset{}, err
	}
	if len(assets) == 0 {
		return Asset{}, fmt.Errorf("找不到资产：%s", id)
	}
	return assets[0], nil
}

// InsertAsset writes a real asset. RelPath must already be relative.
func (l *Library) InsertAsset(a Asset) (Asset, error) {
	if l == nil || l.db == nil {
		return Asset{}, ErrClosed
	}
	a.Kind = Kind(strings.TrimSpace(string(a.Kind)))
	if a.Kind == "" {
		return Asset{}, fmt.Errorf("资产类型不能为空")
	}
	rel, err := NormalizeRelPath(a.RelPath)
	if err != nil {
		return Asset{}, err
	}
	a.RelPath = rel
	if a.ID == "" {
		a.ID = shortID()
	}
	now := time.Now().UTC()
	if a.CreatedAt.IsZero() {
		a.CreatedAt = now
	}
	if a.UpdatedAt.IsZero() {
		a.UpdatedAt = a.CreatedAt
	}
	if a.DominantColors == nil {
		a.DominantColors = []string{}
	}
	if strings.TrimSpace(a.MetaJSON) == "" {
		a.MetaJSON = "{}"
	}
	colors, err := json.Marshal(a.DominantColors)
	if err != nil {
		return Asset{}, err
	}

	tx, err := l.db.Begin()
	if err != nil {
		return Asset{}, err
	}
	defer func() { _ = tx.Rollback() }()

	_, err = tx.Exec(`
INSERT INTO assets(
	id, kind, title, body, notes, meta_json, rel_path, original_name, mime_type,
	file_size, content_hash, width, height, dominant_colors, created_at, updated_at, deleted_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		a.ID, string(a.Kind), a.Title, a.Body, a.Notes, a.MetaJSON, a.RelPath, a.OriginalName, a.MIME,
		a.FileSize, a.ContentHash, a.Width, a.Height, string(colors),
		a.CreatedAt.Format(time.RFC3339Nano), a.UpdatedAt.Format(time.RFC3339Nano), deletedAtValue(a.DeletedAt),
	)
	if err != nil {
		return Asset{}, err
	}

	tags, err := upsertTags(tx, a.Tags)
	if err != nil {
		return Asset{}, err
	}
	a.Tags = tags
	for _, tag := range tags {
		if _, err := tx.Exec(`INSERT INTO asset_tags(asset_id, tag_id) VALUES(?, ?)`, a.ID, tag.ID); err != nil {
			return Asset{}, err
		}
	}
	if err := indexAsset(tx, a); err != nil {
		return Asset{}, err
	}
	if err := tx.Commit(); err != nil {
		return Asset{}, err
	}
	return a, nil
}

func (l *Library) updateAsset(a Asset) (Asset, error) {
	rel, err := NormalizeRelPath(a.RelPath)
	if err != nil {
		return Asset{}, err
	}
	a.RelPath = rel
	if a.DominantColors == nil {
		a.DominantColors = []string{}
	}
	if strings.TrimSpace(a.MetaJSON) == "" {
		a.MetaJSON = "{}"
	}
	colors, err := json.Marshal(a.DominantColors)
	if err != nil {
		return Asset{}, err
	}

	tx, err := l.db.Begin()
	if err != nil {
		return Asset{}, err
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.Exec(`
UPDATE assets SET
	title = ?, body = ?, notes = ?, meta_json = ?, rel_path = ?, original_name = ?, mime_type = ?,
	file_size = ?, content_hash = ?, width = ?, height = ?, dominant_colors = ?, updated_at = ?
WHERE id = ? AND deleted_at IS NULL`,
		a.Title, a.Body, a.Notes, a.MetaJSON, a.RelPath, a.OriginalName, a.MIME,
		a.FileSize, a.ContentHash, a.Width, a.Height, string(colors),
		a.UpdatedAt.Format(time.RFC3339Nano), a.ID,
	)
	if err != nil {
		return Asset{}, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return Asset{}, err
	}
	if n == 0 {
		return Asset{}, fmt.Errorf("找不到资产：%s", a.ID)
	}

	if _, err := tx.Exec(`DELETE FROM asset_tags WHERE asset_id = ?`, a.ID); err != nil {
		return Asset{}, err
	}
	tags, err := upsertTags(tx, a.Tags)
	if err != nil {
		return Asset{}, err
	}
	a.Tags = tags
	for _, tag := range tags {
		if _, err := tx.Exec(`INSERT INTO asset_tags(asset_id, tag_id) VALUES(?, ?)`, a.ID, tag.ID); err != nil {
			return Asset{}, err
		}
	}
	if err := pruneOrphanTags(tx); err != nil {
		return Asset{}, err
	}
	if err := indexAsset(tx, a); err != nil {
		return Asset{}, err
	}
	if err := tx.Commit(); err != nil {
		return Asset{}, err
	}
	return l.GetAsset(a.ID)
}

func (l *Library) list(query string, args ...any) ([]Asset, error) {
	if l == nil || l.db == nil {
		return nil, ErrClosed
	}
	rows, err := l.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]Asset, 0, len(ids))
	for _, id := range ids {
		a, err := l.loadAsset(id)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, nil
}

func (l *Library) loadAsset(id string) (Asset, error) {
	var (
		a          Asset
		kind       string
		colorsJSON string
		created    string
		updated    string
		deleted    sql.NullString
	)
	err := l.db.QueryRow(`
SELECT id, kind, title, body, notes, meta_json, rel_path, original_name, mime_type,
       file_size, content_hash, width, height, dominant_colors, created_at, updated_at, deleted_at
FROM assets WHERE id = ?`, id).Scan(
		&a.ID, &kind, &a.Title, &a.Body, &a.Notes, &a.MetaJSON, &a.RelPath, &a.OriginalName, &a.MIME,
		&a.FileSize, &a.ContentHash, &a.Width, &a.Height, &colorsJSON, &created, &updated, &deleted,
	)
	if err != nil {
		return Asset{}, err
	}
	a.Kind = Kind(kind)
	_ = json.Unmarshal([]byte(colorsJSON), &a.DominantColors)
	a.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	a.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updated)
	if deleted.Valid && deleted.String != "" {
		t, err := time.Parse(time.RFC3339Nano, deleted.String)
		if err == nil {
			a.DeletedAt = &t
		}
	}
	if a.RelPath != "" {
		if _, err := NormalizeRelPath(a.RelPath); err != nil {
			return Asset{}, err
		}
	}
	tags, err := l.loadTags(a.ID)
	if err != nil {
		return Asset{}, err
	}
	a.Tags = tags
	return a, nil
}

func (l *Library) loadTags(assetID string) ([]Tag, error) {
	rows, err := l.db.Query(`
SELECT t.id, t.name
FROM tags t
JOIN asset_tags at ON at.tag_id = t.id
WHERE at.asset_id = ?
ORDER BY t.name ASC`, assetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tags []Tag
	for rows.Next() {
		var tag Tag
		if err := rows.Scan(&tag.ID, &tag.Name); err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}
	return tags, rows.Err()
}

func upsertTags(tx *sql.Tx, tags []Tag) ([]Tag, error) {
	out := make([]Tag, 0, len(tags))
	seen := map[string]bool{}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	for _, tag := range tags {
		name := strings.TrimSpace(tag.Name)
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		var id string
		err := tx.QueryRow(`SELECT id FROM tags WHERE name = ?`, name).Scan(&id)
		if err == sql.ErrNoRows {
			id = shortID()
			if _, err := tx.Exec(`INSERT INTO tags(id, name, created_at) VALUES(?, ?, ?)`, id, name, now); err != nil {
				return nil, err
			}
		} else if err != nil {
			return nil, err
		}
		out = append(out, Tag{ID: id, Name: name})
	}
	return out, nil
}

func pruneOrphanTags(tx *sql.Tx) error {
	_, err := tx.Exec(`DELETE FROM tags WHERE id NOT IN (SELECT tag_id FROM asset_tags)`)
	return err
}

func indexAsset(tx *sql.Tx, a Asset) error {
	_, _ = tx.Exec(`DELETE FROM assets_fts WHERE asset_id = ?`, a.ID)
	_, err := tx.Exec(`
INSERT INTO assets_fts(asset_id, title, body, notes, tags)
VALUES (?, ?, ?, ?, ?)`,
		a.ID, a.Title, a.Body, a.Notes, joinTagNames(a.Tags))
	return err
}

func joinTagNames(tags []Tag) string {
	names := make([]string, 0, len(tags))
	for _, tag := range tags {
		names = append(names, tag.Name)
	}
	return strings.Join(names, " ")
}

func deletedAtValue(t *time.Time) any {
	if t == nil || t.IsZero() {
		return nil
	}
	return t.UTC().Format(time.RFC3339Nano)
}
