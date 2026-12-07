package glamour

import (
	"strings"
	"testing"

	xansi "github.com/charmbracelet/x/ansi"
)

// renderPlain renders md at width with the dark style and returns its lines
// without styling or trailing spaces.
func renderPlain(t *testing.T, md string, opts ...TermRendererOption) []string {
	t.Helper()
	r, err := NewTermRenderer(append([]TermRendererOption{WithStandardStyle("dark")}, opts...)...)
	if err != nil {
		t.Fatal(err)
	}
	out, err := r.Render(md)
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, l := range strings.Split(xansi.Strip(out), "\n") {
		if l = strings.TrimRight(l, " "); l != "" {
			lines = append(lines, strings.TrimSpace(l))
		}
	}
	return lines
}

func TestSoftBreaksJoinParagraphLines(t *testing.T) {
	md := "one two\nthree four\nfive six\n"
	got := renderPlain(t, md, WithWordWrap(80))
	if len(got) != 1 || got[0] != "one two three four five six" {
		t.Errorf("expected the lines joined into one, got %q", got)
	}
}

func TestSoftBreaksKeepBulletLines(t *testing.T) {
	md := "Status:\n• first item\n• second item\n  continues here\n◦ hollow\n▪ square\n"
	got := renderPlain(t, md, WithWordWrap(80))
	want := []string{"Status:", "• first item", "• second item continues here", "◦ hollow", "▪ square"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSoftBreaksKeepHardBreaks(t *testing.T) {
	got := renderPlain(t, "ends in two spaces  \nnext line\n", WithWordWrap(80))
	if len(got) != 2 {
		t.Errorf("expected the hard break kept, got %q", got)
	}
}

func TestSoftBreaksJoinListItemLines(t *testing.T) {
	got := renderPlain(t, "- an item that was\n  hard-wrapped\n- another\n", WithWordWrap(80))
	want := []string{"• an item that was hard-wrapped", "• another"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSoftBreaksPreservedNewLines(t *testing.T) {
	got := renderPlain(t, "one\ntwo\n", WithWordWrap(80), WithPreservedNewLines())
	if len(got) != 2 {
		t.Errorf("expected the source lines kept, got %q", got)
	}
}
