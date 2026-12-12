package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMarkdownCallsAnswerUTF16JSON(t *testing.T) {
	assert.JSONEq(t, `{"lines":[{"start":0,"end":8,"spans":[{"kind":"bold","start":3,"end":8,"marks":[[3,5],[6,8]]}]}]}`, Tokenize("😀 **a**"))
	assert.JSONEq(t, `{"text":"😀 a","spans":[{"kind":"bold","start":3,"end":4}]}`, Render("😀 **a**"))
	assert.JSONEq(t, `{"done":1,"total":2}`, Counts("- [x] a\n- [ ] b"))
	assert.JSONEq(t, `{"text":"- 😀\n- ","start":7,"end":7,"ok":true}`, MarkdownEdit("enter", "- 😀", 4, 4, ""))
}
