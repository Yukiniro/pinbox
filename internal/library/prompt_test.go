package library

import (
	"strings"
	"testing"
)

func TestParseVariablesAndKeepVerbatimPrompt(t *testing.T) {
	body := "把 {{产品名}} 做成 {{语气}} 的图标，再强调 {{产品名}}。"
	vars := ParseVariables(body)
	if len(vars) != 2 || vars[0] != "产品名" || vars[1] != "语气" {
		t.Fatalf("vars = %#v", vars)
	}

	verbatim := "Keep the original Saifo icon background, no placeholders."
	if got := ParseVariables(verbatim); len(got) != 0 {
		t.Fatalf("verbatim vars = %#v", got)
	}
	if RenderPrompt(verbatim, map[string]string{"产品名": "晒否"}) != verbatim {
		t.Fatal("verbatim prompt was rewritten")
	}
}

func TestPromptCopyRenderedAndRaw(t *testing.T) {
	p := AsPrompt(Asset{
		Kind: KindPrompt,
		Body: "为 {{产品名}} 写一句 {{语气}} 介绍。",
	})
	values := map[string]string{"产品名": "晒否", "语气": "冷静"}
	rendered := PromptCopyText(p, values, false)
	if rendered != "为 晒否 写一句 冷静 介绍。" {
		t.Fatalf("rendered = %q", rendered)
	}
	raw := PromptCopyText(p, values, true)
	if raw != p.Body || !strings.Contains(raw, "{{产品名}}") || !strings.Contains(raw, "{{语气}}") {
		t.Fatalf("raw = %q", raw)
	}

	plain := AsPrompt(Asset{Kind: KindPrompt, Body: "原文提示词，没有变量。"})
	if PromptCopyText(plain, nil, false) != plain.Body {
		t.Fatal("plain prompt should copy full text")
	}
}

func TestCreateEditAndReopenPrompt(t *testing.T) {
	lib := newImportLib(t)
	created, err := lib.CreatePrompt(PromptDraft{
		Title:     "图标背景修改提示词",
		Body:      "把 {{产品名}} 的背景改成 {{颜色}}。",
		SpaceName: "品牌",
		Tags:      []Tag{{Name: "prompt"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := lib.GetPrompt(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Variables) != 2 {
		t.Fatalf("created vars = %#v", got.Variables)
	}

	updated, err := lib.UpdatePrompt(created.ID, PromptDraft{
		Title:     "图标背景修改提示词",
		Body:      "把 {{产品名}} 的背景改成 {{颜色}}，并保留原来的圆角。",
		SpaceName: "品牌",
		Tags:      []Tag{{Name: "prompt"}, {Name: "图标"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	reopened, err := lib.GetPrompt(updated.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reopened.Title != "图标背景修改提示词" {
		t.Fatalf("title = %q", reopened.Title)
	}
	if !strings.Contains(reopened.Body, "保留原来的圆角") {
		t.Fatalf("body = %q", reopened.Body)
	}
	if len(reopened.Variables) != 2 || len(reopened.Tags) != 2 {
		t.Fatalf("reopened = %+v", reopened)
	}

	found, err := lib.Search("圆角")
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 || found[0].ID != created.ID {
		t.Fatalf("FTS after edit = %#v", found)
	}
}

func TestCreatePromptRejectsEmpty(t *testing.T) {
	lib := newImportLib(t)
	if _, err := lib.CreatePrompt(PromptDraft{Title: "", Body: "x"}); err == nil {
		t.Fatal("empty title should fail")
	}
	if _, err := lib.CreatePrompt(PromptDraft{Title: "t", Body: "  "}); err == nil {
		t.Fatal("empty body should fail")
	}
	n, _ := lib.Count()
	if n != 0 {
		t.Fatalf("count = %d", n)
	}
}
