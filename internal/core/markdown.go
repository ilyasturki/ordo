package core

import (
	"encoding/json"

	"github.com/ilyasturki/ordo/internal/markdown"
)

// The markdown calls are stateless and answer JSON with UTF-16 offsets, the unit Kotlin and JS count in.

// Tokenize answers markdown.Doc.
func Tokenize(text string) string {
	doc := markdown.Tokenize(text)
	doc.InUTF16(markdown.NewUnits(text))
	return marshal(doc)
}

// Render answers markdown.Rendered.
func Render(text string) string {
	r := markdown.Render(text)
	r.InUTF16()
	return marshal(r)
}

// Counts answers the checkboxes {"done","total"}.
func Counts(text string) string {
	done, total := markdown.Counts(text)
	return marshal(map[string]int{"done": done, "total": total})
}

// MarkdownEdit answers markdown.Edit for the helper op names, on the selection [start, end).
func MarkdownEdit(op, text string, start, end int, arg string) string {
	return marshal(markdown.Apply(op, text, start, end, arg, true))
}

func marshal(v any) string {
	raw, _ := json.Marshal(v)
	return string(raw)
}
