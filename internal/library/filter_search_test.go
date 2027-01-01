package library

import (
	"path/filepath"
	"testing"
)

func TestFilterIntersectionAndClearScope(t *testing.T) {
	lib := seedFilterLibrary(t)

	videos, err := lib.FilterAssets(Filter{Kinds: []Kind{KindVideo}})
	if err != nil {
		t.Fatal(err)
	}
	if len(videos) != 1 || videos[0].Title != "中文宣传片" {
		t.Fatalf("video filter = %#v", titles(videos))
	}

	narrow, err := lib.FilterAssets(Filter{
		Kinds: []Kind{KindVideo},
		Space: "官网",
		Tags:  []string{"宣传"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(narrow) != 1 || narrow[0].Kind != KindVideo || narrow[0].SpaceName != "官网" {
		t.Fatalf("video+space+tag = %#v", titles(narrow))
	}

	color, err := lib.FilterAssets(Filter{Color: "#112233"})
	if err != nil {
		t.Fatal(err)
	}
	if len(color) != 2 {
		t.Fatalf("color filter = %#v", titles(color))
	}

	all, err := lib.FilterAssets(Filter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 4 {
		t.Fatalf("cleared filter = %d, want 4", len(all))
	}
}

func TestFilterSearchChineseAndEnglish(t *testing.T) {
	lib := seedFilterLibrary(t)

	zh, err := lib.FilterAssets(Filter{Query: "晒否"})
	if err != nil {
		t.Fatal(err)
	}
	if len(zh) != 1 || zh[0].Title != "晒否官网首页" {
		t.Fatalf("Chinese search = %#v", titles(zh))
	}

	en, err := lib.FilterAssets(Filter{Query: "saifo"})
	if err != nil {
		t.Fatal(err)
	}
	if len(en) != 3 {
		t.Fatalf("English search = %#v", titles(en))
	}
	foundPrompt := false
	for _, a := range en {
		if a.Title == "Icon background prompt" {
			foundPrompt = true
		}
	}
	if !foundPrompt {
		t.Fatalf("English search missed prompt body: %#v", titles(en))
	}

	combo, err := lib.FilterAssets(Filter{Query: "晒否", Kinds: []Kind{KindImage}, Space: "官网"})
	if err != nil {
		t.Fatal(err)
	}
	if len(combo) != 1 {
		t.Fatalf("search+filter = %#v", titles(combo))
	}

	none, err := lib.FilterAssets(Filter{Query: "没有这个词xyz"})
	if err != nil {
		t.Fatal(err)
	}
	if len(none) != 0 {
		t.Fatalf("no-match search = %#v", titles(none))
	}
}

func TestFacetCountsFollowOtherFilters(t *testing.T) {
	lib := seedFilterLibrary(t)

	all, err := lib.FacetCounts(Filter{})
	if err != nil {
		t.Fatal(err)
	}
	if all.Total != 4 {
		t.Fatalf("total = %d", all.Total)
	}
	if got := facetCount(all.Kinds, "视频"); got != 1 {
		t.Fatalf("video count = %d", got)
	}
	if got := facetCount(all.Kinds, "全部"); got != 4 {
		t.Fatalf("all count = %d", got)
	}

	scoped, err := lib.FacetCounts(Filter{Kinds: []Kind{KindVideo}})
	if err != nil {
		t.Fatal(err)
	}
	if scoped.Total != 1 {
		t.Fatalf("video scope total = %d", scoped.Total)
	}
	if got := facetCount(scoped.Kinds, "图片"); got != 1 {
		t.Fatalf("image count in video scope should ignore kind, got %d", got)
	}
	if got := facetCount(scoped.Spaces, "官网"); got != 1 {
		t.Fatalf("官网 count under video = %d", got)
	}
	if got := facetCount(scoped.Tags, "截图"); got != 0 {
		t.Fatalf("截图 count under video = %d", got)
	}
}

func seedFilterLibrary(t *testing.T) *Library {
	t.Helper()
	lib, err := Create(filepath.Join(t.TempDir(), "filter-lib"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lib.Close() })

	assets := []Asset{
		{
			Kind: KindImage, Title: "晒否官网首页", Body: "地点为上海市静安区",
			SpaceName: "官网", Tags: []Tag{{Name: "截图"}}, DominantColors: []string{"#112233"},
		},
		{
			Kind: KindVideo, Title: "中文宣传片", Body: "Saifo promo",
			SpaceName: "官网", Tags: []Tag{{Name: "宣传"}}, DominantColors: []string{"#445566"},
		},
		{
			Kind: KindPrompt, Title: "Icon background prompt",
			Body: "saifo icon background, keep the original wording",
			Tags: []Tag{{Name: "prompt"}}, DominantColors: []string{"#112233"},
		},
		{
			Kind: KindDesign, Title: "Saifo App 图标", SpaceName: "品牌",
			Tags: []Tag{{Name: "图标"}}, DominantColors: []string{"#AABBCC"},
		},
	}
	for _, a := range assets {
		if _, err := lib.InsertAsset(a); err != nil {
			t.Fatal(err)
		}
	}
	return lib
}

func titles(assets []Asset) []string {
	out := make([]string, len(assets))
	for i, a := range assets {
		out[i] = a.Title
	}
	return out
}

func facetCount(rows []FacetCount, label string) int {
	for _, row := range rows {
		if row.Label == label || row.Value == label {
			return row.Count
		}
	}
	return -1
}
