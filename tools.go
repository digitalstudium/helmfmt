//go:build tools

// Keeps github.com/Masterminds/sprig/v3 in go.mod: it is needed only by
// `go generate` (see gen_stubs.go), and `go mod tidy` would otherwise drop it.
package tools

import _ "github.com/Masterminds/sprig/v3"
