package library

import "time"

// Kind is the asset type reserved for later import, filter and inspector work.
type Kind string

const (
	KindImage  Kind = "image"
	KindVideo  Kind = "video"
	KindText   Kind = "text"
	KindDesign Kind = "design"
	KindPrompt Kind = "prompt"
)

// Space groups assets inside one library.
type Space struct {
	ID        string
	Name      string
	SortOrder int
}

// Tag is a reusable label. Assets keep both IDs and display names.
type Tag struct {
	ID   string
	Name string
}

// Asset is one item in a library. File-backed assets store RelPath as a
// slash-separated path under files/, never an absolute filesystem path.
// Body holds text excerpts or prompt templates; prompt variables stay in
// the original {{name}} form for later editing.
type Asset struct {
	ID             string
	Kind           Kind
	Title          string
	Body           string
	Notes          string
	RelPath        string
	SpaceID        string
	SpaceName      string
	Tags           []Tag
	MIME           string
	Width          int
	Height         int
	DurationMS     int
	DominantColors []string
	Source         string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// Filter is the query shape later sidebar and search work will fill in.
// Issue #2 only needs Query; the other fields stay reserved.
type Filter struct {
	Query string
	Kinds []Kind
	Space string
	Tags  []string
	Color string
}

// Prompt is a reserved view of a prompt asset. Variable parsing belongs to
// the later import/edit issue.
type Prompt struct {
	Asset
	Variables []string
}
