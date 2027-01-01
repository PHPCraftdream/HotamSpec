package gate

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/fsio"
)

// ModulePath reads the module directive of a go.mod.
func ModulePath(goMod []byte) (string, bool) {
	for _, line := range modLines(goMod) {
		if len(line) == 2 && line[0] == "module" {
			return line[1], true
		}
	}
	return "", false
}

// modLines splits a go.mod or go.work into the words of its directives. A line in a
// block starts with the directive of the block.
func modLines(data []byte) [][]string {
	var lines [][]string
	block := ""
	for _, text := range strings.Split(string(data), "\n") {
		words := modWords(text)
		switch {
		case len(words) == 0:
		case words[0] == ")":
			block = ""
		case len(words) == 2 && words[1] == "(":
			block = words[0]
		case block != "":
			lines = append(lines, append([]string{block}, words...))
		default:
			lines = append(lines, words)
		}
	}
	return lines
}

// modWords: words stand apart by spaces, may be quoted, and // starts a comment.
func modWords(text string) []string {
	var words []string
	for text = strings.TrimSpace(text); text != "" && !strings.HasPrefix(text, "//"); text = strings.TrimSpace(text) {
		if quoted, err := strconv.QuotedPrefix(text); err == nil && quoted[0] != '\'' {
			word, _ := strconv.Unquote(quoted)
			words, text = append(words, word), text[len(quoted):]
			continue
		}
		end := strings.IndexAny(text, " \t\r")
		if end < 0 {
			end = len(text)
		}
		words, text = append(words, text[:end]), text[end:]
	}
	return words
}

// readModuleInputs is the fingerprint of the module at root and of what its build
// takes in from this disk: modules replaced by a path and the go.work around it.
func readModuleInputs(root string) (string, error) { return moduleInputs(root, false) }

func moduleInputs(root string, portable bool) (string, error) {
	own, err := hashInputs(root, portable)
	if err != nil {
		return "", err
	}
	outer, err := outerInputsOf(root)
	if err != nil || len(outer.dirs) == 0 && len(outer.files) == 0 && outer.work == "" {
		return own, err
	}
	digest := sha256.New()
	digest.Write([]byte(own + "\n" + outer.work + "\n"))
	for _, dir := range outer.dirs {
		hash, err := hashInputs(dir, portable)
		if errors.Is(err, fs.ErrNotExist) {
			hash = "absent" // go will say so
		} else if err != nil {
			return "", err
		}
		digest.Write([]byte(checkoutRelativeOwner(root, dir) + "\x00" + hash + "\n"))
	}
	for _, file := range outer.files {
		entry, err := fileDigest(file, portable)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return "", err
		}
		digest.Write(append([]byte(filepath.Base(file)+"\x00"), entry.sum...))
	}
	return hex.EncodeToString(digest.Sum(nil)), nil
}

// flagFiles are the files GOFLAGS hands to a build: another go.mod, a profile, an
// overlay and what it puts in the place of other files. A name is read from root,
// where go runs.
func flagFiles(root string) ([]string, error) {
	var files []string
	at := func(name string) string {
		if filepath.IsAbs(name) {
			return filepath.Clean(name)
		}
		return filepath.Join(root, name)
	}
	for _, word := range splitGoFlags(goSetting("GOFLAGS", "")) {
		name, value, _ := strings.Cut(strings.TrimLeft(word, "-"), "=")
		if value == "" || !slices.Contains([]string{"overlay", "modfile", "pgo"}, name) || name == "pgo" && (value == "auto" || value == "off") {
			continue
		}
		files = append(files, at(value))
		if name == "modfile" {
			files = append(files, strings.TrimSuffix(at(value), ".mod")+".sum")
		}
		if name != "overlay" {
			continue
		}
		text, err := os.ReadFile(at(value))
		if errors.Is(err, fs.ErrNotExist) {
			continue // go will say so
		}
		if err != nil {
			return nil, err
		}
		var overlay struct{ Replace map[string]string }
		if json.Unmarshal(text, &overlay) != nil {
			continue
		}
		for _, source := range slices.Sorted(maps.Values(overlay.Replace)) {
			if source != "" {
				files = append(files, at(source))
			}
		}
	}
	return files, nil
}

// outerInputs is what a build of a module reads outside it.
type outerInputs struct {
	dirs  []string // sorted, each once
	files []string // in the order of the flags that name them
	work  string   // the text of the go.work and its sums, and where the module stands to it
}

// outerInputsOf: which version a replace is for, and which modules a workspace uses,
// stand only in its text, so the text counts and not just the directories it names.
// Every module a workspace uses is a main module: its replaces hold too.
func outerInputsOf(root string) (outerInputs, error) {
	var outer outerInputs
	root = filepath.Clean(root)
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if errors.Is(err, fs.ErrNotExist) {
		return outer, nil
	}
	if err != nil {
		return outer, err
	}
	if outer.files, err = flagFiles(root); err != nil {
		return outer, err
	}
	_, dirs := localPaths(root, data)
	work, err := workspaceOf(root)
	if err != nil {
		return outer, err
	}
	if work != "" {
		data, err := os.ReadFile(work)
		if err != nil {
			return outer, err
		}
		base := filepath.Dir(work)
		outer.work = checkoutRelativeOwner(root, base) + "\x00" + fsio.TextSHA256(data)
		sums, err := os.ReadFile(work + ".sum")
		if err == nil {
			outer.work += "\x00" + fsio.TextSHA256(sums)
		} else if !errors.Is(err, fs.ErrNotExist) {
			return outer, err
		}
		used, replaced := localPaths(base, data)
		dirs = append(append(dirs, used...), replaced...)
		for _, dir := range used {
			data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
			if errors.Is(err, fs.ErrNotExist) {
				continue // go will say so
			}
			if err != nil {
				return outer, err
			}
			_, replaced := localPaths(dir, data)
			dirs = append(dirs, replaced...)
		}
		if vendor := filepath.Join(base, "vendor"); base != root {
			if info, err := os.Stat(vendor); err == nil && info.IsDir() {
				dirs = append(dirs, vendor)
			} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
				return outer, err
			}
		}
	}
	slices.Sort(dirs)
	outer.dirs = slices.DeleteFunc(slices.Compact(dirs), func(dir string) bool { return dir == root })
	return outer, nil
}

// localPaths are the directories a go.mod or go.work at base names: what follows
// use, and what stands behind the arrow of a replace.
func localPaths(base string, data []byte) (used, replaced []string) {
	for _, line := range modLines(data) {
		path := ""
		if line[0] == "use" && len(line) == 2 {
			path = line[1]
		} else if arrow := slices.Index(line, "=>"); line[0] == "replace" && arrow > 0 && arrow == len(line)-2 {
			path = line[arrow+1]
		}
		if path == "" || line[0] == "replace" && !filepath.IsAbs(path) && !strings.HasPrefix(path, ".") {
			continue
		}
		if path = filepath.FromSlash(path); !filepath.IsAbs(path) {
			path = filepath.Join(base, path)
		}
		if path = filepath.Clean(path); line[0] == "use" {
			used = append(used, path)
		} else {
			replaced = append(replaced, path)
		}
	}
	return used, replaced
}

// workspaceOf finds the go.work the go command would use for root, "" without one.
func workspaceOf(root string) (string, error) {
	switch named := os.Getenv("GOWORK"); named {
	case "", "auto":
	case "off":
		return "", nil
	default:
		return named, nil
	}
	for dir := root; ; dir = filepath.Dir(dir) {
		work := filepath.Join(dir, "go.work")
		if info, err := os.Stat(work); err == nil && info.Mode().IsRegular() {
			return work, nil
		} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return "", err
		}
		if dir == filepath.Dir(dir) {
			return "", nil
		}
	}
}
