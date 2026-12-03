package listviewport

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/dlvhdr/gh-dash/v4/internal/tui/constants"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/context"
)

func TestItemAtLine(t *testing.T) {
	// 10 items, 3 lines each (2 content + separator), 9 lines on screen.
	m := NewModel(context.ProgramContext{}, constants.Dimensions{Width: 20, Height: 9},
		time.Now(), time.Now(), "PR", 10, 3)
	lines := ""
	for i := range 30 {
		if i > 0 {
			lines += "\n"
		}
		lines += "line"
	}
	m.SyncViewPort(lines)

	for line, want := range map[int]int{0: 0, 2: 0, 3: 1, 8: 2} {
		got, ok := m.ItemAtLine(line)
		require.True(t, ok, "line %d", line)
		require.Equal(t, want, got, "line %d", line)
	}
	for _, line := range []int{-1, 9} {
		_, ok := m.ItemAtLine(line)
		require.False(t, ok, "line %d is off the list", line)
	}

	// After scrolling down one item, the top line shows the second item.
	for range 3 {
		m.NextItem()
	}
	got, ok := m.ItemAtLine(0)
	require.True(t, ok)
	require.Equal(t, 1, got)

	m.SelectVisibleItem(2)
	require.Equal(t, 2, m.GetCurrItem())
	m.SelectVisibleItem(99)
	require.Equal(t, 2, m.GetCurrItem(), "an item past the end is ignored")
}

func TestItemAtLineBelowLastItem(t *testing.T) {
	m := NewModel(context.ProgramContext{}, constants.Dimensions{Width: 20, Height: 9},
		time.Now(), time.Now(), "PR", 2, 3)
	m.SyncViewPort("a\nb\nc\nd\ne\nf")
	_, ok := m.ItemAtLine(7)
	require.False(t, ok, "the empty space below the last item selects nothing")
}
