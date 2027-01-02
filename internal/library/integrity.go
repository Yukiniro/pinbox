package library

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const orphanQuarantineDir = "orphans"

// IntegrityReport is a read-only snapshot of library health. Missing or
// damaged files are listed here; asset rows are never rewritten by the check.
type IntegrityReport struct {
	IntegrityOK       bool
	IntegrityMessages []string
	ForeignKeyOK      bool
	ForeignKeyIssues  []string
	MissingFiles      []AssetFileIssue
	CorruptFiles      []AssetFileIssue
	OrphanFiles       []string
	OrphanTags        []Tag
	FTSMissing        []string
	FTSExtra          []string
}

// AssetFileIssue records one live asset whose stored file is missing or
// no longer matches file_size / content_hash.
type AssetFileIssue struct {
	AssetID  string
	RelPath  string
	Reason   string
	WantSize int64
	GotSize  int64
	WantHash string
	GotHash  string
}

// RepairOptions controls optional repair steps. Orphan quarantine, FTS
// rebuild and unused-tag cleanup always run when the database itself is healthy.
type RepairOptions struct {
	ClearThumbs bool
}

// RepairReport describes what Repair changed.
type RepairReport struct {
	Quarantined       []string
	QuarantineDir     string
	FTSRebuilt        bool
	OrphanTagsRemoved int
	ThumbsCleared     bool
}

// OK reports whether the library has no detected problems.
func (r *IntegrityReport) OK() bool {
	if r == nil {
		return false
	}
	return r.IntegrityOK && r.ForeignKeyOK &&
		len(r.MissingFiles) == 0 && len(r.CorruptFiles) == 0 &&
		len(r.OrphanFiles) == 0 && len(r.OrphanTags) == 0 &&
		len(r.FTSMissing) == 0 && len(r.FTSExtra) == 0
}

// CheckIntegrity inspects the open library without modifying asset rows.
func (l *Library) CheckIntegrity() (*IntegrityReport, error) {
	if l == nil || l.db == nil {
		return nil, ErrClosed
	}
	report := &IntegrityReport{IntegrityOK: true, ForeignKeyOK: true}

	if err := collectIntegrityCheck(l.db, report); err != nil {
		return nil, err
	}
	if err := collectForeignKeyCheck(l.db, report); err != nil {
		return nil, err
	}
	if err := collectAssetFiles(l, report); err != nil {
		return nil, err
	}
	if err := collectOrphanFiles(l, report); err != nil {
		return nil, err
	}
	if err := collectOrphanTags(l.db, report); err != nil {
		return nil, err
	}
	if err := collectFTSDrift(l.db, report); err != nil {
		return nil, err
	}
	return report, nil
}

// Repair quarantines orphan files, rebuilds assets_fts and deletes unused
// tags. It never rewrites a database that fails integrity_check or
// foreign_key_check, and it never deletes missing or damaged asset rows.
func (l *Library) Repair(opts RepairOptions) (*RepairReport, error) {
	if l == nil || l.db == nil {
		return nil, ErrClosed
	}
	report, err := l.CheckIntegrity()
	if err != nil {
		return nil, err
	}
	if !report.IntegrityOK || !report.ForeignKeyOK {
		return nil, fmt.Errorf("数据库完整性检查失败，请从快照恢复。未自动改写资料库")
	}

	out := &RepairReport{}
	if len(report.OrphanFiles) > 0 {
		dir, moved, err := quarantineOrphans(l.root, report.OrphanFiles)
		if err != nil {
			return out, err
		}
		out.QuarantineDir = dir
		out.Quarantined = moved
	}
	if err := rebuildFTS(l.db); err != nil {
		return out, err
	}
	out.FTSRebuilt = true

	n, err := deleteOrphanTags(l.db)
	if err != nil {
		return out, err
	}
	out.OrphanTagsRemoved = n

	if opts.ClearThumbs {
		if err := clearThumbs(l.root); err != nil {
			return out, err
		}
		out.ThumbsCleared = true
	}
	return out, nil
}

func collectIntegrityCheck(db *sql.DB, report *IntegrityReport) error {
	rows, err := db.Query(`PRAGMA integrity_check`)
	if err != nil {
		return err
	}
	defer rows.Close()
	var messages []string
	for rows.Next() {
		var msg string
		if err := rows.Scan(&msg); err != nil {
			return err
		}
		messages = append(messages, msg)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if len(messages) == 1 && messages[0] == "ok" {
		report.IntegrityOK = true
		return nil
	}
	report.IntegrityOK = false
	report.IntegrityMessages = messages
	return nil
}

func collectForeignKeyCheck(db *sql.DB, report *IntegrityReport) error {
	rows, err := db.Query(`PRAGMA foreign_key_check`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var table, parent string
		var rowid sql.NullInt64
		var fkid int
		if err := rows.Scan(&table, &rowid, &parent, &fkid); err != nil {
			return err
		}
		report.ForeignKeyOK = false
		id := ""
		if rowid.Valid {
			id = fmt.Sprintf("%d", rowid.Int64)
		}
		report.ForeignKeyIssues = append(report.ForeignKeyIssues,
			fmt.Sprintf("%s rowid=%s parent=%s fkid=%d", table, id, parent, fkid))
	}
	return rows.Err()
}

func collectAssetFiles(l *Library, report *IntegrityReport) error {
	rows, err := l.db.Query(`
SELECT id, rel_path, file_size, content_hash
FROM assets
WHERE deleted_at IS NULL AND rel_path != ''
ORDER BY id ASC`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id, rel, hash string
		var size int64
		if err := rows.Scan(&id, &rel, &size, &hash); err != nil {
			return err
		}
		issue, missing, err := inspectAssetFile(l.root, id, rel, size, hash)
		if err != nil {
			return err
		}
		if missing {
			report.MissingFiles = append(report.MissingFiles, issue)
			continue
		}
		if issue.Reason != "" {
			report.CorruptFiles = append(report.CorruptFiles, issue)
		}
	}
	return rows.Err()
}

func inspectAssetFile(root, id, rel string, wantSize int64, wantHash string) (AssetFileIssue, bool, error) {
	issue := AssetFileIssue{
		AssetID:  id,
		RelPath:  rel,
		WantSize: wantSize,
		WantHash: wantHash,
	}
	abs, err := joinRoot(root, rel)
	if err != nil {
		issue.Reason = "路径无效"
		return issue, true, nil
	}
	info, err := os.Stat(abs)
	if err != nil {
		if os.IsNotExist(err) {
			issue.Reason = "文件缺失"
			return issue, true, nil
		}
		return issue, false, err
	}
	if !info.Mode().IsRegular() {
		issue.Reason = "文件缺失"
		return issue, true, nil
	}
	gotSize, gotHash, err := hashFile(abs)
	if err != nil {
		return issue, false, err
	}
	issue.GotSize = gotSize
	issue.GotHash = gotHash
	switch {
	case gotSize != wantSize && !strings.EqualFold(gotHash, wantHash):
		issue.Reason = "文件大小和内容哈希都不匹配"
	case gotSize != wantSize:
		issue.Reason = "文件大小不匹配"
	case wantHash != "" && !strings.EqualFold(gotHash, wantHash):
		issue.Reason = "内容哈希不匹配"
	case wantHash == "" && gotHash != "":
		issue.Reason = "内容哈希不匹配"
	}
	return issue, false, nil
}

func collectOrphanFiles(l *Library, report *IntegrityReport) error {
	referenced := map[string]bool{}
	rows, err := l.db.Query(`SELECT rel_path FROM assets WHERE rel_path != ''`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var rel string
		if err := rows.Scan(&rel); err != nil {
			return err
		}
		norm, err := NormalizeRelPath(rel)
		if err != nil {
			referenced[filepath.ToSlash(rel)] = true
			continue
		}
		if norm != "" {
			referenced[norm] = true
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}

	filesRoot := l.FilesDir()
	err = filepath.Walk(filesRoot, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if info.IsDir() || !info.Mode().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(l.root, p)
		if err != nil {
			return err
		}
		slash := filepath.ToSlash(rel)
		if !referenced[slash] {
			report.OrphanFiles = append(report.OrphanFiles, slash)
		}
		return nil
	})
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func collectOrphanTags(db *sql.DB, report *IntegrityReport) error {
	rows, err := db.Query(`
SELECT id, name FROM tags
WHERE id NOT IN (SELECT tag_id FROM asset_tags)
ORDER BY name ASC, id ASC`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var tag Tag
		if err := rows.Scan(&tag.ID, &tag.Name); err != nil {
			return err
		}
		report.OrphanTags = append(report.OrphanTags, tag)
	}
	return rows.Err()
}

func collectFTSDrift(db *sql.DB, report *IntegrityReport) error {
	live := map[string]bool{}
	rows, err := db.Query(`SELECT id FROM assets WHERE deleted_at IS NULL`)
	if err != nil {
		return err
	}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			_ = rows.Close()
			return err
		}
		live[id] = true
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	_ = rows.Close()

	indexed := map[string]bool{}
	ftsRows, err := db.Query(`SELECT asset_id FROM assets_fts`)
	if err != nil {
		return err
	}
	defer ftsRows.Close()
	for ftsRows.Next() {
		var id string
		if err := ftsRows.Scan(&id); err != nil {
			return err
		}
		indexed[id] = true
		if !live[id] {
			report.FTSExtra = append(report.FTSExtra, id)
		}
	}
	if err := ftsRows.Err(); err != nil {
		return err
	}
	for id := range live {
		if !indexed[id] {
			report.FTSMissing = append(report.FTSMissing, id)
		}
	}
	return nil
}

func quarantineOrphans(root string, orphans []string) (string, []string, error) {
	stamp := time.Now().UTC().Format("20060102T150405Z")
	dir := filepath.Join(root, backupsDir, orphanQuarantineDir, stamp)
	if _, err := os.Stat(dir); err == nil {
		dir = dir + "-" + shortID()[:8]
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", nil, err
	}
	moved := make([]string, 0, len(orphans))
	for _, rel := range orphans {
		src, err := joinRoot(root, rel)
		if err != nil {
			return dir, moved, err
		}
		dest := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return dir, moved, err
		}
		if err := moveFile(src, dest); err != nil {
			return dir, moved, err
		}
		moved = append(moved, rel)
	}
	return dir, moved, nil
}

func moveFile(src, dest string) error {
	if err := os.Rename(src, dest); err == nil {
		return nil
	}
	if err := copyFile(src, dest); err != nil {
		return err
	}
	return os.Remove(src)
}

func rebuildFTS(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`DELETE FROM assets_fts`); err != nil {
		return err
	}
	rows, err := tx.Query(`
SELECT a.id, a.title, a.body, a.notes,
       IFNULL((
         SELECT GROUP_CONCAT(name, ' ') FROM (
           SELECT t.name AS name
           FROM asset_tags at
           JOIN tags t ON t.id = at.tag_id
           WHERE at.asset_id = a.id
           ORDER BY t.name ASC
         )
       ), '')
FROM assets a
WHERE a.deleted_at IS NULL
ORDER BY a.id ASC`)
	if err != nil {
		return err
	}
	type ftsRow struct {
		id, title, body, notes, tags string
	}
	var items []ftsRow
	for rows.Next() {
		var item ftsRow
		if err := rows.Scan(&item.id, &item.title, &item.body, &item.notes, &item.tags); err != nil {
			_ = rows.Close()
			return err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	_ = rows.Close()
	for _, item := range items {
		if _, err := tx.Exec(`
INSERT INTO assets_fts(asset_id, title, body, notes, tags)
VALUES (?, ?, ?, ?, ?)`, item.id, item.title, item.body, item.notes, item.tags); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func deleteOrphanTags(db *sql.DB) (int, error) {
	res, err := db.Exec(`DELETE FROM tags WHERE id NOT IN (SELECT tag_id FROM asset_tags)`)
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	return int(n), err
}

func clearThumbs(root string) error {
	dir := filepath.Join(root, cacheDir, thumbsDir)
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	return os.MkdirAll(dir, 0o755)
}

func hashFile(path string) (int64, string, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, "", err
	}
	defer f.Close()
	hasher := sha256.New()
	n, err := io.Copy(hasher, f)
	if err != nil {
		return 0, "", err
	}
	return n, hex.EncodeToString(hasher.Sum(nil)), nil
}
