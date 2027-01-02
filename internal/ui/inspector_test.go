package ui

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	myui "github.com/egoist/mygo/ui"

	"github.com/Yukiniro/pinbox/internal/library"
)

func TestClickCardOpensAndSwitchesInspector(t *testing.T) {
	root, ids := seedInspectorLibrary(t)
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1280, 900)
	t.Cleanup(tt.Close)

	if InspectorOf(sess).Open.Peek() {
		t.Fatal("inspector should start closed")
	}
	if err := tt.Click("card:界面截图"); err != nil {
		t.Fatal(err)
	}
	if !InspectorOf(sess).Open.Peek() || sess.SelectedID.Peek() != ids.image {
		t.Fatalf("open state id=%q open=%v texts=%q", sess.SelectedID.Peek(), InspectorOf(sess).Open.Peek(), tt.Texts())
	}
	if !tt.HasText("关闭检视器") || !tt.HasText("界面截图") || !tt.HasText("files/") {
		t.Fatalf("inspector missing image details, texts=%q", tt.Texts())
	}
	if tt.HasExactText("空间") || tt.HasExactText("未分空间") || tt.HasExactText("集合") {
		t.Fatalf("inspector still shows collection labels, texts=%q", tt.Texts())
	}
	if !tt.HasExactText("标签") {
		t.Fatalf("inspector tags missing, texts=%q", tt.Texts())
	}

	if err := tt.Click("card:图标背景修改提示词"); err != nil {
		t.Fatal(err)
	}
	if sess.SelectedID.Peek() != ids.prompt {
		t.Fatalf("inspector did not switch, id=%q texts=%q", sess.SelectedID.Peek(), tt.Texts())
	}
	if !tt.HasText("填写变量") || !tt.HasText("产品名") {
		t.Fatalf("prompt inspector missing, texts=%q", tt.Texts())
	}
}

func TestInspectorImagePreviewColorsAndCopyHex(t *testing.T) {
	root, ids := seedInspectorLibrary(t)
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1280, 900)
	t.Cleanup(tt.Close)

	if err := tt.Click("card:界面截图"); err != nil {
		t.Fatal(err)
	}
	settleMotion(tt)
	if _, ok := tt.Find("inspector-preview"); !ok {
		t.Fatal("missing high-res preview slot")
	}
	if _, ok := tt.Find("inspector-image"); !ok {
		t.Fatalf("missing image preview, texts=%q", tt.Texts())
	}
	asset, err := sess.Library().GetAsset(ids.image)
	if err != nil {
		t.Fatal(err)
	}
	if asset.Width < 320 || asset.Height < 180 {
		t.Fatalf("preview source is not high-res: %dx%d", asset.Width, asset.Height)
	}
	if len(asset.DominantColors) == 0 {
		t.Fatal("image inspector did not persist dominant colors")
	}
	hex := asset.DominantColors[0]
	if !tt.HasText(hex) {
		t.Fatalf("palette missing %s, texts=%q", hex, tt.Texts())
	}
	if err := tt.Click("swatch:" + hex); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != hex {
		t.Fatalf("clipboard = %q, want %s", got, hex)
	}
	if !tt.HasText("已复制 " + hex) {
		t.Fatalf("missing copy feedback, texts=%q", tt.Texts())
	}

	matched, err := sess.Library().FilterAssets(library.Filter{Color: hex})
	if err != nil {
		t.Fatal(err)
	}
	if len(matched) == 0 {
		t.Fatalf("extracted color %s does not work with sidebar filter", hex)
	}
}

func TestInspectorVideoPlaybackErrorAndRelease(t *testing.T) {
	root, ids := seedInspectorLibrary(t)
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1280, 900)
	t.Cleanup(tt.Close)

	if err := tt.Click("card:中文宣传片"); err != nil {
		t.Fatal(err)
	}
	settleMotion(tt)
	if _, ok := tt.Find("inspector-video"); !ok {
		t.Fatalf("missing video widget, texts=%q", tt.Texts())
	}
	if ids.playable {
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			tt.Advance(50 * time.Millisecond)
			if sess.InspectorVideoErr.Peek() != "" {
				break
			}
			if p := sess.videoPlayer; p != nil && (p.Ready() || p.Err() != nil) {
				break
			}
		}
		if sess.InspectorVideoErr.Peek() != "" {
			t.Fatalf("playable clip showed error %q texts=%q", sess.InspectorVideoErr.Peek(), tt.Texts())
		}
		if !sess.inspectorVideoActive() {
			t.Fatal("playable clip did not keep a video player")
		}
		asset, err := sess.Library().GetAsset(ids.video)
		if err != nil {
			t.Fatal(err)
		}
		if asset.Width == 0 || asset.DurationMS == 0 {
			t.Fatalf("video metadata missing: %+v", asset)
		}
		if !tt.HasText(library.FormatDimensions(asset.Width, asset.Height)) {
			t.Fatalf("missing video dimensions, texts=%q", tt.Texts())
		}
	}

	if err := tt.Click("card:损坏片段"); err != nil {
		t.Fatal(err)
	}
	settleMotion(tt)
	if sess.inspectorVideoActive() {
		t.Fatal("switching assets left the previous player open")
	}
	if !tt.HasText("无法播放这段视频。") {
		t.Fatalf("missing Chinese playback error, texts=%q", tt.Texts())
	}

	if err := tt.Click("关闭检视器"); err != nil {
		t.Fatal(err)
	}
	if sess.inspectorVideoActive() || InspectorOf(sess).Open.Peek() {
		t.Fatal("closing inspector did not release playback")
	}
}

func TestInspectorTagsNotesPersistAcrossReopen(t *testing.T) {
	root, ids := seedInspectorLibrary(t)
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1280, 900)
	t.Cleanup(tt.Close)

	if err := tt.Click("card:界面截图"); err != nil {
		t.Fatal(err)
	}
	settleMotion(tt)
	typeInto(t, tt, "新标签", "验收")
	if err := tt.Click("添加标签"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("去掉 旧标签"); err != nil {
		t.Fatal(err)
	}
	typeInto(t, tt, "检视备注", "右侧改过的备注")
	if err := tt.Click("保存备注"); err != nil {
		t.Fatal(err)
	}

	if err := tt.Click("关闭检视器"); err != nil {
		t.Fatal(err)
	}
	settleMotion(tt)
	if err := tt.Click("card:界面截图"); err != nil {
		t.Fatal(err)
	}
	settleMotion(tt)
	if !tt.HasText("验收") || tt.HasText("去掉 旧标签") || !tt.HasText("右侧改过的备注") {
		t.Fatalf("reopened inspector lost edits, texts=%q", tt.Texts())
	}

	got, err := sess.Library().GetAsset(ids.image)
	if err != nil {
		t.Fatal(err)
	}
	if got.Notes != "右侧改过的备注" {
		t.Fatalf("notes = %q", got.Notes)
	}
	if libraryHasTag(got, "旧标签") || !libraryHasTag(got, "验收") {
		t.Fatalf("tags = %#v", got.Tags)
	}
	found, err := sess.Library().Search("右侧改过的备注")
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 {
		t.Fatalf("notes search = %#v", found)
	}
	found, err = sess.Library().Search("验收")
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 {
		t.Fatalf("tag search = %#v", found)
	}
}

func TestInspectorPromptFillAndCopy(t *testing.T) {
	root, _ := seedInspectorLibrary(t)
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1280, 900)
	t.Cleanup(tt.Close)

	if err := tt.Click("card:图标背景修改提示词"); err != nil {
		t.Fatal(err)
	}
	settleMotion(tt)
	typeInto(t, tt, "检视变量产品名", "晒否")
	typeInto(t, tt, "检视变量颜色", "暮光")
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

	tt.SetClipboard("")
	sess.CopyActivePrompt()
	got := tt.Clipboard()
	if got == "" {
		got = sess.lastCopied
	}
	if got != "把 晒否 的背景改成 暮光。" {
		t.Fatalf("CopyActivePrompt = %q", got)
	}
}

func TestCloseInspectorPreservesFiltersAndSearch(t *testing.T) {
	root, _ := seedInspectorLibrary(t)
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1280, 900)
	t.Cleanup(tt.Close)

	if err := tt.Click("图片"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Focus("搜索资产"); err != nil {
		t.Fatal(err)
	}
	tt.Type("界面")
	if sess.Kind.Peek() != string(library.KindImage) || sess.Query.Peek() != "界面" {
		t.Fatalf("filter state kind=%q query=%q", sess.Kind.Peek(), sess.Query.Peek())
	}
	if err := tt.Click("card:界面截图"); err != nil {
		t.Fatal(err)
	}
	settleMotion(tt)
	if err := tt.Click("关闭检视器"); err != nil {
		t.Fatal(err)
	}
	if sess.Kind.Peek() != string(library.KindImage) || sess.Query.Peek() != "界面" {
		t.Fatalf("close cleared filters kind=%q query=%q", sess.Kind.Peek(), sess.Query.Peek())
	}
	if !tt.HasText("界面截图") || tt.HasText("中文宣传片") {
		t.Fatalf("waterfall lost filtered subset, texts=%q", tt.Texts())
	}
	if InspectorOf(sess).Open.Peek() {
		t.Fatal("inspector stayed open")
	}
}

func TestInspectorLightAndDarkThemes(t *testing.T) {
	root, _ := seedInspectorLibrary(t)
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}

	light := myui.NewTester(View(sess), 1280, 900)
	t.Cleanup(light.Close)
	if err := light.Click("card:界面截图"); err != nil {
		t.Fatal(err)
	}
	settleMotion(light)
	if !light.HasText("关闭检视器") || !light.HasText("主色") || light.Image() == nil {
		t.Fatalf("light inspector missing, texts=%q", light.Texts())
	}

	darkSess, _ := newTestSession(t, nil)
	if err := darkSess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	dark := myui.NewTester(View(darkSess), 1280, 900)
	t.Cleanup(dark.Close)
	dark.SetDark(true)
	if err := dark.Click("card:图标背景修改提示词"); err != nil {
		t.Fatal(err)
	}
	settleMotion(dark)
	if !dark.HasText("填写变量") || !dark.HasText("关闭检视器") || dark.Image() == nil {
		t.Fatalf("dark inspector missing, texts=%q", dark.Texts())
	}
}

func TestInspectorScreenshots(t *testing.T) {
	dir := os.Getenv("PINBOX_SCREENSHOT_DIR")
	if dir == "" {
		dir = t.TempDir()
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	root, _ := seedInspectorLibrary(t)

	saveInspectorShot(t, root, "card:界面截图", filepath.Join(dir, "inspector-image-light.png"), false)
	saveInspectorShot(t, root, "card:界面截图", filepath.Join(dir, "inspector-image-dark.png"), true)
	saveInspectorShot(t, root, "card:图标背景修改提示词", filepath.Join(dir, "inspector-prompt-light.png"), false)
	saveInspectorShot(t, root, "card:图标背景修改提示词", filepath.Join(dir, "inspector-prompt-dark.png"), true)
}

type inspectorSeed struct {
	image, video, prompt string
	playable             bool
}

func seedInspectorLibrary(t *testing.T) (string, inspectorSeed) {
	t.Helper()
	root := filepath.Join(t.TempDir(), "检视库")
	lib, err := library.Create(root)
	if err != nil {
		t.Fatal(err)
	}
	imgPath := filepath.Join(root, "files", "shot.png")
	writeInspectorPNG(t, imgPath, 640, 360)
	imageAsset, err := lib.ImportFile(imgPath, library.ImportOptions{
		Kind:      library.KindImage,
		Title:     "界面截图",
		SpaceName: "官网",
		Tags:      []library.Tag{{Name: "旧标签"}},
	})
	if err != nil {
		_ = lib.Close()
		t.Fatal(err)
	}
	if _, err := lib.UpdateNotes(imageAsset.ID, "原来的备注"); err != nil {
		_ = lib.Close()
		t.Fatal(err)
	}

	var videoAsset library.Asset
	playable := false
	if mp4, err := writeInspectorMP4(t); err == nil {
		videoAsset, err = lib.ImportFile(mp4, library.ImportOptions{Title: "中文宣传片", SpaceName: "官网"})
		if err != nil {
			_ = lib.Close()
			t.Fatal(err)
		}
		playable = videoAsset.Width > 0
	} else {
		videoAsset, err = lib.InsertAsset(library.Asset{
			Kind:    library.KindVideo,
			Title:   "中文宣传片",
			RelPath: "files/promo.mp4",
		})
		if err != nil {
			_ = lib.Close()
			t.Fatal(err)
		}
		_ = os.WriteFile(filepath.Join(root, "files", "promo.mp4"), []byte("fake-mp4"), 0o644)
	}

	broken := filepath.Join(t.TempDir(), "broken.mp4")
	if err := os.WriteFile(broken, []byte("fake-mp4"), 0o644); err != nil {
		_ = lib.Close()
		t.Fatal(err)
	}
	if _, err := lib.ImportFile(broken, library.ImportOptions{Title: "损坏片段"}); err != nil {
		_ = lib.Close()
		t.Fatal(err)
	}

	prompt, err := lib.CreatePrompt(library.PromptDraft{
		Title: "图标背景修改提示词",
		Body:  "把 {{产品名}} 的背景改成 {{颜色}}。",
	})
	if err != nil {
		_ = lib.Close()
		t.Fatal(err)
	}
	if err := lib.Close(); err != nil {
		t.Fatal(err)
	}
	return root, inspectorSeed{image: imageAsset.ID, video: videoAsset.ID, prompt: prompt.ID, playable: playable}
}

func writeInspectorPNG(t *testing.T, path string, w, h int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if x < w*2/3 {
				img.Set(x, y, color.RGBA{R: 0x22, G: 0x44, B: 0xAA, A: 255})
			} else {
				img.Set(x, y, color.RGBA{R: 0xEE, G: 0xCC, B: 0x33, A: 255})
			}
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func writeInspectorMP4(t *testing.T) (string, error) {
	t.Helper()
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return "", err
	}
	path := filepath.Join(t.TempDir(), "promo.mp4")
	cmd := exec.Command("ffmpeg", "-y", "-f", "lavfi", "-i", "color=c=0x2244AA:s=320x180:d=1",
		"-c:v", "libx264", "-pix_fmt", "yuv420p", "-t", "1", path)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Logf("ffmpeg: %v\n%s", err, out)
		return "", err
	}
	return path, nil
}

func saveInspectorShot(t *testing.T, root, card, path string, dark bool) {
	t.Helper()
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1280, 900)
	defer tt.Close()
	if dark {
		tt.SetDark(true)
	}
	if err := tt.Click(card); err != nil {
		t.Fatal(err)
	}
	settleMotion(tt)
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

func libraryHasTag(a library.Asset, name string) bool {
	for _, tag := range a.Tags {
		if tag.Name == name {
			return true
		}
	}
	return false
}
