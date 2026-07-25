//go:build !unix

package entry

import (
	"io/fs"
	"os"
)

func fillMeta(e *Entry, fi fs.FileInfo) {
	e.Nlink = 1
	e.Owner = "-"
	e.Group = "-"
}

func IsExecutable(mode os.FileMode) bool {
	return false
}
