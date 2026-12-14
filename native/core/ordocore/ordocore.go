// Package ordocore is internal/core for the Android app, bound with gomobile, with JSON strings in and out.
package ordocore

import (
	"encoding/json"

	"github.com/ilyasturki/ordo/internal/core"
)

// Core is not safe for concurrent use: the app calls it from one thread.
type Core struct{ s *core.Session }

func New() *Core { return &Core{s: core.New()} }

func (c *Core) Open(raw string) (string, error) { return c.s.Open([]byte(raw)) }

// Perform answers core.Answer as JSON.
func (c *Core) Perform(pid, op string) string { return answer(c.s.Perform(pid, []byte(op))) }

// Replay answers core.Answer as JSON.
func (c *Core) Replay(pid, op string) string { return answer(c.s.Replay(pid, []byte(op))) }

// Project is "" when the project isn't held.
func (c *Core) Project(pid string) string { return string(c.s.Project(pid)) }

// SetShape picks how Project hands a project out: 5 as categories, the default, 6 as flat rows. It
// answers false for another number.
func (c *Core) SetShape(shape int) bool { return c.s.SetShape(shape) }

func (c *Core) Close(pid string) { c.s.Close(pid) }

// Tokenize answers markdown.Doc as JSON, offsets in UTF-16 code units.
func (c *Core) Tokenize(text string) string { return core.Tokenize(text) }

// Render answers markdown.Rendered as JSON.
func (c *Core) Render(text string) string { return core.Render(text) }

// Counts answers {"done","total"}, the checkboxes of text.
func (c *Core) Counts(text string) string { return core.Counts(text) }

// MarkdownEdit answers markdown.Edit as JSON for the helper op, on the UTF-16 selection [start, end).
func (c *Core) MarkdownEdit(op, text string, start, end int, arg string) string {
	return core.MarkdownEdit(op, text, start, end, arg)
}

func answer(a core.Answer) string {
	raw, _ := json.Marshal(a)
	return string(raw)
}
