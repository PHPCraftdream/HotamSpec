package gate

import (
	"go/build"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// BuildsHere reports whether go takes the file into a build here: by its name, its
// build tags and the tags, system and architecture the user set for go.
func BuildsHere(path string) (bool, error) {
	context := buildContext()
	return context.MatchFile(filepath.Dir(path), filepath.Base(path))
}

func buildContext() build.Context {
	context := build.Default
	context.GOOS, context.GOARCH = goSetting("GOOS", runtime.GOOS), goSetting("GOARCH", runtime.GOARCH)
	if cgo := goSetting("CGO_ENABLED", ""); cgo != "" {
		context.CgoEnabled = cgo == "1"
	}
	// The last -tags counts, as for go itself.
	words := strings.Fields(goSetting("GOFLAGS", ""))
	for i := range slices.Backward(words) {
		flag := strings.TrimPrefix(strings.TrimPrefix(words[i], "-"), "-")
		if tags, ok := strings.CutPrefix(flag, "tags="); ok && flag != words[i] {
			context.BuildTags = strings.FieldsFunc(strings.Trim(tags, `'"`), func(r rune) bool { return r == ',' })
			break
		}
	}
	return context
}

// goSetting is a setting as `go env` gives it: the environment, then the user's file.
func goSetting(name, otherwise string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	for line := range strings.Lines(string(userGoConfig())) {
		if value, ok := strings.CutPrefix(strings.TrimSpace(line), name+"="); ok && value != "" {
			return value
		}
	}
	return otherwise
}
