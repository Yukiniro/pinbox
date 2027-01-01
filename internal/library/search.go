package library

import (
	"strings"
	"unicode"
)

// Search finds assets with FTS5 and falls back to LIKE so short Chinese
// queries still match. An empty query lists the whole library.
func (l *Library) Search(query string) ([]Asset, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return l.ListAssets()
	}
	seen := map[string]bool{}
	var ids []string

	if fts := ftsQuery(query); fts != "" {
		rows, err := l.db.Query(`SELECT asset_id FROM assets_fts WHERE assets_fts MATCH ?`, fts)
		if err == nil {
			ids = appendUnique(ids, seen, rows)
			_ = rows.Close()
		}
	}

	if needsLike(query) || len(ids) == 0 {
		like := "%" + escapeLike(query) + "%"
		rows, err := l.db.Query(`
SELECT DISTINCT a.id
FROM assets a
LEFT JOIN spaces s ON s.id = a.space_id
LEFT JOIN asset_tags at ON at.asset_id = a.id
LEFT JOIN tags t ON t.id = at.tag_id
WHERE a.title LIKE ? ESCAPE '\'
   OR a.body LIKE ? ESCAPE '\'
   OR a.notes LIKE ? ESCAPE '\'
   OR IFNULL(s.name, '') LIKE ? ESCAPE '\'
   OR IFNULL(t.name, '') LIKE ? ESCAPE '\'
ORDER BY a.created_at ASC, a.id ASC`, like, like, like, like, like)
		if err != nil {
			return nil, err
		}
		ids = appendUnique(ids, seen, rows)
		_ = rows.Close()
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

func ftsQuery(q string) string {
	fields := strings.Fields(q)
	if len(fields) == 0 {
		return ""
	}
	parts := make([]string, 0, len(fields))
	for _, f := range fields {
		f = strings.ReplaceAll(f, `"`, "")
		if f == "" {
			continue
		}
		parts = append(parts, `"`+f+`"`)
	}
	return strings.Join(parts, " ")
}

func needsLike(q string) bool {
	for _, r := range q {
		if unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul) {
			return true
		}
	}
	return false
}

func escapeLike(q string) string {
	q = strings.ReplaceAll(q, `\`, `\\`)
	q = strings.ReplaceAll(q, `%`, `\%`)
	q = strings.ReplaceAll(q, `_`, `\_`)
	return q
}

func appendUnique(ids []string, seen map[string]bool, rows interface {
	Next() bool
	Scan(dest ...any) error
	Err() error
}) []string {
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			continue
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
	}
	return ids
}
