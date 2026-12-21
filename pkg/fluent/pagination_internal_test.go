// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"strconv"
	"strings"
	"testing"
)

func paginationRangeString(items []paginationItem) string {
	parts := make([]string, len(items))
	for i, item := range items {
		if item.ellipsis {
			parts[i] = "…"
		} else {
			parts[i] = strconv.Itoa(item.page)
		}
	}
	return strings.Join(parts, " ")
}

func TestPaginationRangeAlgorithm(t *testing.T) {
	for _, tc := range []struct {
		name     string
		count    int
		current  int
		siblings int
		want     string
	}{
		{"single page", 1, 1, 1, "1"},
		{"two pages", 2, 1, 1, "1 2"},
		{"all fit", 5, 3, 1, "1 2 3 4 5"},
		{"first page", 10, 1, 1, "1 2 3 … 10"},
		{"second page", 10, 2, 1, "1 2 3 … 10"},
		{"middle", 10, 5, 1, "1 … 4 5 6 … 10"},
		{"second to last", 10, 9, 1, "1 … 8 9 10"},
		{"last page", 10, 10, 1, "1 … 8 9 10"},
		{"no siblings first", 10, 1, 0, "1 … 10"},
		{"no siblings middle", 10, 5, 0, "1 … 5 … 10"},
		{"no siblings last", 10, 10, 0, "1 … 10"},
		{"two siblings", 20, 10, 2, "1 … 8 9 10 11 12 … 20"},
		{"two siblings edge", 20, 1, 2, "1 2 3 4 5 … 20"},
		{"clamps low current", 10, -4, 1, "1 2 3 … 10"},
		{"clamps high current", 10, 99, 1, "1 … 8 9 10"},
		{"clamps low count", 0, 4, 1, "1"},
		{"clamps negative siblings", 10, 5, -3, "1 … 5 … 10"},
	} {
		got := paginationRange(tc.count, tc.current, tc.siblings)
		if s := paginationRangeString(got); s != tc.want {
			t.Errorf("%s: range(%d,%d,%d) = %q, want %q", tc.name, tc.count, tc.current, tc.siblings, s, tc.want)
		}
	}
}
