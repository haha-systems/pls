package format

import "testing"

func TestSizeHuman(t *testing.T) {
	cases := []struct {
		n    int64
		want string
	}{
		{0, "0B"},
		{1, "1B"},
		{1023, "1023B"},
		{1024, "1K"},
		{1536, "1.5K"},
		{1024 * 1024, "1M"},
		{5 * 1024 * 1024, "5M"},
		{1024 * 1024 * 1024, "1G"},
		{10 * 1024, "10K"},
	}
	for _, tc := range cases {
		got := Size(tc.n, true)
		if got != tc.want {
			t.Errorf("Size(%d, true) = %q, want %q", tc.n, got, tc.want)
		}
	}
}

func TestSizeBytes(t *testing.T) {
	if got := Size(12345, false); got != "12345" {
		t.Errorf("Size(12345, false) = %q, want 12345", got)
	}
}
