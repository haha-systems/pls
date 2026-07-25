package render

import "fmt"

// OSC 8 hyperlink. Empty uri disables.
func hyperlink(uri, text string) string {
	if uri == "" {
		return text
	}
	// OSC 8 ; params ; uri ST  text  OSC 8 ; ; ST
	return fmt.Sprintf("\x1b]8;;%s\x1b\\%s\x1b]8;;\x1b\\", uri, text)
}

func fileURI(absPath string) string {
	// Minimal file:// URL; works on macOS Terminal/iTerm for local paths.
	return "file://" + absPath
}
