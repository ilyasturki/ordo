# Markdown in descriptions

A description stays a plain string in the file; `internal/markdown` reads it for every surface, so the TUI, the phone and the web highlight, preview and edit it alike. It is hand-written, with no markdown library, and made for text typed live: unfinished syntax stays plain text.

## Supported subset

- Headings `#`, `##`, `###` followed by a space (`####` and deeper stay text).
- Bold `**x**` or `__x__`, italic `*x*` or `_x_` (an underscore inside a word is not emphasis), strikethrough `~~x~~` (a single `~` stays text), inline code `` `x` ``. They nest, except inside code.
- Fenced code blocks between lines starting with three backticks; nothing inside is read, and one never closed runs to the end.
- Lists `- `, `* `, `+ ` and `1. `, `1) `, nested by indentation (a tab counts as four spaces), and checkboxes `- [ ]`, `- [x]`.
- Quotes `> `, and rules `---`, `***`, `___`.
- Links `[text](target)`, bare `http(s)://` URLs, and image references `![label](target)`, matched by the pattern in `internal/imageref` that attachments use.

Not supported: tables, HTML, footnotes, reference links, nested quotes, setext headings.

## Calls

`Tokenize` gives one `Line` per `\n`-separated line: its block kind, level, task state, block markers and inline spans, each with its marker ranges (`**`, `#`, `[ ]`, `](url)`) so a surface can dim them. `Render` returns the text without markers, bullets and checkboxes drawn as `•`, `☐`, `☑`, with styled spans over it. `Counts` gives the checkboxes done and in all, fenced ones left out.

The edit helpers take a text and a selection and return a text and a selection, with `ok` false when the surface should run the key's own behaviour: `enter` (continue or end a list, checkbox or quote item), `indent` and `outdent` (list items), `checkbox` (toggle, or turn a line into one), `bullet` (make the lines bullet items, or take the marker off), `bold`, `italic`, `code` and `link` (wrap or unwrap the selection or the word at the cursor), `type` (auto-close `(`, `[` and `` ` ``, wrap a selection in them, step over a closer) and `backspace` (drop an empty pair). Each surface binds its own keys.

## Offsets

The Go package counts runes. The core calls (`internal/core`: `Tokenize`, `Render`, `Counts`, `MarkdownEdit`) answer JSON in UTF-16 code units, what Kotlin and JS count in, and take the selection the same way; the phone reaches them through `native/core/ordocore` and the web through `ordoCore` in `cmd/ordo-wasm`. A 5 KB description tokenizes in about 0.1 ms (`go test -bench . ./internal/markdown`).

## Fixtures

`testdata/markdown/tokenize.json` and `edit.json` hold inputs with the expected output in UTF-16 units. The Go tests, the Kotlin `MarkdownTest` (`just native-test`) and the web `markdown.test.ts` (Vitest) all compare against them. After a deliberate change of the grammar, `go test ./internal/markdown -update` rewrites the expected output; read the diff.
