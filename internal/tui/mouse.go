package tui

import (
	"time"

	tea "charm.land/bubbletea/v2"
	zone "github.com/lrstanley/bubblezone/v2"

	"github.com/dlvhdr/gh-dash/v4/internal/config"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/components/prssection"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/components/section"
)

const (
	// previewZoneId names the clickable zone of the preview pane.
	previewZoneId = "preview-pane"
	// previewWheelLines is how far one wheel step scrolls the preview.
	previewWheelLines = 3
	// doubleClickInterval is the longest gap between the clicks of a double click.
	doubleClickInterval = 400 * time.Millisecond
)

// rowClick remembers the last click on a list row, to recognize a double click.
type rowClick struct {
	sectionId int
	row       int
	at        time.Time
}

// now is replaced in tests.
var now = time.Now

// isDoubleClick reports whether click follows prev on the same row soon enough
// to be the second click of a double click.
func isDoubleClick(prev, click rowClick) bool {
	return !prev.at.IsZero() &&
		prev.sectionId == click.sectionId &&
		prev.row == click.row &&
		click.at.Sub(prev.at) <= doubleClickInterval
}

// isTyping reports whether keyboard input is going to a text box, when the
// mouse may scroll but not change what the box is about.
func (m *Model) isTyping(currSection section.Section) bool {
	if currSection != nil && (currSection.IsSearchFocused() ||
		currSection.IsPromptConfirmationFocused()) {
		return true
	}
	return m.prView.IsTextInputBoxFocused() || m.issueSidebar.IsTextInputBoxFocused()
}

// onMouseWheel scrolls the preview when the pointer is over it, and moves the
// list selection when the pointer is over the list.
func (m *Model) onMouseWheel(msg tea.MouseWheelMsg, currSection section.Section) tea.Cmd {
	down := msg.Button == tea.MouseWheelDown
	if !down && msg.Button != tea.MouseWheelUp {
		return nil
	}

	if m.sidebar.IsOpen && zone.Get(previewZoneId).InBounds(msg) {
		if down {
			m.sidebar.ScrollDown(previewWheelLines)
		} else {
			m.sidebar.ScrollUp(previewWheelLines)
		}
		return nil
	}

	if currSection == nil || m.isTyping(currSection) {
		return nil
	}
	if _, overList := currSection.RowAt(msg); !overList {
		return nil
	}
	return m.moveSelection(currSection, down)
}

// moveSelection moves the list selection one row, as the down and up keys do.
func (m *Model) moveSelection(currSection section.Section, down bool) tea.Cmd {
	prevRow := currSection.CurrRow()
	var cmds []tea.Cmd
	if down {
		nextRow := currSection.NextRow()
		if prevRow != nextRow && nextRow == currSection.NumRows()-1 &&
			m.ctx.View != config.RepoView {
			cmds = append(cmds, currSection.FetchNextPageSectionRows()...)
		}
	} else {
		currSection.PrevRow()
	}
	if currSection.CurrRow() == prevRow {
		return tea.Batch(cmds...)
	}
	cmds = append(cmds, m.onViewedRowChanged())
	return tea.Batch(cmds...)
}

// onMouseClick handles a left click on a section tab, a preview tab or a list
// row. A second click on the same PR row checks the PR out. It reports whether
// the click was on one of them.
func (m *Model) onMouseClick(msg tea.MouseClickMsg, currSection section.Section) (tea.Cmd, bool) {
	if m.isTyping(currSection) {
		return nil, false
	}

	if m.ctx.View != config.RepoView {
		if id, ok := m.tabs.SectionAt(msg); ok {
			if next := m.getSectionAt(id); next != nil && id != m.currSectionId {
				m.setCurrSectionId(next.GetId())
				return m.onViewedRowChanged(), true
			}
			return nil, true
		}
	}

	if m.ctx.View == config.PRsView && m.sidebar.IsOpen && m.prView.SelectTabAt(msg) {
		return m.syncSidebar(), true
	}

	if currSection == nil {
		return nil, false
	}
	row, ok := currSection.RowAt(msg)
	if !ok {
		return nil, false
	}

	click := rowClick{sectionId: currSection.GetId(), row: row, at: now()}
	isDouble := isDoubleClick(m.lastClick, click)
	m.lastClick = click

	if isDouble {
		m.lastClick = rowClick{}
		if prs, isPRs := currSection.(*prssection.Model); isPRs && m.ctx.View == config.PRsView {
			cmd, err := prs.Checkout()
			if err != nil {
				m.ctx.Error = err
			}
			return cmd, true
		}
		return nil, true
	}

	if row == currSection.CurrRow() {
		return nil, true
	}
	currSection.SelectRow(row)
	return m.onViewedRowChanged(), true
}
