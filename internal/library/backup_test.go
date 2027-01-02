package library

import (
	"archive/zip"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExportRestoreRoundtripKeepsAssetsTagsAndHashes(t *testing.T) {
	srcRoot := filepath.Join(t.TempDir(), "src-lib")
	lib, err := Create(srcRoot)
	if err != nil {
		t.Fatal(err)
	}

	pngPath := writeTemp(t, t.TempDir(), "icon.png", tinyPNG(t))
	image, err := lib.ImportFile(pngPath, ImportOptions{
		Kind:  KindImage,
		Title: "应用图标",
		Tags:  []Tag{{Name: "图标"}, {Name: "品牌"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lib.UpdateNotes(image.ID, "备份备注"); err != nil {
		t.Fatal(err)
	}
	text, err := lib.CreateText(TextDraft{
		Title: "提示词草稿",
		Body:  "画一个 {{subject}} 图标",
		Tags:  []Tag{{Name: "提示词"}},
	})
	if err != nil {
		t.Fatal(err)
	}

	thumb := filepath.Join(srcRoot, cacheDir, thumbsDir, "stale.jpg")
	if err := os.WriteFile(thumb, []byte("thumb"), 0o644); err != nil {
		t.Fatal(err)
	}

	archive := filepath.Join(t.TempDir(), "pinbox-backup.zip")
	if err := lib.ExportBackup(archive); err != nil {
		t.Fatal(err)
	}
	if err := lib.Close(); err != nil {
		t.Fatal(err)
	}

	names := zipNames(t, archive)
	for _, name := range names {
		if strings.Contains(name, "\\") {
			t.Fatalf("zip path is not slash-normalized: %q", name)
		}
		if strings.HasPrefix(name, cacheDir+"/") || name == cacheDir+"/" || name == cacheDir {
			t.Fatalf("backup included cache: %q", name)
		}
		if name == dbFile+"-wal" || name == dbFile+"-shm" {
			t.Fatalf("backup included sidecar %q", name)
		}
		if strings.HasPrefix(name, backupsDir+"/") {
			t.Fatalf("backup included backups: %q", name)
		}
	}
	if !containsName(names, dbFile) || !containsName(names, manifestFile) {
		t.Fatalf("archive names = %v", names)
	}
	if !containsPrefix(names, filesDir+"/") {
		t.Fatalf("archive missing files/: %v", names)
	}

	dest := filepath.Join(t.TempDir(), "restored-lib")
	if err := RestoreBackup(archive, dest); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dest, cacheDir, thumbsDir, "stale.jpg")); !os.IsNotExist(err) {
		t.Fatal("restore copied cache/thumbs")
	}

	opened, err := Open(dest)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = opened.Close() })

	gotImage, err := opened.GetAsset(image.ID)
	if err != nil {
		t.Fatal(err)
	}
	if gotImage.Title != "应用图标" || gotImage.Notes != "备份备注" {
		t.Fatalf("restored image = %+v", gotImage)
	}
	if gotImage.RelPath != image.RelPath || gotImage.ContentHash != image.ContentHash || gotImage.FileSize != image.FileSize {
		t.Fatalf("fingerprint changed: %+v vs %+v", gotImage, image)
	}
	if filepath.IsAbs(gotImage.RelPath) || !strings.HasPrefix(gotImage.RelPath, "files/") {
		t.Fatalf("rel path = %q", gotImage.RelPath)
	}
	if len(gotImage.Tags) != 2 {
		t.Fatalf("tags = %+v", gotImage.Tags)
	}
	abs, err := opened.AbsPath(gotImage.RelPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(abs); err != nil {
		t.Fatalf("restored file missing: %v", err)
	}

	gotText, err := opened.GetAsset(text.ID)
	if err != nil {
		t.Fatal(err)
	}
	if gotText.Body != text.Body || len(gotText.Tags) != 1 || gotText.Tags[0].Name != "提示词" {
		t.Fatalf("restored text = %+v", gotText)
	}
	found, err := opened.Search("提示词草稿")
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 || found[0].ID != text.ID {
		t.Fatalf("search after restore = %#v", found)
	}
}

func TestRestoreSnapshotsExistingLibraryAndRejectsBadArchives(t *testing.T) {
	srcRoot := filepath.Join(t.TempDir(), "backup-src")
	src, err := Create(srcRoot)
	if err != nil {
		t.Fatal(err)
	}
	kept, err := src.CreateText(TextDraft{Title: "备份里的文本", Body: "来自归档"})
	if err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(t.TempDir(), "good.zip")
	if err := src.ExportBackup(archive); err != nil {
		t.Fatal(err)
	}
	if err := src.Close(); err != nil {
		t.Fatal(err)
	}

	target := filepath.Join(t.TempDir(), "live-lib")
	live, err := Create(target)
	if err != nil {
		t.Fatal(err)
	}
	old, err := live.CreateText(TextDraft{Title: "恢复前文本", Body: "将被替换"})
	if err != nil {
		t.Fatal(err)
	}
	if err := live.Close(); err != nil {
		t.Fatal(err)
	}

	if err := RestoreBackup(archive, target); err != nil {
		t.Fatal(err)
	}

	snaps := preRestoreSnapshots(t, target)
	if len(snaps) != 1 {
		t.Fatalf("pre-restore snapshots = %v", snaps)
	}
	snapLib, err := Open(snaps[0])
	if err != nil {
		t.Fatalf("open snapshot: %v", err)
	}
	gotOld, err := snapLib.GetAsset(old.ID)
	if err != nil {
		t.Fatal(err)
	}
	if gotOld.Title != "恢复前文本" {
		t.Fatalf("snapshot asset = %+v", gotOld)
	}
	_ = snapLib.Close()

	restored, err := Open(target)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = restored.Close() })
	if _, err := restored.GetAsset(old.ID); err == nil {
		t.Fatal("restore left the previous library asset in place")
	}
	got, err := restored.GetAsset(kept.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "备份里的文本" {
		t.Fatalf("restored asset = %+v", got)
	}
	if err := restored.Close(); err != nil {
		t.Fatal(err)
	}

	before := readFile(t, filepath.Join(target, dbFile))

	badZip := filepath.Join(t.TempDir(), "not-a-zip.zip")
	if err := os.WriteFile(badZip, []byte("definitely not a zip"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := RestoreBackup(badZip, target); err == nil {
		t.Fatal("expected invalid archive to fail")
	}
	assertFileUnchanged(t, filepath.Join(target, dbFile), before)

	missingDB := filepath.Join(t.TempDir(), "missing-db.zip")
	writeTestZip(t, missingDB, map[string][]byte{
		manifestFile: mustManifestJSON(t, 1),
	})
	if err := RestoreBackup(missingDB, target); err == nil || !strings.Contains(err.Error(), "library.db") {
		t.Fatalf("missing db error = %v", err)
	}
	assertFileUnchanged(t, filepath.Join(target, dbFile), before)

	newer := filepath.Join(t.TempDir(), "newer.zip")
	writeNewerVersionArchive(t, archive, newer)
	if err := RestoreBackup(newer, target); err == nil || !strings.Contains(err.Error(), "请升级 Pinbox") {
		t.Fatalf("newer version error = %v", err)
	}
	assertFileUnchanged(t, filepath.Join(target, dbFile), before)

	slip := filepath.Join(t.TempDir(), "slip.zip")
	writeTestZip(t, slip, map[string][]byte{
		"../escape.txt": []byte("nope"),
		dbFile:          readFile(t, filepath.Join(srcRoot, dbFile)),
		manifestFile:    readFile(t, filepath.Join(srcRoot, manifestFile)),
	})
	if err := RestoreBackup(slip, target); err == nil || !strings.Contains(err.Error(), "路径") {
		t.Fatalf("zip-slip error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(target), "escape.txt")); !os.IsNotExist(err) {
		t.Fatal("zip-slip wrote outside the restore directory")
	}
	assertFileUnchanged(t, filepath.Join(target, dbFile), before)

	reopened, err := Open(target)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	if _, err := reopened.GetAsset(kept.ID); err != nil {
		t.Fatalf("failed restore mutated the live library: %v", err)
	}
}

func zipNames(t *testing.T, archive string) []string {
	t.Helper()
	r, err := zip.OpenReader(archive)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	var names []string
	for _, f := range r.File {
		names = append(names, f.Name)
	}
	return names
}

func containsName(names []string, want string) bool {
	for _, name := range names {
		if name == want {
			return true
		}
	}
	return false
}

func containsPrefix(names []string, prefix string) bool {
	for _, name := range names {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

func preRestoreSnapshots(t *testing.T, root string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(root, backupsDir))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() && strings.HasPrefix(e.Name(), preRestorePrefix) {
			out = append(out, filepath.Join(root, backupsDir, e.Name()))
		}
	}
	return out
}

func writeTestZip(t *testing.T, dest string, files map[string][]byte) {
	t.Helper()
	f, err := os.Create(dest)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for name, data := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func mustManifestJSON(t *testing.T, version int) []byte {
	t.Helper()
	data, err := json.Marshal(Manifest{Format: formatValue, SchemaVersion: version, StoreID: "test"})
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func writeNewerVersionArchive(t *testing.T, srcArchive, dest string) {
	t.Helper()
	tmp := t.TempDir()
	if err := extractBackupZip(srcArchive, tmp); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", filepath.Join(tmp, dbFile))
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
	manifest, err := readManifest(tmp)
	if err != nil {
		t.Fatal(err)
	}
	manifest.SchemaVersion = 9
	if err := writeManifest(tmp, manifest); err != nil {
		t.Fatal(err)
	}

	out, err := os.Create(dest)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(out)
	if err := addFileToZip(zw, filepath.Join(tmp, dbFile), dbFile); err != nil {
		t.Fatal(err)
	}
	if err := addFileToZip(zw, filepath.Join(tmp, manifestFile), manifestFile); err != nil {
		t.Fatal(err)
	}
	if err := addDirToZip(zw, filepath.Join(tmp, filesDir), filesDir, ""); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := out.Close(); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func assertFileUnchanged(t *testing.T, path string, before []byte) {
	t.Helper()
	after := readFile(t, path)
	if string(after) != string(before) {
		t.Fatalf("%s changed after rejected restore", path)
	}
}
