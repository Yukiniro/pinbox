package version

// Version is the current build version. Release builds override it with:
//
//	go build -ldflags "-X github.com/Yukiniro/pinbox/internal/version.Version=v0.1.0"
var Version = "0.0.0"

// String returns the version reported by the pinbox binary.
func String() string {
	return Version
}
