package library

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCheckIntegrityDetectsMissingAndTamperedFilesWithoutDroppingRows(t *testing.T) {
	lib := newImportLib(t)
	missingAsset := importPNG(t, lib, "missing.png")
	tamperedAsset := importPNG(t, lib, "tampered.png")

	missingAbs, err := lib.AbsPath(missingAsset.RelPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(missingAbs); err != nil {
		t.Fatal(err)
	}
	tamperedAbs, err := lib.AbsPath(tamperedAsset.RelPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(tamperedAbs, []byte("tampered-bytes"), 0o644); err != nil {
		t.Fatal(err)
	}

	report, err := lib.CheckIntegrity()
	if err != nil {
		t.Fatal(err)
	}
	if !report.IntegrityOK || !report.ForeignKeyOK {
		t.Fatalf("db checks = %+v", report)
	}
	if len(report.MissingFiles) != 1 || report.MissingFiles[0].AssetID != missingAsset.ID {
		t.Fatalf("missing = %+v", report.MissingFiles)
	}
	if len(report.CorruptFiles) != 1 || report.CorruptFiles[0].AssetID != tamperedAsset.ID {
		t.Fatalf("corrupt = %+v", report.CorruptFiles)
	}
	reason := report.CorruptFiles[0].Reason
	if reason == "" || (!strings.Contains(reason, "哈希") && !strings.Contains(reason, "大小")) {
		t.Fatalf("corrupt reason = %q", reason)
	}

	if _, err := lib.Repair(RepairOptions{}); err != nil {
		t.Fatal(err)
	}
	if _, err := lib.GetAsset(missingAsset.ID); err != nil {
		t.Fatalf("missing asset row was removed: %v", err)
	}
	if _, err := lib.GetAsset(tamperedAsset.ID); err != nil {
		t.Fatalf("tampered asset row was removed: %v", err)
	}
	var n int
	if err := lib.db.QueryRow(`SELECT COUNT(*) FROM assets WHERE id IN (?, ?)`, missingAsset.ID, tamperedAsset.ID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("asset rows = %d, want 2", n)
	}
}

func TestRepairQuarantinesOrphansAndKeepsSoftDeletedFiles(t *testing.T) {
	lib := newImportLib(t)
	live := importPNG(t, lib, "live.png")
	deleted := importPNG(t, lib, "deleted.png")
	if _, err := lib.db.Exec(`UPDATE assets SET deleted_at = ? WHERE id = ?`, time.Now().UTC().Format(time.RFC3339Nano), deleted.ID); err != nil {
		t.Fatal(err)
	}

	orphanRel := "files/orphan-asset/stray.bin"
	orphanAbs := filepath.Join(lib.Root(), filepath.FromSlash(orphanRel))
	if err := os.MkdirAll(filepath.Dir(orphanAbs), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(orphanAbs, []byte("orphan"), 0o644); err != nil {
		t.Fatal(err)
	}

	report, err := lib.CheckIntegrity()
	if err != nil {
		t.Fatal(err)
	}
	if len(report.OrphanFiles) != 1 || report.OrphanFiles[0] != orphanRel {
		t.Fatalf("orphans = %v", report.OrphanFiles)
	}
	for _, rel := range report.OrphanFiles {
		if rel == deleted.RelPath || rel == live.RelPath {
			t.Fatalf("referenced file treated as orphan: %s", rel)
		}
	}

	repair, err := lib.Repair(RepairOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(repair.Quarantined) != 1 || repair.Quarantined[0] != orphanRel {
		t.Fatalf("quarantined = %v", repair.Quarantined)
	}
	if _, err := os.Stat(orphanAbs); !os.IsNotExist(err) {
		t.Fatal("orphan file still in files/")
	}
	quarantined := filepath.Join(repair.QuarantineDir, filepath.FromSlash(orphanRel))
	if _, err := os.Stat(quarantined); err != nil {
		t.Fatalf("orphan was not moved into backups/orphans: %v", err)
	}
	if !strings.Contains(repair.QuarantineDir, filepath.Join(backupsDir, orphanQuarantineDir)) {
		t.Fatalf("quarantine dir = %s", repair.QuarantineDir)
	}

	deletedAbs, err := lib.AbsPath(deleted.RelPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(deletedAbs); err != nil {
		t.Fatalf("soft-deleted file was quarantined: %v", err)
	}
	liveAbs, err := lib.AbsPath(live.RelPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(liveAbs); err != nil {
		t.Fatalf("live file missing after repair: %v", err)
	}

	after, err := lib.CheckIntegrity()
	if err != nil {
		t.Fatal(err)
	}
	if len(after.OrphanFiles) != 0 {
		t.Fatalf("orphans after repair = %v", after.OrphanFiles)
	}
}

func TestRepairRebuildsFTSCleansOrphanTagsAndClearsThumbs(t *testing.T) {
	lib := newImportLib(t)
	asset, err := lib.CreateText(TextDraft{Title: "可检索标题", Body: "独特检索词斑马", Tags: []Tag{{Name: "保留"}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lib.db.Exec(`DELETE FROM assets_fts WHERE asset_id = ?`, asset.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := lib.db.Exec(`INSERT INTO assets_fts(asset_id, title, body, notes, tags) VALUES (?, ?, ?, ?, ?)`,
		"ghost-id", "幽灵", "不存在", "", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := lib.db.Exec(`INSERT INTO tags(id, name, created_at) VALUES (?, ?, ?)`,
		"orphan-tag", "无人使用", time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	thumb := filepath.Join(lib.Root(), cacheDir, thumbsDir, "card.jpg")
	if err := os.WriteFile(thumb, []byte("thumb"), 0o644); err != nil {
		t.Fatal(err)
	}

	report, err := lib.CheckIntegrity()
	if err != nil {
		t.Fatal(err)
	}
	if len(report.FTSMissing) != 1 || report.FTSMissing[0] != asset.ID {
		t.Fatalf("fts missing = %v", report.FTSMissing)
	}
	if len(report.FTSExtra) != 1 || report.FTSExtra[0] != "ghost-id" {
		t.Fatalf("fts extra = %v", report.FTSExtra)
	}
	if len(report.OrphanTags) != 1 || report.OrphanTags[0].Name != "无人使用" {
		t.Fatalf("orphan tags = %+v", report.OrphanTags)
	}

	found, err := lib.Search("独特检索词斑马")
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 {
		t.Fatalf("LIKE fallback should still find the asset, got %#v", found)
	}

	repair, err := lib.Repair(RepairOptions{ClearThumbs: true})
	if err != nil {
		t.Fatal(err)
	}
	if !repair.FTSRebuilt || repair.OrphanTagsRemoved != 1 || !repair.ThumbsCleared {
		t.Fatalf("repair report = %+v", repair)
	}
	if _, err := os.Stat(thumb); !os.IsNotExist(err) {
		t.Fatal("thumbnail cache was not cleared")
	}
	if _, err := os.Stat(filepath.Join(lib.Root(), cacheDir, thumbsDir)); err != nil {
		t.Fatalf("thumbs dir missing after clear: %v", err)
	}

	after, err := lib.CheckIntegrity()
	if err != nil {
		t.Fatal(err)
	}
	if !after.OK() {
		t.Fatalf("library still unhealthy: %+v", after)
	}
	var tagCount int
	if err := lib.db.QueryRow(`SELECT COUNT(*) FROM tags WHERE name = ?`, "无人使用").Scan(&tagCount); err != nil {
		t.Fatal(err)
	}
	if tagCount != 0 {
		t.Fatal("orphan tag row still present")
	}
	var kept int
	if err := lib.db.QueryRow(`SELECT COUNT(*) FROM tags WHERE name = ?`, "保留").Scan(&kept); err != nil {
		t.Fatal(err)
	}
	if kept != 1 {
		t.Fatal("referenced tag was removed")
	}
	got, err := lib.Search("独特检索词斑马")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != asset.ID {
		t.Fatalf("search after FTS rebuild = %#v", got)
	}
}

func TestRepairRefusesCorruptDatabase(t *testing.T) {
	lib := newImportLib(t)
	if _, err := lib.db.Exec(`PRAGMA foreign_keys = OFF`); err != nil {
		t.Fatal(err)
	}
	if _, err := lib.db.Exec(`INSERT INTO asset_tags(asset_id, tag_id) VALUES ('missing-asset', 'missing-tag')`); err != nil {
		t.Fatal(err)
	}
	if _, err := lib.db.Exec(`PRAGMA foreign_keys = ON`); err != nil {
		t.Fatal(err)
	}

	report, err := lib.CheckIntegrity()
	if err != nil {
		t.Fatal(err)
	}
	if report.ForeignKeyOK {
		t.Fatal("expected foreign_key_check to fail")
	}
	if _, err := lib.Repair(RepairOptions{}); err == nil || !strings.Contains(err.Error(), "请从快照恢复") {
		t.Fatalf("repair error = %v", err)
	}
	var n int
	if err := lib.db.QueryRow(`SELECT COUNT(*) FROM asset_tags WHERE asset_id = ?`, "missing-asset").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatal("repair rewrote a database that failed foreign_key_check")
	}
}

func importPNG(t *testing.T, lib *Library, name string) Asset {
	t.Helper()
	path := writeTemp(t, t.TempDir(), name, tinyPNG(t))
	asset, err := lib.ImportFile(path, ImportOptions{Kind: KindImage, Title: name})
	if err != nil {
		t.Fatal(err)
	}
	return asset
}
