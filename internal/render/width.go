package render

import (
	"os"

	"github.com/charmbracelet/x/term"
)

func termWidth() int {
	w, _, err := term.GetSize(os.Stdout.Fd())
	if err != nil || w <= 0 {
		return 100
	}
	return w
}
