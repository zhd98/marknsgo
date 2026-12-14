module marknsgo

go 1.27.5

require github.com/nsgo-dev/nsgo v0.1.0

// Local development: uncomment and point at your NSGo checkout to build
// against unreleased code, e.g.
// replace github.com/nsgo-dev/nsgo => ../nsgo-main/nsgo-main
//
// The version above is a placeholder for the first public release.
// Before the first GitHub Actions build, set it to the latest released
// NSGo version (see https://github.com/nsgo-dev/nsgo/releases) and run
// `go mod tidy` once, or just leave `go get github.com/nsgo-dev/nsgo@latest`
// to resolve it in CI. The tool is used via `go tool nsgo` (the nsgo
// module provides the tool directive in its own go.mod; this module
// invokes it as `go tool nsgo` through the dependency).
