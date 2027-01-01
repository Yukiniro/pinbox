package library

import (
	"path/filepath"
	"testing"
)

func TestSearchFTSAndChineseLikeFallback(t *testing.T) {
	lib, err := Create(filepath.Join(t.TempDir(), "lib"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lib.Close() })

	if _, err := lib.InsertAsset(Asset{
		Kind:      KindImage,
		Title:     "晒否官网首页",
		Body:      "地点为上海市静安区",
		Notes:     "界面截图",
		SpaceName: "官网",
		Tags:      []Tag{{Name: "截图"}},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := lib.InsertAsset(Asset{
		Kind:  KindPrompt,
		Title: "Icon background prompt",
		Body:  "saifo icon background, keep the original wording",
		Tags:  []Tag{{Name: "prompt"}},
	}); err != nil {
		t.Fatal(err)
	}

	zh, err := lib.Search("晒否")
	if err != nil {
		t.Fatal(err)
	}
	if len(zh) != 1 || zh[0].Title != "晒否官网首页" {
		t.Fatalf("Chinese LIKE search = %#v", zh)
	}

	short, err := lib.Search("静安")
	if err != nil {
		t.Fatal(err)
	}
	if len(short) != 1 {
		t.Fatalf("Chinese substring search = %#v", short)
	}

	en, err := lib.Search("saifo")
	if err != nil {
		t.Fatal(err)
	}
	if len(en) != 1 || en[0].Title != "Icon background prompt" {
		t.Fatalf("FTS English search = %#v", en)
	}

	tag, err := lib.Search("截图")
	if err != nil {
		t.Fatal(err)
	}
	if len(tag) != 1 {
		t.Fatalf("tag search = %#v", tag)
	}
}
