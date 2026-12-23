package app

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"

	"github.com/ilyasturki/ordo/internal/clipboard"
	"github.com/ilyasturki/ordo/internal/config"
	"github.com/ilyasturki/ordo/internal/data"
	"github.com/ilyasturki/ordo/internal/domain"
)

var updateScripts = flag.Bool("update", false, "rewrite the golden sections of testdata/script/*.txtar")

var scriptClock = time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

// TestScript runs each testdata/script/*.txtar: the model newSession builds,
// on a real data dir, driven by keys. See docs/testing.md for the commands.
func TestScript(t *testing.T) {
	files, err := filepath.Glob("testdata/script/*.txtar")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no scripts in testdata/script")
	}
	for _, file := range files {
		t.Run(strings.TrimSuffix(filepath.Base(file), ".txtar"), func(t *testing.T) {
			runScript(t, file)
		})
	}
}

type scriptRun struct {
	t       *testing.T
	m       model
	dir     string
	project string
	other   string
	outside *data.Store
	line    int
	golden  map[string]string
	got     []txtarFile
	closeFn func() error
}

func runScript(t *testing.T, file string) {
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	ar := parseTxtar(raw)

	prevClock, prevNow, prevLocal, prevBlink := clockNow, domain.Now, time.Local, cursorBlinks
	clockNow = func() time.Time { return scriptClock }
	domain.Now = clockNow
	time.Local = time.UTC
	cursorBlinks = false
	t.Cleanup(func() { clockNow, domain.Now, time.Local, cursorBlinks = prevClock, prevNow, prevLocal, prevBlink })

	r := &scriptRun{t: t, dir: t.TempDir(), golden: map[string]string{}}
	var script string
	var seed, other []byte
	for _, f := range ar.files {
		switch {
		case f.name == "script":
			script = f.data
		case f.name == "other.json":
			other = []byte(f.data)
		case f.name == "seed.json":
			seed = []byte(f.data)
		case strings.HasPrefix(f.name, "seed "):
			seed, err = os.ReadFile(filepath.Join("..", "..", strings.TrimPrefix(f.name, "seed ")))
			if err != nil {
				t.Fatal(err)
			}
		default:
			r.golden[f.name] = f.data
		}
	}
	if script == "" || seed == nil {
		t.Fatal("a script needs a -- script -- section and a -- seed.json -- or -- seed <path> -- one")
	}
	r.start(seed, other)

	for i, line := range strings.Split(script, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		args, err := splitArgs(line)
		if err != nil {
			t.Fatalf("line %d: %v", i+1, err)
		}
		r.exec(i+1, line, args)
		if t.Failed() && !*updateScripts {
			return
		}
	}

	if *updateScripts {
		out := txtar{comment: ar.comment}
		for _, f := range ar.files {
			if f.name == "script" || f.name == "seed.json" || f.name == "other.json" || strings.HasPrefix(f.name, "seed ") {
				out.files = append(out.files, f)
			}
		}
		out.files = append(out.files, r.got...)
		if err := os.WriteFile(file, out.format(), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func (r *scriptRun) start(seed, other []byte) {
	t := r.t
	var p domain.Project
	if err := json.Unmarshal(seed, &p); err != nil {
		t.Fatalf("seed: %v", err)
	}
	dataDir := filepath.Join(r.dir, "projects")
	store := data.NewStore(dataDir)
	if err := store.Ensure(); err != nil {
		t.Fatal(err)
	}
	p, err := store.ImportProject(p)
	if err != nil {
		t.Fatalf("seed: %v", err)
	}
	r.project = p.ID
	r.outside = data.NewStore(dataDir)
	if other != nil {
		var q domain.Project
		if err := json.Unmarshal(other, &q); err != nil {
			t.Fatalf("other.json: %v", err)
		}
		if q, err = store.ImportProject(q); err != nil {
			t.Fatalf("other.json: %v", err)
		}
		r.other = q.ID
	}

	t.Cleanup(func() { _ = r.closeFn() })
	r.launch(80, 24)
}

func (r *scriptRun) launch(w, h int) {
	m, closeSession, err := newSession(filepath.Join(r.dir, "projects"), r.project, "", &stubConfigReader{cfg: config.DefaultConfig()}, r.dir, false, "")
	if err != nil {
		r.t.Fatal(err)
	}
	r.closeFn = closeSession
	r.m = m
	r.send(tea.WindowSizeMsg{Width: w, Height: h})
	// Frames are stripped of styles, so the cursor shows as it does without colour.
	r.send(tea.ColorProfileMsg{Profile: colorprofile.ASCII})
}

func (r *scriptRun) exec(n int, line string, args []string) {
	t := r.t
	r.line = n
	need := func(min int) {
		if len(args) < min {
			t.Fatalf("line %d: %q needs %d argument(s)", n, args[0], min-1)
		}
	}
	switch args[0] {
	case "size":
		need(3)
		w, errW := strconv.Atoi(args[1])
		h, errH := strconv.Atoi(args[2])
		if errW != nil || errH != nil {
			t.Fatalf("line %d: size W H", n)
		}
		r.send(tea.WindowSizeMsg{Width: w, Height: h})
	case "relaunch":
		w, h := r.m.ui.Screen.Width, r.m.ui.Screen.Height
		if err := r.closeFn(); err != nil {
			t.Fatalf("line %d: %v", n, err)
		}
		r.launch(w, h)
	case "keys":
		for _, k := range args[1:] {
			r.send(scriptKey(k))
		}
	case "type":
		need(2)
		for _, c := range args[1] {
			r.send(tea.KeyPressMsg{Code: c, Text: string(c)})
		}
	case "disk":
		next, _ := r.m.Update(diskTickMsg{})
		r.keep(next)
		r.settle()
	case "outside":
		need(3)
		r.outsideRetitle(n, args[1], args[2])
	case "status":
		need(2)
		if got := r.m.ui.Screen.StatusMsg; got != args[1] {
			t.Errorf("line %d: status = %q, want %q", n, got, args[1])
		}
	case "frame":
		need(2)
		r.check(n, line, r.frame())
	case "saved":
		need(2)
		r.check(n, line, r.saved(r.project))
	case "clipboard":
		need(2)
		copied, err := os.ReadFile(os.Getenv(clipboard.EnvFile))
		if err != nil {
			t.Fatalf("line %d: %v", n, err)
		}
		r.check(n, line, string(copied)+"\n")
	case "saved-other":
		need(2)
		r.check(n, line, r.saved(r.other))
	default:
		t.Fatalf("line %d: unknown command %q", n, args[0])
	}
}

func (r *scriptRun) check(n int, name, got string) {
	r.got = append(r.got, txtarFile{name: name, data: got})
	if *updateScripts {
		return
	}
	want, ok := r.golden[name]
	if !ok {
		r.t.Errorf("line %d: no -- %s -- section; run go test ./internal/app -run TestScript -update", n, name)
		return
	}
	if got != want {
		r.t.Errorf("line %d: %s differs (-want +got):\n%s", n, name, lineDiff(want, got))
	}
}

// send runs msg through Update and every command it returns, the way the program would.
func (r *scriptRun) send(msg tea.Msg) {
	next, cmd := r.m.Update(msg)
	r.keep(next)
	r.run(cmd)
	r.settle()
}

func (r *scriptRun) keep(next tea.Model) {
	switch v := next.(type) {
	case model:
		r.m = v
	case *model:
		r.m = *v
	default:
		r.t.Fatalf("Update returned %T", next)
	}
}

// run resolves commands synchronously; one that blocks (a tick, a listener) fails the script.
func (r *scriptRun) run(cmd tea.Cmd) {
	queue := []tea.Cmd{cmd}
	for steps := 0; len(queue) > 0; steps++ {
		if steps > 1000 {
			r.t.Fatalf("line %d: commands keep coming back", r.line)
		}
		c := queue[0]
		queue = queue[1:]
		if c == nil {
			continue
		}
		done := make(chan tea.Msg, 1)
		go func() { done <- c() }()
		var msg tea.Msg
		select {
		case msg = <-done:
		case <-time.After(5 * time.Second):
			r.t.Fatalf("line %d: a command blocked: the harness has no ticks or listeners", r.line)
		}
		if cmds, ok := msg.(tea.BatchMsg); ok {
			queue = append(queue, cmds...)
			continue
		}
		if v := reflect.ValueOf(msg); v.Kind() == reflect.Slice && v.Type().Elem() == reflect.TypeFor[tea.Cmd]() {
			for i := range v.Len() {
				queue = append(queue, v.Index(i).Interface().(tea.Cmd))
			}
			continue
		}
		if msg == nil {
			continue
		}
		next, more := r.m.Update(msg)
		r.keep(next)
		queue = append(queue, more)
	}
}

// settle lands the queued writes and hands a failed one to the model, as the
// saver's listener does; the listener it re-arms is dropped, like the disk tick's.
func (r *scriptRun) settle() {
	if f, ok := r.m.deps.StateManager.(interface{ Flush() }); ok {
		f.Flush()
	}
	if r.m.deps.Saver == nil {
		return
	}
	r.m.deps.Saver.Drain()
	select {
	case err, ok := <-r.m.deps.Saver.Results():
		if ok {
			next, _ := r.m.Update(saveErrMsg{err: err})
			r.keep(next)
		}
	default:
	}
}

func (r *scriptRun) outsideRetitle(n int, from, to string) {
	_, err := r.outside.WithProjectLocked(r.project, func(p *domain.Project) error {
		for ci := range p.Categories() {
			for ti := range p.Categories()[ci].Tasks {
				if p.Categories()[ci].Tasks[ti].Title == from {
					p.Categories()[ci].Tasks[ti].Title = to
					return nil
				}
			}
		}
		return fmt.Errorf("no row titled %q", from)
	})
	if err != nil {
		r.t.Fatalf("line %d: outside: %v", n, err)
	}
}

func (r *scriptRun) frame() string {
	lines := strings.Split(ansi.Strip(r.m.View().Content), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n") + "\n"
}

// saved is the project file as an outline: one line per row, a top-level note as "# name", children indented.
func (r *scriptRun) saved(id string) string {
	r.settle()
	p, err := r.outside.LoadProjectByID(id)
	if err != nil {
		r.t.Fatal(err)
	}
	var b strings.Builder
	depth := map[string]int{}
	for _, task := range p.Tasks {
		d := 0
		if task.ParentID != "" {
			d = depth[task.ParentID] + 1
		}
		depth[task.ID] = d
		if d == 0 && task.IsNote() {
			fmt.Fprintf(&b, "# %s", task.Title)
		} else {
			b.WriteString(strings.Repeat("  ", d))
			switch {
			case task.IsSeparator():
				b.WriteString(strings.TrimSpace("--- " + task.Title))
			case task.IsNote():
				b.WriteString("- " + task.Title)
			default:
				fmt.Fprintf(&b, "[%s] %s", statusMark(task.Status), task.Title)
				if task.Priority != "" {
					b.WriteString(" !" + task.Priority)
				}
			}
		}
		if task.Description != "" {
			b.WriteString(" ¶ " + strings.ReplaceAll(task.Description, "\n", " / "))
		}
		b.WriteString("\n")
	}
	return b.String()
}

func statusMark(status string) string {
	switch status {
	case domain.StatusTodo:
		return " "
	case domain.StatusInProgress:
		return "~"
	case domain.StatusCompleted:
		return "x"
	}
	return status
}

func scriptKey(k string) tea.KeyPressMsg {
	named := map[string]rune{
		"enter": tea.KeyEnter, "esc": tea.KeyEscape, "tab": tea.KeyTab, "space": tea.KeySpace,
		"backspace": tea.KeyBackspace, "up": tea.KeyUp, "down": tea.KeyDown, "left": tea.KeyLeft, "right": tea.KeyRight,
	}
	if code, ok := named[k]; ok {
		msg := tea.KeyPressMsg{Code: code}
		if k == "space" {
			msg.Text = " "
		}
		return msg
	}
	if k == "shift+tab" {
		return tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}
	}
	if k == "shift+enter" {
		return tea.KeyPressMsg{Code: tea.KeyEnter, Mod: tea.ModShift}
	}
	if rest, ok := strings.CutPrefix(k, "ctrl+"); ok {
		return tea.KeyPressMsg{Code: []rune(rest)[0], Mod: tea.ModCtrl}
	}
	if rest, ok := strings.CutPrefix(k, "alt+"); ok {
		if code, ok := named[rest]; ok {
			return tea.KeyPressMsg{Code: code, Mod: tea.ModAlt}
		}
		return tea.KeyPressMsg{Code: []rune(rest)[0], Mod: tea.ModAlt}
	}
	return tea.KeyPressMsg{Code: []rune(k)[0], Text: k}
}

// splitArgs splits on spaces, with Go-quoted strings kept whole.
func splitArgs(line string) ([]string, error) {
	var args []string
	for line = strings.TrimSpace(line); line != ""; line = strings.TrimSpace(line) {
		if line[0] == '"' {
			quoted, err := strconv.QuotedPrefix(line)
			if err != nil {
				return nil, err
			}
			arg, _ := strconv.Unquote(quoted)
			args = append(args, arg)
			line = line[len(quoted):]
			continue
		}
		end := strings.IndexByte(line, ' ')
		if end < 0 {
			end = len(line)
		}
		args = append(args, line[:end])
		line = line[end:]
	}
	return args, nil
}

func lineDiff(want, got string) string {
	w, g := strings.Split(want, "\n"), strings.Split(got, "\n")
	var b strings.Builder
	for i := range max(len(w), len(g)) {
		var wl, gl string
		if i < len(w) {
			wl = w[i]
		}
		if i < len(g) {
			gl = g[i]
		}
		if wl == gl {
			fmt.Fprintf(&b, "  %s\n", wl)
			continue
		}
		if i < len(w) {
			fmt.Fprintf(&b, "- %s\n", wl)
		}
		if i < len(g) {
			fmt.Fprintf(&b, "+ %s\n", gl)
		}
	}
	return b.String()
}

type txtarFile struct{ name, data string }

type txtar struct {
	comment string
	files   []txtarFile
}

func txtarMarker(line string) (string, bool) {
	if strings.HasPrefix(line, "-- ") && strings.HasSuffix(line, " --") && len(line) > 6 {
		return line[3 : len(line)-3], true
	}
	return "", false
}

func parseTxtar(raw []byte) txtar {
	var ar txtar
	var cur *strings.Builder
	var body []*strings.Builder
	comment := &strings.Builder{}
	cur = comment
	for _, line := range strings.SplitAfter(string(raw), "\n") {
		if name, ok := txtarMarker(strings.TrimSuffix(line, "\n")); ok {
			ar.files = append(ar.files, txtarFile{name: name})
			cur = &strings.Builder{}
			body = append(body, cur)
			continue
		}
		cur.WriteString(line)
	}
	ar.comment = comment.String()
	for i := range ar.files {
		ar.files[i].data = body[i].String()
	}
	return ar
}

func (ar txtar) format() []byte {
	var b bytes.Buffer
	b.WriteString(ar.comment)
	for _, f := range ar.files {
		fmt.Fprintf(&b, "-- %s --\n", f.name)
		b.WriteString(f.data)
		if f.data != "" && !strings.HasSuffix(f.data, "\n") {
			b.WriteString("\n")
		}
	}
	return b.Bytes()
}
