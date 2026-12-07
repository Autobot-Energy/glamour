package ansi

import (
	"slices"
	"sort"
	"strings"

	"charm.land/lipgloss/v2"
	xansi "github.com/charmbracelet/x/ansi"
	astext "github.com/yuin/goldmark/extension/ast"
)

// Fitted tables (Options.FittedTables) size their columns from their
// content and never split a word: a column is at least as wide as its
// longest word, and short columns stay on one line. A table that doesn't
// fit even then is stacked: one block per row, a "Header: value" line per
// cell.

// fittedColumnWidths returns the width of each column: the natural widths
// when they fit the budget; else short columns whole and the rest from their
// longest word up, in proportion to how much more they want. It returns nil
// when even the longest words don't fit.
func fittedColumnWidths(mins, maxs []int, budget int) []int {
	n := len(mins)
	if sum(maxs) <= budget {
		return slices.Clone(maxs)
	}
	if sum(mins) > budget {
		return nil
	}

	w := make([]int, n)
	free := make([]int, n)
	for j := range free {
		free[j] = j
	}
	b := budget
	// A column whose whole content fits an equal share of what is left gets
	// it, so that short columns ("#", "Repo") stay whole.
	for len(free) > 0 {
		share := float64(b) / float64(len(free))
		byMax := slices.Clone(free)
		sort.SliceStable(byMax, func(a, c int) bool { return maxs[byMax[a]] < maxs[byMax[c]] })
		pick := -1
		for _, j := range byMax {
			if float64(maxs[j]) > share {
				continue
			}
			rest := 0
			for _, k := range free {
				if k != j {
					rest += mins[k]
				}
			}
			if b-maxs[j] >= rest {
				pick = j
				break
			}
		}
		if pick < 0 {
			break
		}
		w[pick], b = maxs[pick], b-maxs[pick]
		free = slices.DeleteFunc(free, func(j int) bool { return j == pick })
	}
	if len(free) == 0 {
		return w
	}

	extra := b
	want := map[int]int{}
	total := 0
	for _, j := range free {
		extra -= mins[j]
		want[j] = maxs[j] - mins[j]
		total += want[j]
	}
	if total == 0 {
		total = 1
	}
	left := b
	for _, j := range free {
		w[j] = mins[j] + min(want[j], extra*want[j]/total)
		left -= w[j]
	}
	// Hand out what rounding left over, to the columns furthest from their
	// natural width.
	sort.SliceStable(free, func(a, c int) bool {
		ja, jc := free[a], free[c]
		return want[ja]-(w[ja]-mins[ja]) > want[jc]-(w[jc]-mins[jc])
	})
	for _, j := range free {
		if left <= 0 {
			break
		}
		if w[j] < maxs[j] {
			w[j]++
			left--
		}
	}
	return w
}

func sum(xs []int) int {
	s := 0
	for _, x := range xs {
		s += x
	}
	return s
}

// cellSizes returns the widths of a cell's longest line and longest word.
func cellSizes(cell string) (longestLine, longestWord int) {
	for _, line := range strings.Split(xansi.Strip(cell), "\n") {
		longestLine = max(longestLine, xansi.StringWidth(line))
		for _, word := range strings.Fields(line) {
			longestWord = max(longestWord, xansi.StringWidth(word))
		}
	}
	return max(longestLine, 1), max(longestWord, 1)
}

// renderFitted draws the table's header and rows in width columns.
func (e *TableElement) renderFitted(ctx RenderContext, header []string, rows [][]string, width int) string {
	n := len(header)
	if n == 0 {
		return ""
	}
	for i, r := range rows {
		if len(r) < n {
			rows[i] = append(r, make([]string, n-len(r))...)
		}
	}

	mins, maxs := make([]int, n), make([]int, n)
	for j := range n {
		maxs[j], mins[j] = cellSizes(header[j])
		for _, r := range rows {
			l, w := cellSizes(r[j])
			maxs[j], mins[j] = max(maxs[j], l), max(mins[j], w)
		}
	}

	// A space on either side of each cell, a separator between columns.
	budget := width - (n - 1) - 2*n
	widths := fittedColumnWidths(mins, maxs, budget)
	if widths == nil {
		return e.renderStacked(header, rows, width)
	}

	rules := ctx.options.Styles.Table
	column, row, center := "│", "─", "┼"
	if rules.ColumnSeparator != nil {
		column = *rules.ColumnSeparator
	}
	if rules.RowSeparator != nil {
		row = *rules.RowSeparator
	}
	if rules.CenterSeparator != nil {
		center = *rules.CenterSeparator
	}
	border := lipgloss.NewStyle()
	if rules.BorderColor != nil {
		border = border.Foreground(lipgloss.Color(*rules.BorderColor))
	}
	column, center = border.Render(column), border.Render(center)

	wrapped := func(cells []string) ([][]string, int) {
		lines := make([][]string, n)
		height := 1
		for j, c := range cells {
			lines[j] = strings.Split(wrapWords(c, widths[j]), "\n")
			height = max(height, len(lines[j]))
		}
		return lines, height
	}
	var out strings.Builder
	writeRow := func(cells []string) {
		lines, height := wrapped(cells)
		for l := range height {
			for j := range n {
				if j > 0 {
					out.WriteString(column)
				}
				var s string
				if l < len(lines[j]) {
					s = lines[j][l]
				}
				out.WriteString(" " + e.align(s, widths[j], j) + " ")
			}
			out.WriteString("\n")
		}
	}

	writeRow(header)
	segments := make([]string, n)
	for j, w := range widths {
		segments[j] = border.Render(strings.Repeat(row, w+2))
	}
	out.WriteString(strings.Join(segments, center) + "\n")

	// When a row wraps, rows are parted by a gap that keeps the column
	// separators.
	wraps := false
	for _, r := range rows {
		if _, h := wrapped(r); h > 1 {
			wraps = true
			break
		}
	}
	for i, r := range rows {
		if wraps && i > 0 {
			for j, w := range widths {
				if j > 0 {
					out.WriteString(column)
				}
				out.WriteString(strings.Repeat(" ", w+2))
			}
			out.WriteString("\n")
		}
		writeRow(r)
	}
	return out.String()
}

// nonBreakingHyphen stands in for "-" while a cell is wrapped: the wrapper
// breaks lines after any hyphen, which would split words such as
// "api-gateway-production".
const nonBreakingHyphen = "\u2011"

// wrapWords wraps s at width, breaking lines at spaces only, and keeps its
// styles and hyperlinks on every line.
func wrapWords(s string, width int) string {
	s = strings.ReplaceAll(s, "-", nonBreakingHyphen)
	return strings.ReplaceAll(lipgloss.Wrap(s, width, ""), nonBreakingHyphen, "-")
}

// align pads s to width w, as the column's alignment says.
func (e *TableElement) align(s string, w, col int) string {
	gap := max(0, w-xansi.StringWidth(s))
	var a astext.Alignment
	if col < len(e.table.Alignments) {
		a = e.table.Alignments[col]
	}
	switch a {
	case astext.AlignRight:
		return strings.Repeat(" ", gap) + s
	case astext.AlignCenter:
		return strings.Repeat(" ", gap/2) + s + strings.Repeat(" ", gap-gap/2)
	case astext.AlignLeft, astext.AlignNone:
		return s + strings.Repeat(" ", gap)
	default:
		return s + strings.Repeat(" ", gap)
	}
}

// renderStacked draws a table too wide for its columns as one block per
// row, a "Header: value" line per non-empty cell. Only a single word longer
// than the line is split.
func (e *TableElement) renderStacked(header []string, rows [][]string, width int) string {
	var out strings.Builder
	for i, r := range rows {
		if i > 0 {
			out.WriteString("\n")
		}
		for j, c := range r {
			if strings.TrimSpace(xansi.Strip(c)) == "" {
				continue
			}
			var h string
			if j < len(header) {
				h = header[j] + ": "
			}
			out.WriteString(lipgloss.Wrap(h+c, width, "") + "\n")
		}
	}
	return out.String()
}
