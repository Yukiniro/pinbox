package library

import "time"

// Kind is the open media type stored on each asset. Built-in values are
// image, video and text; future kinds such as audio or file need no schema
// change.
type Kind string

const (
	KindImage Kind = "image"
	KindVideo Kind = "video"
	KindText  Kind = "text"
)

// Tag is a reusable label. Assets keep both IDs and display names.
type Tag struct {
	ID   string
	Name string
}

// Asset is one item in a library. File-backed assets store RelPath as a
// slash-separated path under files/, never an absolute filesystem path.
// Body holds text excerpts or prompt templates; prompt variables stay in
// the original {{name}} form for later editing. Duration and source live
// in MetaJSON.
type Asset struct {
	ID             string
	Kind           Kind
	Title          string
	Body           string
	Notes          string
	MetaJSON       string
	RelPath        string
	OriginalName   string
	MIME           string
	FileSize       int64
	ContentHash    string
	Tags           []Tag
	Width          int
	Height         int
	DominantColors []string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      *time.Time
}

// Filter is the query shape sidebar and search work fill in.
type Filter struct {
	Query string
	Kinds []Kind
	Tags  []string
	Color string
}

// Prompt is a view of a text asset that uses {{name}} placeholders.
type Prompt struct {
	Asset
	Variables []string
}
