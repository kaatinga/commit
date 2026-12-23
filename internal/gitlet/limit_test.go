package gitlet

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/kaatinga/commit/internal/gittest"
)

// testLimit is large enough not to matter in tests about other things.
const testLimit = 1 << 20

func TestTruncate(t *testing.T) {
	tests := []struct {
		name  string
		in    string
		limit int
		want  string
	}{
		{"short", "abc", 3, "abc"},
		{"ascii", "abcd", 3, "abc" + truncationNote},
		{"on a boundary", "жж", 2, "ж" + truncationNote},
		{"inside a character", "жж", 3, "ж" + truncationNote},
		{"inside an emoji", "a😢", 4, "a" + truncationNote},
		{"zero", "ж", 0, truncationNote},
		{"not UTF-8", "a\x80\x80\x80\x80\x80\x80", 6, "a\x80" + truncationNote},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Truncate(tt.in, tt.limit); got != tt.want {
				t.Errorf("Truncate(%q, %d) = %q, want %q", tt.in, tt.limit, got, tt.want)
			}
		})
	}
}

func TestLimitedBuffer(t *testing.T) {
	b := &limitedBuffer{limit: 5}
	for _, chunk := range []string{"abc", "defg", "h"} {
		if n, err := b.Write([]byte(chunk)); n != len(chunk) || err != nil {
			t.Fatalf("Write(%q) = %d, %v", chunk, n, err)
		}
	}
	if got := b.buf.String(); got != "abcde" {
		t.Errorf("kept %q, want %q", got, "abcde")
	}
}

func TestGetDiff_Truncates(t *testing.T) {
	const limit = 1000
	content := strings.Repeat("жук\n", 2000)

	dir := gittest.NewRepo(t)
	gittest.WriteFile(t, dir, "file.txt", content)

	check := func(state string) {
		t.Helper()
		// Consecutive limits hit every byte position of a character.
		for l := limit; l < limit+8; l++ {
			diff, err := GetDiff(l)
			if err != nil {
				t.Fatalf("%s: GetDiff() error = %v", state, err)
			}
			if !strings.HasSuffix(diff, truncationNote) || len(diff) > l+len(truncationNote) {
				t.Errorf("%s: diff of %d bytes is not truncated to %d", state, len(diff), l)
			}
			if !utf8.ValidString(diff) {
				t.Errorf("%s: a character was split at limit %d", state, l)
			}
		}
	}

	check("untracked")
	gittest.Git(t, dir, "add", "-A")
	gittest.Git(t, dir, "commit", "-q", "-m", "init")
	gittest.WriteFile(t, dir, "file.txt", strings.ToUpper(content))
	check("tracked")
}

func TestGetDiff_OmitsLargeAndBinaryFiles(t *testing.T) {
	dir := gittest.NewRepo(t)
	gittest.WriteFile(t, dir, "binary.dat", "marker\x00marker")
	gittest.WriteFile(t, dir, "large.txt", strings.Repeat("marker\n", maxUntrackedFileSize/7+1))
	gittest.WriteFile(t, dir, "small.txt", "small\n")

	diff, err := GetDiff(testLimit)
	if err != nil {
		t.Fatalf("GetDiff() error = %v", err)
	}
	if strings.Contains(diff, "marker") {
		t.Error("the content of a large or binary file is in the diff")
	}
	for _, want := range []string{"New binary file: binary.dat (13 bytes)", "New large file, content omitted: large.txt", "+small"} {
		if !strings.Contains(diff, want) {
			t.Errorf("diff lacks %q", want)
		}
	}
}
