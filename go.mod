module marknsgo

go 1.27.5

require github.com/nsgo-dev/nsgo v0.1.0

tool github.com/nsgo-dev/nsgo/cmd/nsgo

// CI resolves the real release: .github/workflows/release.yml pins the
// latest NSGo release at build time (go mod edit + go mod tidy) and
// installs the matching prebuilt tool with nsgo-dev/setup-nsgo.
// Local development against an unreleased checkout: add
//   replace github.com/nsgo-dev/nsgo => ../nsgo-main/nsgo-main
