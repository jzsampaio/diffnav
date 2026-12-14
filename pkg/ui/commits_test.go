package ui

import (
	"testing"

	"github.com/bluekeyes/go-gitdiff/gitdiff"
)

func TestShiftLine(t *testing.T) {
	// old line 3 replaced by new lines 3-4, old lines 7-8 deleted, two lines inserted after old line 10
	fragments := []*gitdiff.TextFragment{
		{OldPosition: 3, OldLines: 1, NewPosition: 3, NewLines: 2},
		{OldPosition: 7, OldLines: 2, NewPosition: 7, NewLines: 0},
		{OldPosition: 10, OldLines: 0, NewPosition: 9, NewLines: 2},
	}
	cases := []struct {
		name string
		line int
		want int
	}{
		{"above every change", 2, 2},
		{"replaced", 3, 3},
		{"below a replacement", 4, 5},
		{"deleted", 8, 7},
		{"below a deletion", 9, 8},
		{"right above an insertion", 10, 9},
		{"below an insertion", 11, 12},
	}
	for _, c := range cases {
		if got := shiftLine(fragments, c.line); got != c.want {
			t.Errorf("%s: line %d maps to %d, want %d", c.name, c.line, got, c.want)
		}
	}
}

func TestCommitHash(t *testing.T) {
	preamble := "commit 0123abcd (HEAD -> main, origin/main)\nAuthor: A <a@b.c>\n\n    commit message"
	if got := commitHash(preamble); got != "0123abcd" {
		t.Errorf("got %q", got)
	}
	if got := commitHash(""); got != "" {
		t.Errorf("got %q for an empty preamble", got)
	}
}
