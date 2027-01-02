package ui

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	myui "github.com/egoist/mygo/ui"

	"github.com/Yukiniro/pinbox/internal/library"
)

func TestImportImageVideoTextDesignAndRejectUnsupported(t *testing.T) {
	root := createEmptyLibrary(t, "导入库")
	src := t.TempDir()
	img := writeImportFile(t, src, "官网首页.png", tinyPNGBytes(t))
	vid := writeImportFile(t, src, "宣传片.mp4", []byte("fake-mp4"))
	txt := writeImportFile(t, src, "分镜.txt", []byte("宣传片分镜原文"))
	icon := writeImportFile(t, src, "app-icon.png", tinyPNGBytes(t))
	bad := writeImportFile(t, src, "notes.pdf", []byte("%PDF"))

	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	files := &ScriptedFilePicker{Batches: [][]string{{vid}, {txt}}}
	sess.SetFilePicker(files)

	tt := myui.NewTester(View(sess), 1200, 780)
	t.Cleanup(tt.Close)

	if !tt.DropFiles(myui.Point{X: 640, Y: 400}, img) {
		t.Fatal("image drop was not accepted")
	}
	if !tt.HasText("导入文件") {
		t.Fatalf("import dialog missing after drop, texts=%q", tt.Texts())
	}
	if tt.HasExactText("空间") || tt.HasExactText("集合") {
		t.Fatalf("import dialog still shows collection fields, texts=%q", tt.Texts())
	}
	if err := tt.Click("导入到资料库"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("官网首页") {
		t.Fatalf("imported image missing, texts=%q", tt.Texts())
	}

	if err := tt.Click("导入"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("导入到资料库"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("宣传片") {
		t.Fatalf("imported video missing, texts=%q", tt.Texts())
	}

	if err := tt.Click("导入"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("导入到资料库"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("分镜") {
		t.Fatalf("imported text missing, texts=%q", tt.Texts())
	}

	if !tt.DropFiles(myui.Point{X: 640, Y: 400}, icon) {
		t.Fatal("design drop was not accepted")
	}
	if err := tt.Click("设计资产"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("导入到资料库"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("app-icon") || !tt.HasText("设计资产") {
		t.Fatalf("imported design missing, texts=%q", tt.Texts())
	}

	before, err := sess.Library().Count()
	if err != nil {
		t.Fatal(err)
	}
	if !tt.DropFiles(myui.Point{X: 640, Y: 400}, bad) {
		t.Fatal("unsupported drop was not accepted by the window")
	}
	if err := tt.Click("导入到资料库"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("没有收进来") {
		t.Fatalf("missing unsupported message, texts=%q", tt.Texts())
	}
	after, err := sess.Library().Count()
	if err != nil {
		t.Fatal(err)
	}
	if after != before {
		t.Fatalf("unsupported import changed count from %d to %d", before, after)
	}

	assets, err := sess.Library().ListAssets()
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[library.Kind]int{}
	for _, a := range assets {
		kinds[a.Kind]++
		if a.RelPath != "" && (filepath.IsAbs(a.RelPath) || !strings.HasPrefix(a.RelPath, "files/")) {
			t.Fatalf("stored path %q", a.RelPath)
		}
	}
	if kinds[library.KindImage] != 1 || kinds[library.KindVideo] != 1 || kinds[library.KindText] != 1 || kinds[library.KindDesign] != 1 {
		t.Fatalf("kinds = %#v", kinds)
	}

	if err := sess.Library().Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := library.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	n, err := reopened.Count()
	if err != nil {
		t.Fatal(err)
	}
	if n != 4 {
		t.Fatalf("reopened count = %d", n)
	}
}

func TestCreateTextSnippetWithoutFile(t *testing.T) {
	root := createEmptyLibrary(t, "文本库")
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1200, 780)
	t.Cleanup(tt.Close)

	if err := tt.Click("新建文本"); err != nil {
		t.Fatal(err)
	}
	typeInto(t, tt, "文本标题", "组件今日最高")
	typeInto(t, tt, "文本正文", "今日最高来自桌面组件。")
	typeInto(t, tt, "文本出处", "晒否组件备注")
	if err := tt.Click("保存文本"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("组件今日最高") {
		t.Fatalf("text snippet missing, texts=%q", tt.Texts())
	}
	assets, err := sess.Library().ListAssets()
	if err != nil {
		t.Fatal(err)
	}
	if len(assets) != 1 || assets[0].Kind != library.KindText || assets[0].RelPath != "" {
		t.Fatalf("snippet = %#v", assets)
	}
	if assets[0].Source != "晒否组件备注" {
		t.Fatalf("source = %q", assets[0].Source)
	}
}

func TestPromptVariablesFillCopyAndReopen(t *testing.T) {
	root := createEmptyLibrary(t, "提示词库")
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1200, 780)
	t.Cleanup(tt.Close)

	if err := tt.Click("新建提示词"); err != nil {
		t.Fatal(err)
	}
	typeInto(t, tt, "提示词标题", "图标背景修改提示词")
	typeInto(t, tt, "提示词正文", "把 {{产品名}} 的背景改成 {{颜色}}。")
	if err := tt.Click("保存提示词"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("产品名") || !tt.HasText("颜色") {
		t.Fatalf("variables missing after save, texts=%q", tt.Texts())
	}

	typeInto(t, tt, "变量产品名", "晒否")
	typeInto(t, tt, "变量颜色", "暮光")
	if err := tt.Click("复制填好的结果"); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != "把 晒否 的背景改成 暮光。" {
		t.Fatalf("rendered clipboard = %q", got)
	}
	if err := tt.Click("复制原始模板"); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != "把 {{产品名}} 的背景改成 {{颜色}}。" {
		t.Fatalf("raw clipboard = %q", got)
	}

	typeInto(t, tt, "提示词正文", "把 {{产品名}} 的背景改成 {{颜色}}，并保留圆角。")
	if err := tt.Click("保存提示词"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("关闭提示词"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("图标背景修改提示词") {
		t.Fatalf("prompt card missing, texts=%q", tt.Texts())
	}

	if err := tt.Click("打开提示词"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("图标背景修改提示词"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("并保留圆角") {
		t.Fatalf("reopened prompt missing edited body, texts=%q", tt.Texts())
	}
	if !tt.HasText("产品名") || !tt.HasText("颜色") {
		t.Fatalf("reopened variables missing, texts=%q", tt.Texts())
	}
}

func TestEditPromptKeepsExistingSpaceName(t *testing.T) {
	root := createEmptyLibrary(t, "旧空间提示词库")
	lib, err := library.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	created, err := lib.CreatePrompt(library.PromptDraft{
		Title:     "旧空间提示词",
		Body:      "保留原来的空间字段。",
		SpaceName: "品牌",
		Tags:      []library.Tag{{Name: "prompt"}},
	})
	if err != nil {
		_ = lib.Close()
		t.Fatal(err)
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

	if err := tt.Click("打开提示词"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("旧空间提示词"); err != nil {
		t.Fatal(err)
	}
	if tt.HasExactText("空间") || tt.HasText("可选空间") {
		t.Fatalf("prompt editor still shows space field, texts=%q", tt.Texts())
	}
	typeInto(t, tt, "提示词标题", "旧空间提示词改名")
	if err := tt.Click("保存提示词"); err != nil {
		t.Fatal(err)
	}
	got, err := sess.Library().GetPrompt(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "旧空间提示词改名" || got.SpaceName != "品牌" {
		t.Fatalf("edited prompt = title %q space %q", got.Title, got.SpaceName)
	}
}

func TestPromptWithoutVariablesCopiesFullText(t *testing.T) {
	root := createEmptyLibrary(t, "原文库")
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1200, 780)
	t.Cleanup(tt.Close)

	verbatim := "Keep the original Saifo icon background, no placeholders."
	if err := tt.Click("新建提示词"); err != nil {
		t.Fatal(err)
	}
	typeInto(t, tt, "提示词标题", "图标背景修改提示词")
	typeInto(t, tt, "提示词正文", verbatim)
	if err := tt.Click("保存提示词"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText("复制填好的结果") {
		t.Fatal("verbatim prompt should not ask for variables")
	}
	if err := tt.Click("复制全文"); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != verbatim {
		t.Fatalf("verbatim clipboard = %q", got)
	}
}

func TestImportPromptLightAndDarkThemes(t *testing.T) {
	root := createEmptyLibrary(t, "主题库")
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}

	light := myui.NewTester(View(sess), 1200, 780)
	t.Cleanup(light.Close)
	if err := light.Click("新建提示词"); err != nil {
		t.Fatal(err)
	}
	typeInto(t, light, "提示词标题", "浅色提示词")
	typeInto(t, light, "提示词正文", "你好 {{产品名}}")
	if !light.HasText("填写变量") {
		t.Fatalf("light theme missing variable fill, texts=%q", light.Texts())
	}

	darkSess, _ := newTestSession(t, nil)
	if err := darkSess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	darkSess.SetFilePicker(&ScriptedFilePicker{})
	dark := myui.NewTester(View(darkSess), 1200, 780)
	t.Cleanup(dark.Close)
	dark.SetDark(true)
	img := writeImportFile(t, t.TempDir(), "dark.png", tinyPNGBytes(t))
	if !dark.DropFiles(myui.Point{X: 640, Y: 400}, img) {
		t.Fatal("dark drop failed")
	}
	if !dark.HasText("导入文件") || !dark.HasText("导入到资料库") {
		t.Fatalf("dark theme missing import dialog, texts=%q", dark.Texts())
	}
}

func TestImportAndPromptScreenshots(t *testing.T) {
	dir := os.Getenv("PINBOX_SCREENSHOT_DIR")
	if dir == "" {
		dir = t.TempDir()
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	root := createEmptyLibrary(t, "截图导入库")
	img := writeImportFile(t, t.TempDir(), "shot.png", tinyPNGBytes(t))

	lightImport, _ := newTestSession(t, nil)
	if err := lightImport.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	saveImportShot(t, lightImport, img, filepath.Join(dir, "import-dialog-light.png"), false)

	lightPrompt, _ := newTestSession(t, nil)
	if err := lightPrompt.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	savePromptShot(t, lightPrompt, filepath.Join(dir, "prompt-editor-light.png"), false)

	darkImport, _ := newTestSession(t, nil)
	if err := darkImport.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	saveImportShot(t, darkImport, img, filepath.Join(dir, "import-dialog-dark.png"), true)

	darkPrompt, _ := newTestSession(t, nil)
	if err := darkPrompt.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	savePromptShot(t, darkPrompt, filepath.Join(dir, "prompt-editor-dark.png"), true)
}

func createEmptyLibrary(t *testing.T, name string) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), name)
	lib, err := library.Create(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := lib.Close(); err != nil {
		t.Fatal(err)
	}
	return root
}

func writeImportFile(t *testing.T, dir, name string, data []byte) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func tinyPNGBytes(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 20, G: 20, B: 24, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func typeInto(t *testing.T, tt *myui.Tester, label, text string) {
	t.Helper()
	if err := tt.Focus(label); err != nil {
		if clickErr := tt.Click(label); clickErr != nil {
			t.Fatalf("focus %s: %v / %v texts=%q", label, err, clickErr, tt.Texts())
		}
	}
	tt.Command("selectAll")
	tt.Type(text)
}

func saveImportShot(t *testing.T, sess *Session, img, path string, dark bool) {
	t.Helper()
	tt := myui.NewTester(View(sess), 1200, 780)
	defer tt.Close()
	if dark {
		tt.SetDark(true)
	}
	if !tt.DropFiles(myui.Point{X: 640, Y: 400}, img) {
		t.Fatal("screenshot drop failed")
	}
	settleMotion(tt)
	writeTesterPNG(t, tt, path)
}

func savePromptShot(t *testing.T, sess *Session, path string, dark bool) {
	t.Helper()
	tt := myui.NewTester(View(sess), 1200, 780)
	defer tt.Close()
	if dark {
		tt.SetDark(true)
	}
	if err := tt.Click("新建提示词"); err != nil {
		t.Fatal(err)
	}
	settleMotion(tt)
	typeInto(t, tt, "提示词标题", "图标背景修改提示词")
	typeInto(t, tt, "提示词正文", "把 {{产品名}} 的背景改成 {{颜色}}。")
	writeTesterPNG(t, tt, path)
}

func writeTesterPNG(t *testing.T, tt *myui.Tester, path string) {
	t.Helper()
	img := tt.Image()
	if img == nil {
		t.Fatal("tester image is nil")
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}
