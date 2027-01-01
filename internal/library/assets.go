package library

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Count returns the number of assets. A new library is always 0.
func (l *Library) Count() (int, error) {
	if l == nil || l.db == nil {
		return 0, ErrClosed
	}
	var n int
	err := l.db.QueryRow(`SELECT COUNT(*) FROM assets`).Scan(&n)
	return n, err
}

// ListAssets returns every asset in stable created order.
func (l *Library) ListAssets() ([]Asset, error) {
	return l.list(`SELECT id FROM assets ORDER BY created_at ASC, id ASC`)
}

// GetAsset loads one asset by ID.
func (l *Library) GetAsset(id string) (Asset, error) {
	assets, err := l.list(`SELECT id FROM assets WHERE id = ?`, id)
	if err != nil {
		return Asset{}, err
	}
	if len(assets) == 0 {
		return Asset{}, fmt.Errorf("找不到资产：%s", id)
	}
	return assets[0], nil
}

// InsertAsset writes a real asset. RelPath must already be relative.
// This is the persistence hook later import work will call; it does not
// invent sample rows.
func (l *Library) InsertAsset(a Asset) (Asset, error) {
	if l == nil || l.db == nil {
		return Asset{}, ErrClosed
	}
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
	colors, err := json.Marshal(a.DominantColors)
	if err != nil {
		return Asset{}, err
	}

	tx, err := l.db.Begin()
	if err != nil {
		return Asset{}, err
	}
	defer func() { _ = tx.Rollback() }()

	spaceID := a.SpaceID
	if a.SpaceName != "" {
		spaceID, err = upsertSpace(tx, a.SpaceName)
		if err != nil {
			return Asset{}, err
		}
		a.SpaceID = spaceID
	}

	_, err = tx.Exec(`
INSERT INTO assets(
	id, kind, title, body, notes, rel_path, space_id, mime,
	width, height, duration_ms, dominant_colors, source, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		a.ID, string(a.Kind), a.Title, a.Body, a.Notes, a.RelPath, nullIfEmpty(spaceID),
		a.MIME, a.Width, a.Height, a.DurationMS, string(colors), a.Source,
		a.CreatedAt.Format(time.RFC3339Nano), a.UpdatedAt.Format(time.RFC3339Nano),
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
		spaceID    sql.NullString
		colorsJSON string
		created    string
		updated    string
	)
	err := l.db.QueryRow(`
SELECT id, kind, title, body, notes, rel_path, space_id, mime,
       width, height, duration_ms, dominant_colors, source, created_at, updated_at
FROM assets WHERE id = ?`, id).Scan(
		&a.ID, &kind, &a.Title, &a.Body, &a.Notes, &a.RelPath, &spaceID, &a.MIME,
		&a.Width, &a.Height, &a.DurationMS, &colorsJSON, &a.Source, &created, &updated,
	)
	if err != nil {
		return Asset{}, err
	}
	a.Kind = Kind(kind)
	if spaceID.Valid {
		a.SpaceID = spaceID.String
		_ = l.db.QueryRow(`SELECT name FROM spaces WHERE id = ?`, a.SpaceID).Scan(&a.SpaceName)
	}
	_ = json.Unmarshal([]byte(colorsJSON), &a.DominantColors)
	a.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	a.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updated)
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

func upsertSpace(tx *sql.Tx, name string) (string, error) {
	name = strings.TrimSpace(name)
	var id string
	err := tx.QueryRow(`SELECT id FROM spaces WHERE name = ?`, name).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != sql.ErrNoRows {
		return "", err
	}
	id = shortID()
	_, err = tx.Exec(`INSERT INTO spaces(id, name) VALUES(?, ?)`, id, name)
	return id, err
}

func upsertTags(tx *sql.Tx, tags []Tag) ([]Tag, error) {
	out := make([]Tag, 0, len(tags))
	seen := map[string]bool{}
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
			if _, err := tx.Exec(`INSERT INTO tags(id, name) VALUES(?, ?)`, id, name); err != nil {
				return nil, err
			}
		} else if err != nil {
			return nil, err
		}
		out = append(out, Tag{ID: id, Name: name})
	}
	return out, nil
}

func indexAsset(tx *sql.Tx, a Asset) error {
	_, _ = tx.Exec(`DELETE FROM assets_fts WHERE asset_id = ?`, a.ID)
	_, err := tx.Exec(`
INSERT INTO assets_fts(asset_id, title, body, notes, tags, space)
VALUES (?, ?, ?, ?, ?, ?)`,
		a.ID, a.Title, a.Body, a.Notes, joinTagNames(a.Tags), a.SpaceName)
	return err
}

func joinTagNames(tags []Tag) string {
	names := make([]string, 0, len(tags))
	for _, tag := range tags {
		names = append(names, tag.Name)
	}
	return strings.Join(names, " ")
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}
