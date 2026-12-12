// Package imageref holds the pattern of an image reference, shared by what finds attachments and what highlights markdown.
package imageref

import "regexp"

// Pattern matches `![label](target)` on one line, capturing the label then the target.
var Pattern = regexp.MustCompile(`!\[([^\[\]\n]*)\]\(([^()\n]+)\)`)
