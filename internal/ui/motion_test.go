package ui

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	myui "github.com/egoist/mygo/ui"

	"github.com/Yukiniro/pinbox/internal/library"
)

func TestLaunchRestoreSkipsMotion(t *testing.T) {
	root, _ := seedInspectorLibrary(t)
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1280, 900)
	t.Cleanup(tt.Close)

	if tt.Animating() {
		t.Fatal("launch restore started a transition")
	}
	if InspectorOf(sess).Open.Peek() {
		t.Fatal("inspector should start closed")
	}
	if _, ok := tt.Find("inspector-slot"); ok {
		t.Fatal("closed inspector slot showed on launch")
	}
}

func TestInspectorTransitionYieldsCanvasAndSettlesCleanly(t *testing.T) {
	root, ids := seedInspectorLibrary(t)
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1280, 900)
	t.Cleanup(tt.Close)

	closedCanvas, ok := tt.Find("waterfall")
	if !ok {
		t.Fatal("waterfall missing before inspector")
	}

	if err := tt.Click("card:界面截图"); err != nil {
		t.Fatal(err)
	}
	if !InspectorOf(sess).Open.Peek() || sess.SelectedID.Peek() != ids.image {
		t.Fatalf("open state id=%q open=%v", sess.SelectedID.Peek(), InspectorOf(sess).Open.Peek())
	}
	if !tt.Animating() {
		t.Fatal("inspector open did not start a transition")
	}

	tt.Advance(48 * time.Millisecond)
	if _, ok := tt.Find("inspector-slot"); !ok {
		t.Fatal("inspector missing mid-transition")
	}
	assertInspectorPinnedRight(t, tt, 1280)
	midCanvas, ok := tt.Find("waterfall")
	if !ok {
		t.Fatal("waterfall missing mid-transition")
	}
	if midCanvas.W >= closedCanvas.W-1 || midCanvas.W <= closedCanvas.W-DefaultInspectorWidth {
		t.Fatalf("canvas width mid-open = %.1f, closed=%.1f, want a partial yield", midCanvas.W, closedCanvas.W)
	}

	settleMotion(tt)
	openSlot, ok := tt.Find("inspector-slot")
	if !ok {
		t.Fatal("inspector slot missing after settle")
	}
	if openSlot.W < DefaultInspectorWidth-1 {
		t.Fatalf("inspector width after settle = %.1f", openSlot.W)
	}
	openCanvas, ok := tt.Find("waterfall")
	if !ok {
		t.Fatal("waterfall missing after inspector open")
	}
	if openCanvas.W >= closedCanvas.W-8 {
		t.Fatalf("canvas did not yield width: closed=%.1f open=%.1f", closedCanvas.W, openCanvas.W)
	}
	assertInspectorLayoutClean(t, tt, 1280)

	tt.Key(0, myui.KeyEscape)
	if InspectorOf(sess).Open.Peek() {
		t.Fatal("Esc did not close inspector immediately")
	}
	settleMotion(tt)
	if _, ok := tt.Find("inspector-slot"); ok {
		t.Fatal("inspector slot stayed after close settled")
	}
	restored, ok := tt.Find("waterfall")
	if !ok {
		t.Fatal("waterfall missing after inspector close")
	}
	if restored.W < closedCanvas.W-2 {
		t.Fatalf("canvas did not reclaim width: before=%.1f after=%.1f", closedCanvas.W, restored.W)
	}
}

func TestInspectorTransitionIsInterruptible(t *testing.T) {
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
	tt.Advance(40 * time.Millisecond)
	if !tt.Animating() {
		t.Fatal("expected inspector still moving")
	}
	if err := tt.Click("card:图标背景修改提示词"); err != nil {
		t.Fatal(err)
	}
	if sess.SelectedID.Peek() != ids.prompt {
		t.Fatalf("mid-transition click did not switch asset, id=%q", sess.SelectedID.Peek())
	}
	if !InspectorOf(sess).Open.Peek() {
		t.Fatal("switching assets closed the inspector")
	}

	tt.Advance(40 * time.Millisecond)
	tt.Key(0, myui.KeyEscape)
	if InspectorOf(sess).Open.Peek() || sess.SelectedID.Peek() != "" {
		t.Fatalf("Esc mid-transition left open=%v id=%q", InspectorOf(sess).Open.Peek(), sess.SelectedID.Peek())
	}
}

func TestInspectorReduceMotionSkipsSlideAndKeepsFade(t *testing.T) {
	root, _ := seedInspectorLibrary(t)
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1280, 900)
	t.Cleanup(tt.Close)
	tt.SetReduceMotion(true)

	closedCanvas, ok := tt.Find("waterfall")
	if !ok {
		t.Fatal("waterfall missing before inspector")
	}
	if err := tt.Click("card:界面截图"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	slot, ok := tt.Find("inspector-slot")
	if !ok {
		t.Fatal("inspector missing under reduce motion")
	}
	openCanvas, ok := tt.Find("waterfall")
	if !ok {
		t.Fatal("waterfall missing under reduce motion")
	}
	if openCanvas.W >= closedCanvas.W-8 {
		t.Fatalf("reduce motion did not snap canvas yield: closed=%.1f open=%.1f", closedCanvas.W, openCanvas.W)
	}

	settled := myui.NewTester(View(sess), 1280, 900)
	t.Cleanup(settled.Close)
	if err := settled.Click("card:界面截图"); err != nil {
		t.Fatal(err)
	}
	settleMotion(settled)
	rest, ok := settled.Find("inspector-slot")
	if !ok {
		t.Fatal("settled inspector missing")
	}
	if abs32(slot.X-rest.X) > 1.5 {
		t.Fatalf("reduce motion inspector x=%.1f settled=%.1f", slot.X, rest.X)
	}
	if slot.W < DefaultInspectorWidth-1 {
		t.Fatalf("reduce motion inspector width = %.1f, want full slot", slot.W)
	}
}

func TestDialogTransitionIsInterruptible(t *testing.T) {
	root := createEmptyLibrary(t, "动效对话框库")
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1200, 780)
	t.Cleanup(tt.Close)

	if err := tt.Click("新建文本"); err != nil {
		t.Fatal(err)
	}
	if !sess.TextOpen.Peek() {
		t.Fatal("text dialog did not open")
	}
	if !tt.HasText("新建文本") {
		t.Fatalf("text dialog missing, texts=%q", tt.Texts())
	}
	tt.Advance(40 * time.Millisecond)
	if err := tt.Click("取消文本"); err != nil {
		t.Fatal(err)
	}
	if sess.TextOpen.Peek() {
		t.Fatal("cancel mid-transition did not close the text dialog")
	}

	if err := tt.Click("新建提示词"); err != nil {
		t.Fatal(err)
	}
	if !sess.PromptOpen.Peek() || !tt.HasText("新建提示词") {
		t.Fatalf("prompt dialog missing, texts=%q", tt.Texts())
	}
	tt.Advance(40 * time.Millisecond)
	tt.Key(0, myui.KeyEscape)
	if sess.PromptOpen.Peek() {
		t.Fatal("Esc mid-transition did not close the prompt dialog")
	}
}

func TestCollectionsAndFilterRowsTransitionWithoutOverlap(t *testing.T) {
	root := seedNavLibrary(t)
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1200, 780)
	t.Cleanup(tt.Close)

	if _, ok := tt.Find("space:官网"); !ok {
		t.Fatalf("collections missing, texts=%q", tt.Texts())
	}
	if err := tt.Click("集合"); err != nil {
		t.Fatal(err)
	}
	if sess.CollectionsOpen.Peek() {
		t.Fatal("collections did not collapse immediately")
	}
	if _, ok := tt.Find("space:官网"); ok {
		t.Fatal("collapsed collection row still hittable")
	}
	settleMotion(tt)
	if err := tt.Click("集合"); err != nil {
		t.Fatal(err)
	}
	settleMotion(tt)
	if _, ok := tt.Find("space:官网"); !ok {
		t.Fatalf("expanded collections missing rows, texts=%q", tt.Texts())
	}

	if err := tt.Click("space:官网"); err != nil {
		t.Fatal(err)
	}
	settleMotion(tt)
	if _, ok := tt.Find("文本"); ok {
		t.Fatalf("zero-count type 文本 still visible, texts=%q", tt.Texts())
	}
	if len(sess.Assets.Get()) != 2 {
		t.Fatalf("filtered assets = %d", len(sess.Assets.Get()))
	}
	assertVisibleCards(t, tt, titlesOf(sess.Assets.Get()))
	assertCardsDoNotOverlap(t, tt, titlesOf(sess.Assets.Get()))
}

func TestMotionScreenshots(t *testing.T) {
	dir := os.Getenv("PINBOX_SCREENSHOT_DIR")
	if dir == "" {
		dir = t.TempDir()
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	root, _ := seedInspectorLibrary(t)

	saveMotionShot(t, root, filepath.Join(dir, "motion-inspector-closed-light.png"), false, false, false, 0)
	saveMotionShot(t, root, filepath.Join(dir, "motion-inspector-closed-dark.png"), true, false, false, 0)
	saveMotionShot(t, root, filepath.Join(dir, "motion-inspector-open-light.png"), false, true, false, 0)
	saveMotionShot(t, root, filepath.Join(dir, "motion-inspector-open-dark.png"), true, true, false, 0)
	saveMotionShot(t, root, filepath.Join(dir, "motion-inspector-mid-light.png"), false, true, false, 48*time.Millisecond)
	saveMotionShot(t, root, filepath.Join(dir, "motion-dialog-light.png"), false, false, true, 0)
	saveMotionShot(t, root, filepath.Join(dir, "motion-dialog-dark.png"), true, false, true, 0)
	saveMotionShot(t, root, filepath.Join(dir, "motion-dialog-mid-light.png"), false, false, true, 48*time.Millisecond)
}

func settleMotion(tt *myui.Tester) {
	if tt == nil {
		return
	}
	for i := 0; i < 48 && tt.Animating(); i++ {
		tt.Advance(32 * time.Millisecond)
	}
	tt.Frame()
}

func saveMotionShot(t *testing.T, root, path string, dark, inspector, dialog bool, mid time.Duration) {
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
	if inspector {
		if err := tt.Click("card:界面截图"); err != nil {
			t.Fatal(err)
		}
	}
	if dialog {
		if err := tt.Click("新建文本"); err != nil {
			t.Fatal(err)
		}
	}
	if mid > 0 {
		tt.Advance(mid)
	} else {
		settleMotion(tt)
	}
	if inspector && mid == 0 {
		assertInspectorLayoutClean(t, tt, 1280)
	}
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

func assertInspectorLayoutClean(t *testing.T, tt *myui.Tester, windowW float32) {
	t.Helper()
	slot, ok := tt.Find("inspector-slot")
	if !ok {
		t.Fatal("inspector slot missing")
	}
	if slot.X < 0 || slot.X+slot.W > windowW+1 {
		t.Fatalf("inspector distorted: %+v window=%.0f", slot, windowW)
	}
	canvas, ok := tt.Find("waterfall")
	if !ok {
		t.Fatal("waterfall missing")
	}
	if canvas.X+canvas.W > slot.X+1 {
		t.Fatalf("waterfall overlaps inspector: canvas=%+v inspector=%+v", canvas, slot)
	}
	assertInspectorPinnedRight(t, tt, windowW)
}

func assertInspectorPinnedRight(t *testing.T, tt *myui.Tester, windowW float32) {
	t.Helper()
	slot, ok := tt.Find("inspector-slot")
	if !ok {
		t.Fatal("inspector slot missing")
	}
	if slot.W < DefaultInspectorWidth-1 {
		t.Fatalf("inspector content width = %.1f, want %.0f so the panel does not squash", slot.W, DefaultInspectorWidth)
	}
	right := slot.X + slot.W
	if right < windowW-WorkbenchPad-1 || right > windowW-WorkbenchPad+2 {
		t.Fatalf("inspector not pinned to the right edge: slot=%+v window=%.0f", slot, windowW)
	}
	closeBtn, ok := tt.Find("关闭检视器")
	if !ok {
		t.Fatal("close inspector button missing")
	}
	if closeBtn.X+closeBtn.W > windowW-WorkbenchPad+2 {
		t.Fatalf("close button clipped on the right: %+v window=%.0f", closeBtn, windowW)
	}
}

func titlesOf(assets []library.Asset) []string {
	out := make([]string, 0, len(assets))
	for _, a := range assets {
		out = append(out, a.Title)
	}
	return out
}

func assertCardsDoNotOverlap(t *testing.T, tt *myui.Tester, titles []string) {
	t.Helper()
	type box struct {
		title      string
		x, y, w, h float32
	}
	var cards []box
	for _, title := range titles {
		r, ok := tt.Find("card:" + title)
		if !ok {
			t.Fatalf("missing card %q", title)
		}
		cards = append(cards, box{title, r.X, r.Y, r.W, r.H})
	}
	for i := 0; i < len(cards); i++ {
		for j := i + 1; j < len(cards); j++ {
			a, b := cards[i], cards[j]
			if a.x < b.x+b.w && a.x+a.w > b.x && a.y < b.y+b.h && a.y+a.h > b.y {
				t.Fatalf("cards overlap: %s %+v vs %s %+v", a.title, a, b.title, b)
			}
		}
	}
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
