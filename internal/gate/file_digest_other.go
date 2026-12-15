//go:build !linux && !darwin

package gate

import "os"

// Without a change time a rewrite with a restored modification time cannot be
// told apart, so nothing is remembered: every file is read on every call.
func stampOf(os.FileInfo) (fileStamp, bool) { return fileStamp{}, false }
