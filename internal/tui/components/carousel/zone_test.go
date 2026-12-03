package carousel

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	zone "github.com/lrstanley/bubblezone/v2"
	"github.com/stretchr/testify/require"
)

func TestItemAtFindsTheClickedItem(t *testing.T) {
	zone.NewGlobal()
	m := NewModel(
		WithItems([]string{"Overview", "Activity", "Commits"}),
		WithWidth(60),
		WithZonePrefix("test-tab-"),
	)
	view := zone.Scan(m.View())
	plain := ansi.Strip(view)
	col := func(item string) int {
		for i := 0; i+len(item) <= len(plain); i++ {
			if plain[i:i+len(item)] == item {
				return i
			}
		}
		t.Fatalf("%q not in %q", item, plain)
		return 0
	}

	click := func(x int) tea.MouseClickMsg {
		return tea.MouseClickMsg{X: x, Y: 0, Button: tea.MouseLeft}
	}
	require.Eventually(t, func() bool {
		i, ok := m.ItemAt(click(col("Activity") + 1))
		return ok && i == 1
	}, time.Second, 10*time.Millisecond)

	i, ok := m.ItemAt(click(col("Commits")))
	require.True(t, ok)
	require.Equal(t, 2, i)

	_, ok = NewModel(WithItems([]string{"a"})).ItemAt(click(0))
	require.False(t, ok, "a carousel without a zone prefix has no clickable items")
}
