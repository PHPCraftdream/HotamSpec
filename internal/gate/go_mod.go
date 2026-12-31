package gate

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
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

// readModuleInputs is the fingerprint of the module at root and of the modules on
// this disk its build takes in: a replace by a path, or a go.work around it.
func readModuleInputs(root string) (string, error) {
	own, err := hashPackageInputs(root, root)
	if err != nil {
		return "", err
	}
	local, err := localModules(root)
	if err != nil || len(local) == 0 {
		return own, err
	}
	digest := sha256.New()
	digest.Write([]byte(own + "\n"))
	for _, dir := range local {
		hash, err := hashPackageInputs(dir, dir)
		if errors.Is(err, fs.ErrNotExist) {
			hash = "absent" // go will say so
		} else if err != nil {
			return "", err
		}
		digest.Write([]byte(checkoutRelativeOwner(root, dir) + "\x00" + hash + "\n"))
	}
	return hex.EncodeToString(digest.Sum(nil)), nil
}

func localModules(root string) ([]string, error) {
	root = filepath.Clean(root)
	goMod := filepath.Join(root, "go.mod")
	data, err := os.ReadFile(goMod)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	dirs := localPaths(root, data)
	work, err := workspaceOf(root)
	if err != nil {
		return nil, err
	}
	if work != "" {
		data, err := os.ReadFile(work)
		if err != nil {
			return nil, err
		}
		dirs = append(dirs, localPaths(filepath.Dir(work), data)...)
	}
	slices.Sort(dirs)
	dirs = slices.Compact(dirs)
	return slices.DeleteFunc(dirs, func(dir string) bool { return dir == root }), nil
}

// localPaths are the directories a go.mod or go.work at base names: what follows
// use, and what stands behind the arrow of a replace.
func localPaths(base string, data []byte) []string {
	var dirs []string
	for _, line := range modLines(data) {
		path := ""
		if line[0] == "use" && len(line) == 2 {
			path = line[1]
		} else if arrow := slices.Index(line, "=>"); line[0] == "replace" && arrow > 0 && arrow == len(line)-2 {
			path = line[arrow+1]
		}
		switch {
		case path == "":
		case filepath.IsAbs(path):
			dirs = append(dirs, filepath.Clean(path))
		case line[0] == "use" || strings.HasPrefix(path, "."):
			dirs = append(dirs, filepath.Join(base, filepath.FromSlash(path)))
		}
	}
	return dirs
}

// workspaceOf finds the go.work the go command would use for root, "" without one.
func workspaceOf(root string) (string, error) {
	switch named := os.Getenv("GOWORK"); named {
	case "":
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
