package glamour

import (
	"strings"
	"testing"

	"charm.land/glamour/v2/ansi"
)

func TestLinkRewriter(t *testing.T) {
	r, err := NewTermRenderer(
		WithHyperlinkMode(ansi.HyperlinkModeInline),
		WithBaseURL("file:///docs/"),
		WithLinkRewriter(func(link string) string {
			if strings.HasPrefix(link, "file://") {
				return "partner://show?path=" + strings.TrimPrefix(link, "file://")
			}
			return link
		}),
	)
	if err != nil {
		t.Fatal(err)
	}
	out, err := r.Render("[local](notes.md) and [web](https://charm.land)")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "partner://show?path=/docs/notes.md") {
		t.Errorf("expected the local link rewritten, got %q", out)
	}
	if !strings.Contains(out, "\x1b]8;id=") || !strings.Contains(out, ";https://charm.land\x07") {
		t.Errorf("expected the web link as is, got %q", out)
	}
}
