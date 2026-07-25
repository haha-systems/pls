//go:build unix

package entry

import (
	"io/fs"
	"os"
	"os/user"
	"strconv"
	"syscall"
)

func fillMeta(e *Entry, fi fs.FileInfo) {
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		e.Owner = "?"
		e.Group = "?"
		return
	}
	e.Nlink = uint64(st.Nlink)
	e.Owner = lookupUser(st.Uid)
	e.Group = lookupGroup(st.Gid)
}

func lookupUser(uid uint32) string {
	u, err := user.LookupId(strconv.FormatUint(uint64(uid), 10))
	if err != nil {
		return strconv.FormatUint(uint64(uid), 10)
	}
	return u.Username
}

func lookupGroup(gid uint32) string {
	g, err := user.LookupGroupId(strconv.FormatUint(uint64(gid), 10))
	if err != nil {
		return strconv.FormatUint(uint64(gid), 10)
	}
	return g.Name
}

// IsExecutable reports whether path has any execute bit (unix).
func IsExecutable(mode os.FileMode) bool {
	return mode&0o111 != 0
}
