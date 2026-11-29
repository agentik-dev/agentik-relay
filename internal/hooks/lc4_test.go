package hooks

import "testing"

// LC4: a comment ends at its newline, whatever its last character. Every
// line here is text the reader is given; none is ever run by a shell.

// TestLC4_1_GuardsAnswer: a guarded command on the line after such a comment
// gets the answer the plain command gets, in a row and outside one.
func TestLC4_1_GuardsAnswer(t *testing.T) {
	for _, c := range []struct{ cmd, guard string }{
		{"git push origin main", "push"},
		{"git commit --amend", "amend"},
		{"relay run", "nested-run"},
	} {
		for _, inRow := range []bool{true, false} {
			want := hookSays(t, c.cmd, inRow)
			if inRow && want != c.guard {
				t.Errorf("%q alone, in a row: %q, want %q", c.cmd, want, c.guard)
			}
			for _, before := range []string{
				"echo red # blue \\\n",
				"echo red # blue \\\r\n",
				"echo red # blue \\\n# green \\\n",
				"echo red && # blue \\\n",
				"echo red; # blue \\\n",
				"# blue \\\n",
			} {
				if got := hookSays(t, before+c.cmd, inRow); got != want {
					t.Errorf("%q, in a row %v: %q, the plain command gets %q", before+c.cmd, inRow, got, want)
				}
			}
		}
	}
}
