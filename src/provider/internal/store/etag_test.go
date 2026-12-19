package store

import "testing"

// ETag 归一：去引号、去弱前缀、大写字。
func TestNormalizeETag(t *testing.T) {
	cases := map[string]string{
		`"ABC123"`:     "ABC123",
		"abc123":       "ABC123",
		`W/"ABC123"`:   "ABC123",
		"W/abc123":     "ABC123",
		`  "ABC123"  `: "ABC123",
	}
	for in, want := range cases {
		if got := normalizeETag(in); got != want {
			t.Errorf("normalizeETag(%q) = %q, want %q", in, got, want)
		}
	}
}
