package library

import "testing"

func TestNormalizeRelPath(t *testing.T) {
	got, err := NormalizeRelPath(`files\icon.png`)
	if err != nil {
		t.Fatal(err)
	}
	if got != "files/icon.png" {
		t.Fatalf("got %q", got)
	}
	if _, err := NormalizeRelPath("/tmp/icon.png"); err == nil {
		t.Fatal("absolute path should fail")
	}
	if _, err := NormalizeRelPath("files/../secret"); err == nil {
		t.Fatal("parent escape should fail")
	}
	if _, err := NormalizeRelPath("notes/icon.png"); err == nil {
		t.Fatal("path outside files/ should fail")
	}
}
