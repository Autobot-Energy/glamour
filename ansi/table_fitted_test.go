package ansi

import (
	"slices"
	"testing"
)

func TestFittedColumnWidths(t *testing.T) {
	for _, tc := range []struct {
		mins, maxs []int
		budget     int
		want       []int
	}{
		{[]int{1, 4}, []int{1, 4}, 10, []int{1, 4}},            // fits whole
		{[]int{1, 7, 9}, []int{1, 7, 80}, 40, []int{1, 7, 32}}, // short columns whole
		{[]int{10, 10}, []int{50, 50}, 30, []int{15, 15}},      // shared out
		{[]int{30, 30}, []int{50, 50}, 50, nil},                // too wide: stacked
	} {
		if got := fittedColumnWidths(tc.mins, tc.maxs, tc.budget); !slices.Equal(got, tc.want) {
			t.Errorf("fittedColumnWidths(%v, %v, %d) = %v, want %v", tc.mins, tc.maxs, tc.budget, got, tc.want)
		}
	}
}
