package library

import (
	"sort"
	"strings"
)

// FacetCount is one sidebar row: a label and how many assets it would
// keep under the other active filters.
type FacetCount struct {
	Value string
	Label string
	Count int
}

// FacetCounts holds live type and tag counts for the current query
// scope. Each facet ignores its own selection so the remaining choices
// stay available; the sidebar hides unselected zero-count rows.
// Spaces stay on disk for existing libraries and are not a sidebar facet.
// Colors stay on each asset for the inspector and are not a sidebar facet.
type FacetCounts struct {
	Kinds  []FacetCount
	Spaces []FacetCount
	Tags   []FacetCount
	Colors []FacetCount
	Total  int
}

var kindFacets = []struct {
	kind  Kind
	label string
}{
	{KindImage, "图片"},
	{KindVideo, "视频"},
	{KindText, "文本"},
	{KindDesign, "设计资产"},
	{KindPrompt, "提示词"},
}

// FacetCounts returns sidebar counts for the current filter. Query still
// narrows every facet; a facet's own choice does not hide its siblings.
func (l *Library) FacetCounts(f Filter) (FacetCounts, error) {
	if l == nil || l.db == nil {
		return FacetCounts{}, ErrClosed
	}
	assets, err := l.candidates(f.Query)
	if err != nil {
		return FacetCounts{}, err
	}
	all, err := l.ListAssets()
	if err != nil {
		return FacetCounts{}, err
	}

	out := FacetCounts{
		Kinds: make([]FacetCount, 0, 1+len(kindFacets)),
	}
	out.Kinds = append(out.Kinds, FacetCount{
		Value: "",
		Label: "全部",
		Count: countMatch(assets, f, facetKind),
	})
	for _, item := range kindFacets {
		next := f
		next.Kinds = []Kind{item.kind}
		out.Kinds = append(out.Kinds, FacetCount{
			Value: string(item.kind),
			Label: item.label,
			Count: countMatch(assets, next, facetNone),
		})
	}

	spaces := uniqueSpaces(all)
	out.Spaces = make([]FacetCount, 0, len(spaces))
	for _, name := range spaces {
		next := f
		next.Space = name
		out.Spaces = append(out.Spaces, FacetCount{
			Value: name,
			Label: name,
			Count: countMatch(assets, next, facetNone),
		})
	}

	tags := uniqueTags(all)
	out.Tags = make([]FacetCount, 0, len(tags))
	for _, name := range tags {
		next := f
		next.Tags = []string{name}
		out.Tags = append(out.Tags, FacetCount{
			Value: name,
			Label: name,
			Count: countMatch(assets, next, facetNone),
		})
	}

	colors := uniqueColors(all)
	out.Colors = make([]FacetCount, 0, len(colors))
	for _, name := range colors {
		next := f
		next.Color = name
		out.Colors = append(out.Colors, FacetCount{
			Value: name,
			Label: name,
			Count: countMatch(assets, next, facetNone),
		})
	}

	out.Total = countMatch(assets, f, facetNone)
	return out, nil
}

func countMatch(assets []Asset, f Filter, skip facetSkip) int {
	n := 0
	for _, a := range assets {
		if matchFilter(a, f, skip) {
			n++
		}
	}
	return n
}

func uniqueSpaces(assets []Asset) []string {
	seen := map[string]bool{}
	var out []string
	for _, a := range assets {
		name := strings.TrimSpace(a.SpaceName)
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

func uniqueTags(assets []Asset) []string {
	seen := map[string]bool{}
	var out []string
	for _, a := range assets {
		for _, tag := range a.Tags {
			name := strings.TrimSpace(tag.Name)
			if name == "" || seen[name] {
				continue
			}
			seen[name] = true
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}

func uniqueColors(assets []Asset) []string {
	seen := map[string]bool{}
	var out []string
	for _, a := range assets {
		for _, c := range a.DominantColors {
			name := strings.TrimSpace(c)
			if name == "" || seen[strings.ToLower(name)] {
				continue
			}
			seen[strings.ToLower(name)] = true
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}
