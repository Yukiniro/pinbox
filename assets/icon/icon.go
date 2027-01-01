package icon

import _ "embed"

// PNG is the 1024×1024 Pinbox application icon.
//
//go:embed pinbox-icon.png
var PNG []byte

// SVG is the vector original of the Pinbox application icon.
//
//go:embed pinbox-icon.svg
var SVG []byte
