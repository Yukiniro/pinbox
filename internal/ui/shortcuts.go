package ui

import (
	"strings"

	myui "github.com/egoist/mygo/ui"

	"github.com/Yukiniro/pinbox/internal/library"
)

func bindShortcuts(sess *Session) {
	myui.Shortcut(myui.Cmd, myui.KeyF, func() { FocusSearchBar(sess) })
	myui.Shortcut(myui.Cmd, myui.KeyComma, func() { OpenSettingsFor(sess) })
	myui.Shortcut(myui.Cmd|myui.Shift, myui.KeyC, func() { copyActivePrompt(sess) })
	myui.Shortcut(0, myui.KeyEscape, func() { closeInspectorFromShortcut(sess) })
}

func copyActivePrompt(sess *Session) {
	if sess == nil {
		return
	}
	if myui.Current().FocusTakesText() {
		return
	}
	if InspectorOf(sess).Open.Peek() {
		sess.CopyActivePrompt()
		return
	}
	if !sess.PromptOpen.Peek() {
		return
	}
	text := promptShortcutCopyText(sess)
	if text == "" {
		return
	}
	myui.Current().WriteClipboard(text)
	raw := len(library.ParseVariables(sess.CurrentPrompt().Body)) == 0 || !promptVarsFilled(sess)
	showCopyToast(copiedPromptMessage(raw, len(library.ParseVariables(sess.CurrentPrompt().Body)) > 0))
}

func promptShortcutCopyText(sess *Session) string {
	p := sess.CurrentPrompt()
	if strings.TrimSpace(p.Body) == "" {
		return ""
	}
	raw := len(p.Variables) == 0 || !promptVarsFilled(sess)
	return library.PromptCopyText(p, sess.PromptVarValues(), raw)
}

func promptVarsFilled(sess *Session) bool {
	for _, value := range sess.PromptVarValues() {
		if strings.TrimSpace(value) != "" {
			return true
		}
	}
	return false
}

func closeInspectorFromShortcut(sess *Session) {
	if sess == nil {
		return
	}
	if !InspectorOf(sess).Open.Peek() {
		return
	}
	sess.CloseInspector()
}
