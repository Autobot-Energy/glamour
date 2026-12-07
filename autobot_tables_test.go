package glamour

import (
	"strings"
	"testing"
)

const fittedTable = `| # | Repo | Note |
|---|------|------|
| 1 | glow | The Markdown viewer, with our changes on the autobot branch, formal and long. |
| 2 | glamour | The renderer under it. |
`

func TestFittedTableNeverSplitsWords(t *testing.T) {
	lines := renderPlain(t, fittedTable, WithWordWrap(50), WithFittedTables())
	text := strings.Join(lines, "\n")
	for _, w := range []string{"glamour", "Markdown", "formal", "autobot"} {
		if !strings.Contains(text, w) {
			t.Errorf("word %q split or missing:\n%s", w, text)
		}
	}
	if !strings.HasPrefix(lines[0], "# │ Repo") {
		t.Errorf("expected short columns whole on one line, got header %q", lines[0])
	}
	for _, l := range lines {
		if len([]rune(l)) > 50 {
			t.Errorf("line wider than 50: %q", l)
		}
	}
}

func TestFittedTableStacksWhenTooWide(t *testing.T) {
	md := "| Identifier | Environment | Region |\n|---|---|---|\n| api-gateway-production | production | ap-south-1 |\n"
	lines := renderPlain(t, md, WithWordWrap(44), WithFittedTables())
	want := []string{"Identifier: api-gateway-production", "Environment: production", "Region: ap-south-1"}
	if strings.Join(lines, "|") != strings.Join(want, "|") {
		t.Errorf("got %q, want %q", lines, want)
	}
}

func TestFittedTableKeepsHyphenatedWords(t *testing.T) {
	md := "| Name | Note |\n|---|---|\n| x | runs api-gateway-production and ingest-worker-staging |\n"
	text := strings.Join(renderPlain(t, md, WithWordWrap(36), WithFittedTables()), "\n")
	for _, w := range []string{"api-gateway-production", "ingest-worker-staging"} {
		if !strings.Contains(text, w) {
			t.Errorf("word %q split:\n%s", w, text)
		}
	}
}
