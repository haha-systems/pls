package format

import (
	"fmt"
	"time"
)

// TimeStyle selects how modification times are shown.
type TimeStyle int

const (
	TimeRelative TimeStyle = iota
	TimeAbsolute
	TimeISO
)

// ParseTimeStyle maps flag values to TimeStyle.
func ParseTimeStyle(s string) (TimeStyle, error) {
	switch s {
	case "relative", "rel", "":
		return TimeRelative, nil
	case "absolute", "abs":
		return TimeAbsolute, nil
	case "iso":
		return TimeISO, nil
	default:
		return 0, fmt.Errorf("unknown time style %q (want relative|absolute|iso)", s)
	}
}

// Time formats t according to style, relative to now.
func Time(t time.Time, now time.Time, style TimeStyle) string {
	switch style {
	case TimeAbsolute:
		return t.Local().Format("Jan _2 15:04")
	case TimeISO:
		return t.UTC().Format(time.RFC3339)
	default:
		return RelativeTime(t, now)
	}
}

// RelativeTime returns a human-friendly relative timestamp.
func RelativeTime(t time.Time, now time.Time) string {
	if t.IsZero() {
		return "-"
	}
	if now.IsZero() {
		now = time.Now()
	}
	d := now.Sub(t)
	future := false
	if d < 0 {
		future = true
		d = -d
	}

	// Very old / far future: absolute short date.
	if d >= 365*24*time.Hour {
		return t.Local().Format("2006-01-02")
	}

	var s string
	switch {
	case d < time.Minute:
		s = "just now"
		if future {
			return s
		}
		return s
	case d < time.Hour:
		n := int(d.Minutes())
		if n <= 1 {
			s = "1 minute ago"
		} else {
			s = fmt.Sprintf("%d minutes ago", n)
		}
	case d < 24*time.Hour:
		n := int(d.Hours())
		if n <= 1 {
			s = "1 hour ago"
		} else {
			s = fmt.Sprintf("%d hours ago", n)
		}
	case d < 48*time.Hour:
		// Calendar-ish yesterday only for past.
		if !future {
			tDay := startOfDay(t.Local())
			nDay := startOfDay(now.Local())
			if nDay.Sub(tDay) == 24*time.Hour {
				s = "yesterday"
				break
			}
		}
		s = "2 days ago"
	case d < 30*24*time.Hour:
		n := int(d.Hours() / 24)
		if n <= 1 {
			s = "1 day ago"
		} else {
			s = fmt.Sprintf("%d days ago", n)
		}
	case d < 365*24*time.Hour:
		n := int(d.Hours() / 24 / 30)
		if n <= 1 {
			s = "1 month ago"
		} else {
			s = fmt.Sprintf("%d months ago", n)
		}
	default:
		return t.Local().Format("2006-01-02")
	}

	if future && s != "just now" {
		// "in N minutes" feels nicer than "N minutes ago" for future.
		return "in " + trimAgo(s)
	}
	return s
}

func startOfDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

func trimAgo(s string) string {
	const suffix = " ago"
	if len(s) > len(suffix) && s[len(s)-len(suffix):] == suffix {
		return s[:len(s)-len(suffix)]
	}
	return s
}
