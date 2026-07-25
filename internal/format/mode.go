package format

import (
	"os"
)

// Mode returns an ls-style permission string (e.g. drwxr-xr-x, .rw-r--r--).
func Mode(m os.FileMode) string {
	// type char
	var buf [10]byte
	switch m.Type() {
	case os.ModeDir:
		buf[0] = 'd'
	case os.ModeSymlink:
		buf[0] = 'l'
	case os.ModeNamedPipe:
		buf[0] = 'p'
	case os.ModeSocket:
		buf[0] = 's'
	case os.ModeDevice:
		if m&os.ModeCharDevice != 0 {
			buf[0] = 'c'
		} else {
			buf[0] = 'b'
		}
	default:
		// regular: use '.' like eza for a slightly softer look
		buf[0] = '.'
	}

	const rwx = "rwxrwxrwx"
	for i, c := range rwx {
		bit := os.FileMode(1 << uint(8-i))
		if m&bit != 0 {
			buf[i+1] = byte(c)
		} else {
			buf[i+1] = '-'
		}
	}

	// sticky / setuid / setgid
	if m&os.ModeSetuid != 0 {
		if buf[3] == 'x' {
			buf[3] = 's'
		} else {
			buf[3] = 'S'
		}
	}
	if m&os.ModeSetgid != 0 {
		if buf[6] == 'x' {
			buf[6] = 's'
		} else {
			buf[6] = 'S'
		}
	}
	if m&os.ModeSticky != 0 {
		if buf[9] == 'x' {
			buf[9] = 't'
		} else {
			buf[9] = 'T'
		}
	}

	return string(buf[:])
}
