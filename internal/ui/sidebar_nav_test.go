package ui

import (
	"os"
	"path/filepath"
	"testing"

	myui "github.com/egoist/mygo/ui"

	"github.com/Yukiniro/pinbox/internal/library"
)

func TestSidebarNavShowsOnlyTypesAndTags(t *testing.T) {
	root := seedNavLibrary(t)
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1200, 780)
	t.Cleanup(tt.Close)

	if !tt.HasExactText("类型") || !tt.HasExactText("标签") {
		t.Fatalf("simplified nav missing, texts=%q", tt.Texts())
	}
	for _, gone := range []string{"集合", "空间", "导入后显示空间", "导入后显示标签", "导入后显示颜色", "#112233", "#445566", "#AABBCC"} {
		if tt.HasExactText(gone) {
			t.Fatalf("sidebar still shows %q, texts=%q", gone, tt.Texts())
		}
	}
	if tt.HasExactText("颜色") {
		t.Fatalf("color section still visible, texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("space:官网"); ok {
		t.Fatalf("space collection still listed, texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("官网"); !ok {
		t.Fatalf("tag 官网 missing, texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("截图"); !ok {
		t.Fatalf("tag 截图 missing, texts=%q", tt.Texts())
	}
	if !tt.HasExactText("全部") || !tt.HasExactText("图片") || !tt.HasExactText("文本") {
		t.Fatalf("type rows missing, texts=%q", tt.Texts())
	}
	if !tt.HasExactText("Pinbox") {
		t.Fatalf("fixed Pinbox title missing, texts=%q", tt.Texts())
	}
	if tt.HasExactText("导航库") {
		t.Fatalf("sidebar still shows folder name, texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("设置"); !ok {
		t.Fatalf("settings gear missing, texts=%q", tt.Texts())
	}
}

func TestSidebarHidesUnselectedZeroCountRows(t *testing.T) {
	root := seedNavLibrary(t)
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1200, 780)
	t.Cleanup(tt.Close)

	if err := tt.Click("文本"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.Find("官网"); ok {
		t.Fatalf("zero-count tag 官网 still visible after type filter, texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("分镜"); !ok {
		t.Fatalf("available tag 分镜 missing after type filter, texts=%q", tt.Texts())
	}
	if err := tt.Click("清除筛选"); err != nil {
		t.Fatal(err)
	}

	if err := tt.Click("官网"); err != nil {
		t.Fatal(err)
	}
	if sess.Tag.Peek() != "官网" {
		t.Fatalf("tag = %q", sess.Tag.Peek())
	}
	if len(sess.Assets.Get()) != 2 {
		t.Fatalf("tag 官网 assets = %#v", sess.Assets.Get())
	}
	if _, ok := tt.Find("文本"); ok {
		t.Fatalf("zero-count type 文本 still visible, texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("视频"); ok {
		t.Fatalf("zero-count type 视频 still visible, texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("图片"); !ok || !tt.HasExactText("全部") {
		t.Fatalf("available types missing after tag filter, texts=%q", tt.Texts())
	}

	if err := tt.Click("图片"); err != nil {
		t.Fatal(err)
	}
	if len(sess.Assets.Get()) != 2 {
		t.Fatalf("tag+type = %#v", sess.Assets.Get())
	}

	if err := tt.Focus("搜索资产"); err != nil {
		t.Fatal(err)
	}
	tt.Type("没有这个词xyz")
	if _, ok := tt.Find("图片"); !ok {
		t.Fatalf("selected zero-count type should stay, texts=%q", tt.Texts())
	}
	if tt.HasExactText("全部") {
		t.Fatalf("全部 should hide when search+tag match nothing and a type is selected, texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("官网"); ok {
		t.Fatalf("zero-count tag 官网 still visible, texts=%q", tt.Texts())
	}
	if sess.Tag.Peek() != "" {
		t.Fatalf("zero-count tag filter should clear, tag=%q", sess.Tag.Peek())
	}
	if !tt.HasText("没有匹配的资产") {
		t.Fatalf("missing no-match copy, texts=%q", tt.Texts())
	}
}

func TestSidebarClickTagFiltersAndClears(t *testing.T) {
	root := seedNavLibrary(t)
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1200, 780)
	t.Cleanup(tt.Close)

	if err := tt.Click("官网"); err != nil {
		t.Fatal(err)
	}
	if sess.Tag.Peek() != "官网" {
		t.Fatalf("tag click selected tag=%q", sess.Tag.Peek())
	}
	if len(sess.Assets.Get()) != 2 {
		t.Fatalf("tag 官网 assets = %#v", sess.Assets.Get())
	}
	if tt.HasText("中文宣传片") || tt.HasText("分镜说明") {
		t.Fatalf("tag filter kept unmatched assets, texts=%q", tt.Texts())
	}

	if err := tt.Click("官网"); err != nil {
		t.Fatal(err)
	}
	if sess.Tag.Peek() != "" {
		t.Fatalf("second tag click did not clear filter, tag=%q", sess.Tag.Peek())
	}
	if len(sess.Assets.Get()) != sess.LibraryCount.Peek() {
		t.Fatalf("cleared tag assets=%d library=%d", len(sess.Assets.Get()), sess.LibraryCount.Peek())
	}
	if !tt.HasText("中文宣传片") || !tt.HasText("分镜说明") {
		t.Fatalf("cleared tag filter did not restore library, texts=%q", tt.Texts())
	}
}

func TestSidebarClearsStaleTagAfterInspectorRemoval(t *testing.T) {
	root := seedNavLibrary(t)
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1280, 900)
	t.Cleanup(tt.Close)

	if err := tt.Click("分镜"); err != nil {
		t.Fatal(err)
	}
	if sess.Tag.Peek() != "分镜" || len(sess.Assets.Get()) != 1 {
		t.Fatalf("tag filter = %q assets=%#v", sess.Tag.Peek(), sess.Assets.Get())
	}
	if err := tt.Click("card:分镜说明"); err != nil {
		t.Fatal(err)
	}
	settleMotion(tt)
	if err := tt.Click("去掉 分镜"); err != nil {
		t.Fatal(err)
	}
	if sess.Tag.Peek() != "" {
		t.Fatalf("stale tag filter still active: %q", sess.Tag.Peek())
	}
	if _, ok := tt.Find("分镜"); ok {
		t.Fatalf("removed tag still listed, texts=%q", tt.Texts())
	}
	if len(sess.Assets.Get()) != sess.LibraryCount.Peek() {
		t.Fatalf("after stale tag clear assets=%d library=%d", len(sess.Assets.Get()), sess.LibraryCount.Peek())
	}
}

func TestSidebarShowsPureMediaTypesAndOpenKinds(t *testing.T) {
	root := filepath.Join(t.TempDir(), "介质库")
	lib, err := library.Create(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, asset := range []library.Asset{
		{Kind: library.KindImage, Title: "图标"},
		{Kind: library.KindText, Title: "提示词正文", Body: "把 {{产品名}} 收好。", Tags: []library.Tag{{Name: "提示词"}}},
		{Kind: "audio", Title: "旁白"},
	} {
		if _, err := lib.InsertAsset(asset); err != nil {
			_ = lib.Close()
			t.Fatal(err)
		}
	}
	if err := lib.Close(); err != nil {
		t.Fatal(err)
	}

	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1200, 780)
	t.Cleanup(tt.Close)

	if !tt.HasExactText("全部") || !tt.HasExactText("图片") || !tt.HasExactText("文本") || !tt.HasExactText("音频") {
		t.Fatalf("pure media types missing, texts=%q", tt.Texts())
	}
	for _, gone := range []string{"设计资产", "视频"} {
		if tt.HasExactText(gone) {
			t.Fatalf("sidebar still shows non-media or zero-count type %q, texts=%q", gone, tt.Texts())
		}
	}
	if _, ok := tt.Find("提示词"); !ok {
		t.Fatalf("prompt tag missing, texts=%q", tt.Texts())
	}
	if err := tt.Click("文本"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("提示词正文") {
		t.Fatalf("text prompt asset missing after type filter, texts=%q", tt.Texts())
	}
}

func TestEmptyLibraryHidesTagsAndPlaceholders(t *testing.T) {
	root := createEmptyLibrary(t, "空导航库")
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1100, 780)
	t.Cleanup(tt.Close)

	if sess.LibraryCount.Peek() != 0 {
		t.Fatalf("empty library count = %d", sess.LibraryCount.Peek())
	}
	if tt.HasExactText("集合") || tt.HasExactText("标签") || tt.HasExactText("空间") {
		t.Fatalf("empty library still shows extra nav, texts=%q", tt.Texts())
	}
	for _, fake := range []string{"导入后显示空间", "导入后显示标签", "导入后显示颜色", "日落", "森林"} {
		if tt.HasText(fake) {
			t.Fatalf("empty library showed %q, texts=%q", fake, tt.Texts())
		}
	}
	if !tt.HasExactText("类型") || !tt.HasExactText("全部") {
		t.Fatalf("empty library should keep 类型 and 全部, texts=%q", tt.Texts())
	}
}

func TestLibraryWithoutTagsHidesTagHeading(t *testing.T) {
	root := seedLibrary(t, "无标签库", "只有类型的资产")
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1100, 780)
	t.Cleanup(tt.Close)

	if !tt.HasExactText("类型") {
		t.Fatalf("type heading missing, texts=%q", tt.Texts())
	}
	if tt.HasExactText("标签") || tt.HasExactText("集合") || tt.HasExactText("空间") {
		t.Fatalf("untagged library still shows extra nav, texts=%q", tt.Texts())
	}
}

func TestSwitchLibraryClearsNavFilters(t *testing.T) {
	first := seedNavLibrary(t)
	second := seedLibrary(t, "另一库", "另一条资产")
	sess, picker := newTestSession(t, []string{second})
	if err := sess.OpenAt(first); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1200, 780)
	t.Cleanup(tt.Close)

	if err := tt.Click("图片"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("官网"); err != nil {
		t.Fatal(err)
	}
	if !sess.HasFilter.Peek() {
		t.Fatal("expected active filters before switch")
	}
	sess.OpenFromPicker()
	tt.Frame()
	if picker.Paths != nil && len(picker.Paths) != 0 {
		t.Fatalf("picker leftover = %v", picker.Paths)
	}
	if sess.HasFilter.Peek() || sess.Kind.Peek() != "" || sess.Tag.Peek() != "" || sess.Query.Peek() != "" {
		t.Fatalf("filters survived library switch: kind=%q tag=%q query=%q", sess.Kind.Peek(), sess.Tag.Peek(), sess.Query.Peek())
	}
	if !tt.HasText("另一条资产") {
		t.Fatalf("switched library assets missing, texts=%q", tt.Texts())
	}
}

func TestOpenLibraryKeepsTagsOnlySidebar(t *testing.T) {
	root := seedNavLibrary(t)
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1200, 780)
	t.Cleanup(tt.Close)

	if !tt.HasExactText("类型") || !tt.HasExactText("标签") {
		t.Fatalf("library nav missing, texts=%q", tt.Texts())
	}
	if tt.HasExactText("集合") || tt.HasExactText("空间") || tt.HasExactText("颜色") {
		t.Fatalf("library still shows collection chrome, texts=%q", tt.Texts())
	}

	if err := tt.Click("card:晒否官网首页"); err != nil {
		t.Fatal(err)
	}
	settleMotion(tt)
	if tt.HasExactText("空间") || tt.HasExactText("未分空间") || tt.HasExactText("集合") {
		t.Fatalf("inspector still shows space labels, texts=%q", tt.Texts())
	}
	if !tt.HasExactText("标签") {
		t.Fatalf("inspector tags missing, texts=%q", tt.Texts())
	}
}

func TestSidebarNavScreenshots(t *testing.T) {
	dir := os.Getenv("PINBOX_SCREENSHOT_DIR")
	if dir == "" {
		dir = t.TempDir()
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	root := seedNavLibrary(t)
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	saveShotSize(t, View(sess), filepath.Join(dir, "sidebar-nav-light.png"), false, 1200, 780)
	saveShotSize(t, View(sess), filepath.Join(dir, "sidebar-nav-dark.png"), true, 1200, 780)

	filtered, _ := newTestSession(t, nil)
	if err := filtered.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	filtered.SelectTag("官网")
	saveShotSize(t, View(filtered), filepath.Join(dir, "sidebar-nav-filtered-light.png"), false, 1200, 780)
}

func seedNavLibrary(t *testing.T) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "导航库")
	lib, err := library.Create(root)
	if err != nil {
		t.Fatal(err)
	}
	assets := []library.Asset{
		{Kind: library.KindImage, Title: "晒否官网首页", Body: "晒否界面截图", Tags: []library.Tag{{Name: "截图"}, {Name: "官网"}}, DominantColors: []string{"#112233"}},
		{Kind: library.KindVideo, Title: "中文宣传片", Body: "宣传片说明", Tags: []library.Tag{{Name: "宣传"}}, DominantColors: []string{"#445566"}},
		{Kind: library.KindText, Title: "Icon background prompt", Body: "saifo icon background", Tags: []library.Tag{{Name: "prompt"}}, DominantColors: []string{"#112233"}},
		{Kind: library.KindImage, Title: "Saifo App 图标", Tags: []library.Tag{{Name: "图标"}, {Name: "官网"}}, DominantColors: []string{"#AABBCC"}},
		{Kind: library.KindText, Title: "分镜说明", Body: "一段分镜文字", Tags: []library.Tag{{Name: "分镜"}}},
	}
	for _, a := range assets {
		if _, err := lib.InsertAsset(a); err != nil {
			_ = lib.Close()
			t.Fatal(err)
		}
	}
	if err := lib.Close(); err != nil {
		t.Fatal(err)
	}
	return root
}
