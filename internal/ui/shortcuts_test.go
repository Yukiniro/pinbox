package ui

import (
	"path/filepath"
	"testing"

	myui "github.com/egoist/mygo/ui"

	"github.com/Yukiniro/pinbox/internal/library"
)

func TestCmdFFocusesSearchBar(t *testing.T) {
	root := seedLibrary(t, "快捷键库", "Saifo App 图标")
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1200, 780)
	t.Cleanup(tt.Close)

	if tt.Focused("搜索资产") {
		t.Fatal("search started focused")
	}
	tt.Key(myui.Cmd, myui.KeyF)
	if !tt.Focused("搜索资产") {
		t.Fatal("Cmd/Ctrl+F did not focus the search bar")
	}
	tt.Type("图标")
	if sess.Query.Peek() != "图标" {
		t.Fatalf("typed query = %q", sess.Query.Peek())
	}
}

func TestCopyShortcutCopiesActivePromptWithoutHijackingInput(t *testing.T) {
	root := seedPromptLibrary(t)
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	prompts, err := sess.Library().ListPrompts()
	if err != nil {
		t.Fatal(err)
	}
	if len(prompts) != 2 {
		t.Fatalf("prompts = %d", len(prompts))
	}

	tt := myui.NewTester(View(sess), 1200, 780)
	t.Cleanup(tt.Close)

	var withVars, verbatim library.Prompt
	for _, p := range prompts {
		if len(p.Variables) > 0 {
			withVars = p
		} else {
			verbatim = p
		}
	}

	if err := tt.Click("card:" + withVars.Title); err != nil {
		t.Fatal(err)
	}
	settleMotion(tt)
	if !InspectorOf(sess).Open.Peek() || sess.InspectorAsset.Peek().ID != withVars.ID {
		t.Fatalf("inspector did not open the prompt card, id=%q open=%v", sess.SelectedID.Peek(), InspectorOf(sess).Open.Peek())
	}
	typeInto(t, tt, "检视变量产品名", "晒否")
	typeInto(t, tt, "检视变量颜色", "暮光")
	if !tt.Focused("检视变量颜色") {
		t.Fatal("inspector variable field did not keep typing focus")
	}

	tt.SetClipboard("")
	tt.Key(myui.Cmd|myui.Shift, myui.KeyC)
	if got := tt.Clipboard(); got != "" {
		t.Fatalf("copy shortcut stole inspector typing focus, clipboard = %q", got)
	}

	if err := tt.Click("全部"); err != nil {
		t.Fatal(err)
	}
	if tt.Focused("检视变量颜色") || tt.Focused("检视变量产品名") {
		t.Fatal("clicking the sidebar left typing focus in the inspector")
	}
	tt.Key(myui.Cmd|myui.Shift, myui.KeyC)
	if got := tt.Clipboard(); got != "把 晒否 的背景改成 暮光。" {
		t.Fatalf("rendered shortcut copy = %q lastCopied=%q", got, sess.lastCopied)
	}
	if sess.lastCopied != "把 晒否 的背景改成 暮光。" {
		t.Fatalf("CopyActivePrompt lastCopied = %q", sess.lastCopied)
	}

	if err := tt.Click("card:" + verbatim.Title); err != nil {
		t.Fatal(err)
	}
	settleMotion(tt)
	tt.Key(myui.Cmd|myui.Shift, myui.KeyC)
	if got := tt.Clipboard(); got != verbatim.Body {
		t.Fatalf("verbatim shortcut copy = %q", got)
	}

	if err := tt.Focus("搜索资产"); err != nil {
		t.Fatal(err)
	}
	tt.Command("selectAll")
	tt.Type("输入中的文字")
	tt.Command("selectAll")
	if !tt.Command("copy") {
		t.Fatal("standard copy in the search field was not handled")
	}
	if got := tt.Clipboard(); got != "输入中的文字" {
		t.Fatalf("Cmd/Ctrl+C clipboard = %q, want the field text", got)
	}

	before := tt.Clipboard()
	tt.Key(myui.Cmd|myui.Shift, myui.KeyC)
	if got := tt.Clipboard(); got != before {
		t.Fatalf("copy shortcut stole typing focus, clipboard = %q", got)
	}

	tt.Key(myui.Cmd, myui.KeyC)
	if got := tt.Clipboard(); got != "输入中的文字" {
		t.Fatalf("Cmd/Ctrl+C changed clipboard to %q", got)
	}
}

func TestEscapeClosesInspector(t *testing.T) {
	root := seedLibrary(t, "检视库", "Saifo App 图标")
	sess, _ := newTestSession(t, nil)
	if err := sess.OpenAt(root); err != nil {
		t.Fatal(err)
	}
	tt := myui.NewTester(View(sess), 1200, 780)
	t.Cleanup(tt.Close)

	if err := tt.Click("设计资产"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("card:Saifo App 图标"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.Find("inspector-slot"); !ok {
		t.Fatal("inspector slot missing before Esc")
	}
	if sess.SelectedID.Peek() == "" || !InspectorOf(sess).Open.Peek() {
		t.Fatal("clicking the card did not open the real inspector")
	}
	tt.Key(0, myui.KeyEscape)
	if InspectorOf(sess).Open.Peek() {
		t.Fatal("Esc did not close the inspector")
	}
	if sess.SelectedID.Peek() != "" {
		t.Fatalf("Esc left selection %q", sess.SelectedID.Peek())
	}
	if sess.InspectorAsset.Peek().ID != "" {
		t.Fatalf("Esc left inspector asset %q", sess.InspectorAsset.Peek().ID)
	}
	if _, ok := tt.Find("inspector-slot"); ok {
		t.Fatal("inspector slot still visible after Esc")
	}
	if sess.Kind.Peek() != string(library.KindDesign) {
		t.Fatalf("Esc cleared the type filter, kind=%q", sess.Kind.Peek())
	}
	if !tt.HasText("Saifo App 图标") {
		t.Fatalf("closing inspector lost the canvas, texts=%q", tt.Texts())
	}
}

func seedPromptLibrary(t *testing.T) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "提示词库")
	lib, err := library.Create(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lib.CreatePrompt(library.PromptDraft{
		Title: "图标背景修改提示词",
		Body:  "把 {{产品名}} 的背景改成 {{颜色}}。",
	}); err != nil {
		_ = lib.Close()
		t.Fatal(err)
	}
	if _, err := lib.CreatePrompt(library.PromptDraft{
		Title: "组件今日最高提示词",
		Body:  "Keep the original Saifo widget title.",
	}); err != nil {
		_ = lib.Close()
		t.Fatal(err)
	}
	if err := lib.Close(); err != nil {
		t.Fatal(err)
	}
	return root
}
