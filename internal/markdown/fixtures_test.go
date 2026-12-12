package markdown

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

var update = flag.Bool("update", false, "rewrite the fixtures' expected output")

const fixtureDir = "../../testdata/markdown"

type tokenizeCase struct {
	Name     string    `json:"name"`
	Text     string    `json:"text"`
	Doc      *Doc      `json:"doc,omitempty"`
	Rendered *Rendered `json:"rendered,omitempty"`
	Done     *int      `json:"done,omitempty"`
	Total    *int      `json:"total,omitempty"`
}

type editCase struct {
	Name   string `json:"name"`
	Op     string `json:"op"`
	Arg    string `json:"arg,omitempty"`
	Text   string `json:"text"`
	Start  int    `json:"start"`
	End    int    `json:"end"`
	Result *Edit  `json:"result,omitempty"`
}

func tokenizeFixture(text string) tokenizeCase {
	doc := Tokenize(text)
	doc.InUTF16(NewUnits(text))
	r := Render(text)
	r.InUTF16()
	d, t := Counts(text)
	return tokenizeCase{Text: text, Doc: &doc, Rendered: &r, Done: &d, Total: &t}
}

func fixture[T any](t *testing.T, file string, fill func(*T)) {
	t.Helper()
	path := filepath.Join(fixtureDir, file)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cases []T
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	if *update {
		for i := range cases {
			fill(&cases[i])
		}
		out, _ := json.MarshalIndent(cases, "", "  ")
		if err := os.WriteFile(path, append(out, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	for _, c := range cases {
		want := c
		got := c
		fill(&got)
		if !reflect.DeepEqual(canon(t, want), canon(t, got)) {
			t.Errorf("%s differs from its fixture; rerun with -update and read the diff", file)
			return
		}
	}
}

func canon(t *testing.T, v any) any {
	t.Helper()
	raw, _ := json.Marshal(v)
	var out any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestTokenizeFixtures(t *testing.T) {
	fixture(t, "tokenize.json", func(c *tokenizeCase) {
		name := c.Name
		*c = tokenizeFixture(c.Text)
		c.Name = name
	})
}

func TestEditFixtures(t *testing.T) {
	fixture(t, "edit.json", func(c *editCase) {
		e := Apply(c.Op, c.Text, c.Start, c.End, c.Arg, true)
		c.Result = &e
	})
}
