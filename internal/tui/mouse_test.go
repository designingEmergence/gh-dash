package tui

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestIsDoubleClick(t *testing.T) {
	start := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	first := rowClick{sectionId: 1, row: 2, at: start}

	tests := []struct {
		name  string
		prev  rowClick
		click rowClick
		want  bool
	}{
		{"same row soon after", first, rowClick{1, 2, start.Add(300 * time.Millisecond)}, true},
		{"same row at the limit", first, rowClick{1, 2, start.Add(doubleClickInterval)}, true},
		{"same row too late", first, rowClick{1, 2, start.Add(doubleClickInterval + time.Millisecond)}, false},
		{"another row", first, rowClick{1, 3, start.Add(100 * time.Millisecond)}, false},
		{"another section", first, rowClick{2, 2, start.Add(100 * time.Millisecond)}, false},
		{"first click ever", rowClick{}, rowClick{0, 0, start}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, isDoubleClick(tt.prev, tt.click))
		})
	}
}
