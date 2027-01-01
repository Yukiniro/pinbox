package library

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// PromptDraft is the editable shape of a prompt asset.
type PromptDraft struct {
	Title     string
	Body      string
	SpaceName string
	Tags      []Tag
}

var placeholderRE = regexp.MustCompile(`\{\{\s*([^{}]+?)\s*\}\}`)

// ParseVariables returns unique {{name}} placeholders in first-seen order.
// A prompt with no placeholders is left unchanged by later copy helpers.
func ParseVariables(body string) []string {
	matches := placeholderRE.FindAllStringSubmatch(body, -1)
	if len(matches) == 0 {
		return nil
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		name := strings.TrimSpace(m[1])
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, name)
	}
	return out
}

// RenderPrompt substitutes filled {{variables}}. Missing values keep the
// original placeholder so a partial fill never silently drops a slot.
func RenderPrompt(body string, values map[string]string) string {
	if len(ParseVariables(body)) == 0 {
		return body
	}
	return placeholderRE.ReplaceAllStringFunc(body, func(match string) string {
		sub := placeholderRE.FindStringSubmatch(match)
		if len(sub) < 2 {
			return match
		}
		name := strings.TrimSpace(sub[1])
		if values == nil {
			return match
		}
		if v, ok := values[name]; ok {
			return v
		}
		return match
	})
}

// PromptCopyText is the reusable copy helper for the editor, cards and the
// later inspector. raw keeps {{...}} intact; otherwise variables are filled.
// A prompt with no variables always copies the original body.
func PromptCopyText(p Prompt, values map[string]string, raw bool) string {
	if raw || len(p.Variables) == 0 {
		return p.Body
	}
	return RenderPrompt(p.Body, values)
}

// AsPrompt wraps an asset with parsed variables.
func AsPrompt(a Asset) Prompt {
	return Prompt{Asset: a, Variables: ParseVariables(a.Body)}
}

// CreatePrompt stores a new prompt. The body is saved verbatim.
func (l *Library) CreatePrompt(draft PromptDraft) (Asset, error) {
	if l == nil || l.db == nil {
		return Asset{}, ErrClosed
	}
	title := strings.TrimSpace(draft.Title)
	body := draft.Body
	if title == "" {
		return Asset{}, fmt.Errorf("提示词标题不能为空")
	}
	if strings.TrimSpace(body) == "" {
		return Asset{}, fmt.Errorf("提示词正文不能为空")
	}
	return l.InsertAsset(Asset{
		Kind:      KindPrompt,
		Title:     title,
		Body:      body,
		SpaceName: strings.TrimSpace(draft.SpaceName),
		Tags:      draft.Tags,
	})
}

// UpdatePrompt rewrites title, body, space and tags, then refreshes FTS.
func (l *Library) UpdatePrompt(id string, draft PromptDraft) (Asset, error) {
	if l == nil || l.db == nil {
		return Asset{}, ErrClosed
	}
	current, err := l.GetAsset(id)
	if err != nil {
		return Asset{}, err
	}
	if current.Kind != KindPrompt {
		return Asset{}, fmt.Errorf("只能编辑提示词")
	}
	title := strings.TrimSpace(draft.Title)
	if title == "" {
		return Asset{}, fmt.Errorf("提示词标题不能为空")
	}
	if strings.TrimSpace(draft.Body) == "" {
		return Asset{}, fmt.Errorf("提示词正文不能为空")
	}
	current.Title = title
	current.Body = draft.Body
	current.SpaceName = strings.TrimSpace(draft.SpaceName)
	current.Tags = draft.Tags
	current.UpdatedAt = time.Now().UTC()
	return l.updateAsset(current)
}

// GetPrompt loads a prompt asset and its variables.
func (l *Library) GetPrompt(id string) (Prompt, error) {
	a, err := l.GetAsset(id)
	if err != nil {
		return Prompt{}, err
	}
	if a.Kind != KindPrompt {
		return Prompt{}, fmt.Errorf("该资产不是提示词")
	}
	return AsPrompt(a), nil
}

// ListPrompts returns prompt assets in created order.
func (l *Library) ListPrompts() ([]Prompt, error) {
	assets, err := l.ListAssets()
	if err != nil {
		return nil, err
	}
	out := make([]Prompt, 0)
	for _, a := range assets {
		if a.Kind == KindPrompt {
			out = append(out, AsPrompt(a))
		}
	}
	return out, nil
}

func (l *Library) updateAsset(a Asset) (Asset, error) {
	rel, err := NormalizeRelPath(a.RelPath)
	if err != nil {
		return Asset{}, err
	}
	a.RelPath = rel
	if a.DominantColors == nil {
		a.DominantColors = []string{}
	}
	colors, err := json.Marshal(a.DominantColors)
	if err != nil {
		return Asset{}, err
	}

	tx, err := l.db.Begin()
	if err != nil {
		return Asset{}, err
	}
	defer func() { _ = tx.Rollback() }()

	spaceID := ""
	if a.SpaceName != "" {
		spaceID, err = upsertSpace(tx, a.SpaceName)
		if err != nil {
			return Asset{}, err
		}
	}
	a.SpaceID = spaceID

	res, err := tx.Exec(`
UPDATE assets SET
	title = ?, body = ?, notes = ?, rel_path = ?, space_id = ?, mime = ?,
	width = ?, height = ?, duration_ms = ?, dominant_colors = ?, source = ?, updated_at = ?
WHERE id = ?`,
		a.Title, a.Body, a.Notes, a.RelPath, nullIfEmpty(spaceID), a.MIME,
		a.Width, a.Height, a.DurationMS, string(colors), a.Source,
		a.UpdatedAt.Format(time.RFC3339Nano), a.ID,
	)
	if err != nil {
		return Asset{}, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return Asset{}, err
	}
	if n == 0 {
		return Asset{}, fmt.Errorf("找不到资产：%s", a.ID)
	}

	if _, err := tx.Exec(`DELETE FROM asset_tags WHERE asset_id = ?`, a.ID); err != nil {
		return Asset{}, err
	}
	tags, err := upsertTags(tx, a.Tags)
	if err != nil {
		return Asset{}, err
	}
	a.Tags = tags
	for _, tag := range tags {
		if _, err := tx.Exec(`INSERT INTO asset_tags(asset_id, tag_id) VALUES(?, ?)`, a.ID, tag.ID); err != nil {
			return Asset{}, err
		}
	}
	if err := indexAsset(tx, a); err != nil {
		return Asset{}, err
	}
	if err := tx.Commit(); err != nil {
		return Asset{}, err
	}
	return l.GetAsset(a.ID)
}
