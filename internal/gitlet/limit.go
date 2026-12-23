package gitlet

import (
	"bytes"
	"errors"
	"io"
	"os"
	"strings"
	"unicode/utf8"
)

const (
	// maxUntrackedFileSize is the largest new file that is diffed; bigger ones
	// are only mentioned.
	maxUntrackedFileSize = 1 << 20
	// binarySniffLen is how much of a file git itself checks for a NUL byte to
	// tell binary files from text.
	binarySniffLen = 8000

	truncationNote = "\n... truncated ..."
)

// Truncate shortens s to at most limit bytes plus a note, without splitting a
// UTF-8 character.
func Truncate(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	cut := limit
	for cut > 0 && limit-cut < utf8.UTFMax && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + truncationNote
}

// limitedBuffer keeps the first limit bytes written to it and discards the
// rest, so the output of a command never has to fit in memory.
type limitedBuffer struct {
	buf   strings.Builder
	limit int
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if room := b.limit - b.buf.Len(); room > 0 {
		b.buf.Write(p[:min(room, len(p))])
	}
	return len(p), nil
}

// countingWriter counts the bytes passed on to w.
type countingWriter struct {
	w io.Writer
	n int
}

func (c *countingWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += n
	return n, err
}

func isBinary(path string) (bool, error) {
	f, err := os.Open(path) //nolint:gosec // G304: the path comes from git's own list of files in the repository.
	if err != nil {
		return false, err
	}
	defer func() { _ = f.Close() }()

	head := make([]byte, binarySniffLen)
	n, err := io.ReadFull(f, head)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return false, err
	}
	return bytes.IndexByte(head[:n], 0) >= 0, nil
}
