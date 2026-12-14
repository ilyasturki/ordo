package components

import (
	"sync"

	"github.com/ilyasturki/ordo/internal/markdown"
)

// textMemo remembers what was built from a text, so a frame does not parse a long description again; it empties itself past maxBytes of keys.
type textMemo[V any] struct {
	mu    sync.Mutex
	m     map[string]V
	bytes int
}

const textMemoMaxBytes = 16 << 20

func (c *textMemo[V]) get(text string, build func(string) V) V {
	c.mu.Lock()
	v, ok := c.m[text]
	c.mu.Unlock()
	if ok {
		return v
	}
	v = build(text)
	c.mu.Lock()
	if c.m == nil || c.bytes > textMemoMaxBytes {
		c.m, c.bytes = map[string]V{}, 0
	}
	c.m[text] = v
	c.bytes += len(text)
	c.mu.Unlock()
	return v
}

var (
	renderedLinesMemo textMemo[[]mdRenderedLine]
	countsMemo        textMemo[[2]int]
)

func descriptionCounts(description string) (done, total int) {
	c := countsMemo.get(description, func(text string) [2]int {
		done, total := markdown.Counts(text)
		return [2]int{done, total}
	})
	return c[0], c[1]
}
