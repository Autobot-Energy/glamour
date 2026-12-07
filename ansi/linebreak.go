package ansi

import (
	"bytes"
	"strings"

	"github.com/yuin/goldmark/ast"
)

// keptLineBreak marks a line break inside a paragraph that stays a line
// break when the paragraph's soft-wrapped source lines are joined into one.
// It is a private-use character, replaced by "\n" once the paragraph's text
// is complete.
const keptLineBreak = ""

// bulletChars are characters that start a list item in hand-written text,
// though Markdown doesn't treat them as list markers. A source line starting
// with one of them stays on a line of its own.
var bulletChars = []string{"•", "◦", "▪"}

// startsWithBullet reports whether the text of node, the inline that
// follows a soft line break, starts with a bullet character and a space.
func startsWithBullet(node ast.Node, source []byte) bool {
	t, ok := node.(*ast.Text)
	if !ok {
		return false
	}
	s := strings.TrimLeft(string(t.Segment.Value(source)), " \t")
	for _, b := range bulletChars {
		if rest, ok := strings.CutPrefix(s, b); ok {
			return rest == "" || strings.HasPrefix(rest, " ")
		}
	}
	return false
}

// ResolveKeptLineBreaks turns the kept line breaks left in rendered output,
// i.e. those outside paragraphs, such as in list items, into line breaks.
func ResolveKeptLineBreaks(b []byte) []byte {
	return bytes.ReplaceAll(b, []byte(keptLineBreak), []byte("\n"))
}
