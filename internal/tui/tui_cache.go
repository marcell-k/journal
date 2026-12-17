package tui

// metricsCache holds the rendered Metrics body. Invalidated by reload().
type metricsCache struct {
	width int
	day   int // today highlight in the weekly axis changes at midnight
	out   string
	ok    bool
}

// notesCache holds per-project note state so View() skips disk I/O.
// Invalidated by reload() and after nvim exits.
type notesCache struct {
	has     map[int]bool
	preview map[int]previewEntry
}

type previewEntry struct {
	text string
	ok   bool
}

func newNotesCache() *notesCache {
	return &notesCache{
		has:     map[int]bool{},
		preview: map[int]previewEntry{},
	}
}

func (c *notesCache) hasNotes(id int) bool {
	if v, ok := c.has[id]; ok {
		return v
	}
	v := hasNotes(id)
	c.has[id] = v
	return v
}

func (c *notesCache) readPreview(id int) (string, bool) {
	if e, ok := c.preview[id]; ok {
		return e.text, e.ok
	}
	text, ok := readNotes(id, notePreviewLines)
	c.preview[id] = previewEntry{text, ok}
	return text, ok
}

func (c *notesCache) clear() {
	clear(c.has)
	clear(c.preview)
}
