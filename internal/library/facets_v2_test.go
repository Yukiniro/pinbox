package library

import (
	"path/filepath"
	"testing"
)

func TestFacetCountsKeepZeroRowsForSidebarHiding(t *testing.T) {
	lib := seedNavFacetLibrary(t)

	scoped, err := lib.FacetCounts(Filter{Space: "官网"})
	if err != nil {
		t.Fatal(err)
	}
	if scoped.Total != 2 {
		t.Fatalf("space 官网 total = %d", scoped.Total)
	}
	if got := facetCount(scoped.Kinds, "文本"); got != 0 {
		t.Fatalf("text count under 官网 = %d, want 0 so the sidebar can hide it", got)
	}
	if got := facetCount(scoped.Tags, "分镜"); got != 0 {
		t.Fatalf("分镜 count under 官网 = %d, want 0 so the sidebar can hide it", got)
	}
	if got := facetCount(scoped.Kinds, "图片"); got != 1 {
		t.Fatalf("image count under 官网 = %d", got)
	}
	if got := facetCount(scoped.Spaces, "官网"); got != 2 {
		t.Fatalf("space 官网 count = %d", got)
	}
	if got := facetCount(scoped.Tags, "官网"); got != 1 {
		t.Fatalf("tag 官网 count under space 官网 = %d", got)
	}
}

func TestFacetCountsDropTagAfterLastRemoval(t *testing.T) {
	lib := seedNavFacetLibrary(t)
	assets, err := lib.ListAssets()
	if err != nil {
		t.Fatal(err)
	}
	var text Asset
	for _, a := range assets {
		if a.Title == "分镜说明" {
			text = a
			break
		}
	}
	if text.ID == "" {
		t.Fatal("missing text asset")
	}
	if _, err := lib.RemoveTag(text.ID, "分镜"); err != nil {
		t.Fatal(err)
	}
	facets, err := lib.FacetCounts(Filter{Tags: []string{"分镜"}})
	if err != nil {
		t.Fatal(err)
	}
	if facetCount(facets.Tags, "分镜") != -1 {
		t.Fatalf("removed tag still listed: %#v", facets.Tags)
	}
}

func seedNavFacetLibrary(t *testing.T) *Library {
	t.Helper()
	lib, err := Create(filepath.Join(t.TempDir(), "nav-facets"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lib.Close() })
	assets := []Asset{
		{Kind: KindImage, Title: "晒否官网首页", SpaceName: "官网", Tags: []Tag{{Name: "截图"}, {Name: "官网"}}},
		{Kind: KindVideo, Title: "中文宣传片", SpaceName: "官网", Tags: []Tag{{Name: "宣传"}}},
		{Kind: KindDesign, Title: "Saifo App 图标", SpaceName: "品牌", Tags: []Tag{{Name: "官网"}}},
		{Kind: KindText, Title: "分镜说明", SpaceName: "界面", Tags: []Tag{{Name: "分镜"}}},
	}
	for _, a := range assets {
		if _, err := lib.InsertAsset(a); err != nil {
			t.Fatal(err)
		}
	}
	return lib
}
