package ui

import (
	"os/exec"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/bluekeyes/go-gitdiff/gitdiff"
)

type commitLoadedMsg struct {
	diff string
}

func git(repoRoot string, args ...string) (string, error) {
	if repoRoot != "" {
		args = append([]string{"-C", repoRoot}, args...)
	}
	out, err := exec.Command("git", args...).Output()
	return string(out), err
}

// commitHash returns the full hash on the "commit" line of a git show preamble.
func commitHash(preamble string) string {
	for line := range strings.SplitSeq(preamble, "\n") {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(line), "commit "); ok {
			hash, _, _ := strings.Cut(rest, " ")
			return hash
		}
	}
	return ""
}

// adjacentCommit returns the parent of commit (direction -1), or its child on the way to
// HEAD (direction 1).
func adjacentCommit(repoRoot, commit string, direction int) (string, bool) {
	var out string
	var err error
	if direction < 0 {
		out, err = git(repoRoot, "rev-parse", "--verify", "--quiet", commit+"^")
	} else {
		out, err = git(repoRoot, "rev-list", "--reverse", "--ancestry-path", commit+"..HEAD")
	}
	hash, _, _ := strings.Cut(strings.TrimSpace(out), "\n")
	return hash, err == nil && hash != ""
}

// loadAdjacentCommit shows the nearest commit in direction that changes a file.
func (m mainModel) loadAdjacentCommit(direction int) tea.Cmd {
	commit, repoRoot := m.commit, m.repoRoot
	if commit == "" {
		return nil
	}
	return func() tea.Msg {
		for {
			next, ok := adjacentCommit(repoRoot, commit, direction)
			if !ok {
				return nil
			}
			out, err := git(repoRoot, "show", "--no-color", "--no-ext-diff",
				"--diff-merges=first-parent", next)
			if err != nil {
				return nil
			}
			if files, _, err := gitdiff.Parse(strings.NewReader(out)); err == nil && len(files) > 0 {
				return commitLoadedMsg{diff: out}
			}
			commit = next
		}
	}
}

// worktreeLine returns the line of the working tree that holds line of file as of commit.
func worktreeLine(repoRoot, commit, file string, line int) int {
	out, err := git(repoRoot, "diff", "--no-color", "--no-ext-diff", "-U0", commit, "--", file)
	if err != nil {
		return line
	}
	files, _, err := gitdiff.Parse(strings.NewReader(out))
	if err != nil || len(files) != 1 {
		return line
	}
	return shiftLine(files[0].TextFragments, line)
}

// shiftLine maps a line of the old version through zero-context fragments. A line that a
// fragment replaces maps to the line at the same place in the replacement, or to its last
// line.
func shiftLine(fragments []*gitdiff.TextFragment, line int) int {
	l := int64(line)
	shift := int64(0)
	for _, f := range fragments {
		// A fragment without old lines inserts after line OldPosition.
		if f.OldLines == 0 {
			if l <= f.OldPosition {
				break
			}
			shift += f.NewLines
			continue
		}
		if l >= f.OldPosition+f.OldLines {
			shift += f.NewLines - f.OldLines
			continue
		}
		if l >= f.OldPosition {
			return int(max(f.NewPosition+min(l-f.OldPosition, max(f.NewLines-1, 0)), 1))
		}
		break
	}
	return int(l + shift)
}
