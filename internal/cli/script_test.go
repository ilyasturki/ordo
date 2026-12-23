package cli

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/ilyasturki/ordo/internal/data"
	"github.com/ilyasturki/ordo/internal/domain"
)

var updateScripts = flag.Bool("update", false, "rewrite the output sections of testdata/script/*.txtar")

// envRunMain makes the test binary act as `ordo`, so scripts run the real main.
const envRunMain = "ORDO_TEST_MAIN"

// TestScript runs each testdata/script/*.txtar as a shell session on a data
// dir of its own. See docs/testing.md for the commands.
func TestScript(t *testing.T) {
	for _, file := range scriptFiles(t) {
		t.Run(strings.TrimSuffix(filepath.Base(file), ".txtar"), func(t *testing.T) {
			t.Parallel()
			runScript(t, file)
		})
	}
}

func scriptFiles(t *testing.T) []string {
	files, err := filepath.Glob("testdata/script/*.txtar")
	if err != nil || len(files) == 0 {
		t.Fatalf("no scripts in testdata/script: %v", err)
	}
	return files
}

type section struct{ name, data string }

type archive struct {
	comment string
	files   []section
}

func parseArchive(raw string) archive {
	var ar archive
	var cur *section
	for _, line := range strings.SplitAfter(raw, "\n") {
		trimmed := strings.TrimSuffix(line, "\n")
		if strings.HasPrefix(trimmed, "-- ") && strings.HasSuffix(trimmed, " --") && len(trimmed) > 6 {
			ar.files = append(ar.files, section{name: trimmed[3 : len(trimmed)-3]})
			cur = &ar.files[len(ar.files)-1]
			continue
		}
		if cur == nil {
			ar.comment += line
		} else {
			cur.data += line
		}
	}
	return ar
}

func (ar archive) format() string {
	var b strings.Builder
	b.WriteString(ar.comment)
	for _, f := range ar.files {
		fmt.Fprintf(&b, "-- %s --\n%s", f.name, f.data)
		if f.data != "" && !strings.HasSuffix(f.data, "\n") {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

// splitLine splits a script line as a shell would: 'single' quotes keep their
// bytes, "double" quotes take Go's escapes.
func splitLine(line string) ([]string, error) {
	var args []string
	for i := 0; i < len(line); {
		if line[i] == ' ' || line[i] == '\t' {
			i++
			continue
		}
		var word strings.Builder
		for i < len(line) && line[i] != ' ' && line[i] != '\t' {
			switch line[i] {
			case '\'':
				end := strings.IndexByte(line[i+1:], '\'')
				if end < 0 {
					return nil, errors.New("unterminated '")
				}
				word.WriteString(line[i+1 : i+1+end])
				i += end + 2
			case '"':
				quoted, err := strconv.QuotedPrefix(line[i:])
				if err != nil {
					return nil, fmt.Errorf("bad quoted string: %w", err)
				}
				s, err := strconv.Unquote(quoted)
				if err != nil {
					return nil, err
				}
				word.WriteString(s)
				i += len(quoted)
			default:
				word.WriteByte(line[i])
				i++
			}
		}
		args = append(args, word.String())
	}
	return args, nil
}

// scriptCommands lists the `ordo` argument lists a script runs.
type scriptCommand struct {
	args  []string
	fails bool
}

func scriptCommands(script string) ([]scriptCommand, error) {
	var commands []scriptCommand
	for _, line := range strings.Split(script, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		args, err := splitLine(line)
		if err != nil {
			return nil, fmt.Errorf("%q: %w", line, err)
		}
		fails := len(args) > 0 && args[0] == "!"
		for len(args) > 0 && (args[0] == "!" || args[0] == "start") {
			args = args[1:]
		}
		if len(args) > 1 && args[0] == "has" {
			args = args[2:]
		}
		if len(args) > 0 && args[0] == "ordo" {
			commands = append(commands, scriptCommand{args[1:], fails})
		}
	}
	return commands, nil
}

type scriptRun struct {
	t     *testing.T
	work  string
	cwd   string
	stdin string
	out   strings.Builder
	ids   []string
	// seeded IDs are fixed, so they stay as written.
	seeded map[string]bool
	daemon *exec.Cmd
	logs   *bytes.Buffer
}

func (r *scriptRun) dataDir() string { return filepath.Join(r.work, "data", "projects") }

func (r *scriptRun) store() *data.Store { return data.NewStore(r.dataDir()) }

func (r *scriptRun) env() []string {
	return []string{
		envRunMain + "=1",
		"ORDO_DATA_PATH=" + filepath.Join(r.work, "data"),
		"ORDO_CONFIG_PATH=" + filepath.Join(r.work, "config"),
		"ORDO_CLIPBOARD_FILE=" + filepath.Join(r.work, "clipboard"),
		"HOME=" + filepath.Join(r.work, "home"),
		"PATH=" + os.Getenv("PATH"),
		"TZ=UTC",
		"NO_COLOR=1",
	}
}

func (r *scriptRun) command(args []string) *exec.Cmd {
	cmd := exec.Command(os.Args[0], args...)
	cmd.Env = r.env()
	cmd.Dir = r.cwd
	// No controlling terminal: a command that opens the TUI fails instead of taking the developer's.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	return cmd
}

func runScript(t *testing.T, file string) {
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	ar := parseArchive(string(raw))
	work, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	r := &scriptRun{t: t, work: work, cwd: filepath.Join(work, "home"), seeded: map[string]bool{}}
	if err := os.MkdirAll(r.cwd, 0o755); err != nil {
		t.Fatal(err)
	}

	var script, want string
	for _, f := range ar.files {
		kind, arg, _ := strings.Cut(f.name, " ")
		switch {
		case f.name == "script":
			script = f.data
		case f.name == "output":
			want = f.data
		case kind == "seed" && arg != "":
			raw, err := os.ReadFile(filepath.Join("..", "..", arg))
			if err != nil {
				t.Fatal(err)
			}
			r.seed(string(raw))
		case f.name == "seed.json" || strings.HasSuffix(f.name, ".seed.json"):
			r.seed(f.data)
		case kind == "file" && arg != "":
			r.write(arg, f.data)
		default:
			t.Fatalf("unknown section -- %s --", f.name)
		}
	}
	if script == "" {
		t.Fatal("a script needs a -- script -- section")
	}

	for i, line := range strings.Split(script, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		args, err := splitLine(line)
		if err != nil {
			t.Fatalf("line %d: %v", i+1, err)
		}
		r.exec(i+1, line, args)
		if t.Failed() {
			return
		}
	}
	if r.daemon != nil {
		t.Fatal("a `start` with no `stop`")
	}

	got := r.normalise(r.out.String())
	if *updateScripts {
		out := archive{comment: ar.comment}
		for _, f := range ar.files {
			if f.name != "output" {
				out.files = append(out.files, f)
			}
		}
		out.files = append(out.files, section{"output", got})
		if err := os.WriteFile(file, []byte(out.format()), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	if got != want {
		t.Errorf("output differs (-want +got), go test ./internal/cli -run TestScript -update rewrites it:\n%s", firstDiff(want, got))
	}
}

func firstDiff(want, got string) string {
	w, g := strings.Split(want, "\n"), strings.Split(got, "\n")
	for i := 0; i < len(w) || i < len(g); i++ {
		if i >= len(w) || i >= len(g) || w[i] != g[i] {
			from := max(i-5, 0)
			return fmt.Sprintf("line %d\n-%s\n+%s", i+1,
				strings.Join(w[from:min(i+8, len(w))], "\n-"), strings.Join(g[from:min(i+8, len(g))], "\n+"))
		}
	}
	return "(no difference)"
}

func (r *scriptRun) write(path, content string) {
	full := filepath.Join(r.work, path)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

func (r *scriptRun) seed(raw string) {
	var p domain.Project
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		r.t.Fatalf("seed: %v", err)
	}
	store := r.store()
	if err := store.Ensure(); err != nil {
		r.t.Fatal(err)
	}
	if _, err := store.ImportProject(p); err != nil {
		r.t.Fatalf("seed: %v", err)
	}
	r.seeded[p.ID] = true
	for _, row := range p.Tasks {
		r.seeded[row.ID] = true
	}
}

var placeholder = regexp.MustCompile(`\{(id|short|project):([^}]*)\}`)

// expand turns {id:Title}, {short:Title} and {project:Name} into the IDs on disk, and $WORK into the work dir.
func (r *scriptRun) expand(arg string) string {
	arg = strings.ReplaceAll(arg, "$WORK", r.work)
	return placeholder.ReplaceAllStringFunc(arg, func(m string) string {
		parts := placeholder.FindStringSubmatch(m)
		projects, err := r.store().ListProjects()
		if err != nil {
			r.t.Fatal(err)
		}
		var found []string
		for _, p := range projects {
			if parts[1] == "project" {
				if p.Name == parts[2] {
					found = append(found, p.ID)
				}
				continue
			}
			for _, row := range p.Tasks {
				if row.Title == parts[2] {
					found = append(found, row.ID)
				}
			}
		}
		if len(found) != 1 {
			r.t.Fatalf("%s names %d rows", m, len(found))
		}
		if parts[1] == "short" {
			return found[0][:min(len(found[0]), shortIDLen)]
		}
		return found[0]
	})
}

func (r *scriptRun) exec(n int, line string, args []string) {
	t := r.t
	wantFail := args[0] == "!"
	if wantFail {
		args = args[1:]
	}
	need := func(count int) {
		if len(args) != count {
			t.Fatalf("line %d: %q takes %d argument(s)", n, args[0], count-1)
		}
	}
	switch args[0] {
	case "ordo":
		r.run(n, line, args[1:], wantFail)
	case "has":
		if wantFail || len(args) < 3 || args[2] != "ordo" {
			t.Fatalf("line %d: has takes a text and an ordo command", n)
		}
		before := r.out.Len()
		r.run(n, line, args[3:], false)
		printed := r.out.String()
		r.out.Reset()
		r.out.WriteString(printed[:before])
		if !strings.Contains(printed[before:], args[1]) {
			t.Errorf("line %d: no %q in:\n%s", n, args[1], printed[before:])
		}
		fmt.Fprintf(&r.out, "$ %s\n", line)
	case "stdin":
		need(2)
		r.stdin = r.expand(args[1])
	case "cd":
		need(2)
		r.cwd = filepath.Join(r.work, args[1])
		if err := os.MkdirAll(r.cwd, 0o755); err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&r.out, "$ %s\n", line)
	case "outside":
		need(3)
		r.outside(n, args[1], args[2])
		fmt.Fprintf(&r.out, "$ %s\n", line)
	case "write":
		need(3)
		r.write(args[1], r.expand(args[2]))
		fmt.Fprintf(&r.out, "$ %s\n", line)
	case "cat":
		need(2)
		raw, err := os.ReadFile(r.expand(filepath.Join("$WORK", args[1])))
		if err != nil {
			t.Fatalf("line %d: %v", n, err)
		}
		fmt.Fprintf(&r.out, "$ %s\n%s", line, ensureNewline(string(raw)))
	case "start":
		r.start(n, line, args[1:])
	case "stop":
		r.stop(n, line)
	default:
		t.Fatalf("line %d: unknown command %q", n, args[0])
	}
}

func ensureNewline(s string) string {
	if s == "" || strings.HasSuffix(s, "\n") {
		return s
	}
	return s + "\n"
}

func (r *scriptRun) outside(n int, old, title string) {
	store := r.store()
	projects, err := store.ListProjects()
	if err != nil {
		r.t.Fatal(err)
	}
	for _, p := range projects {
		for _, row := range p.Tasks {
			if row.Title != old {
				continue
			}
			if _, err := store.WithProjectLocked(p.ID, func(p *domain.Project) error {
				for i := range p.Tasks {
					if p.Tasks[i].ID == row.ID {
						p.Tasks[i].Title = title
					}
				}
				return nil
			}); err != nil {
				r.t.Fatal(err)
			}
			return
		}
	}
	r.t.Fatalf("line %d: no row %q", n, old)
}

func (r *scriptRun) run(n int, line string, args []string, wantFail bool) {
	t := r.t
	expanded := make([]string, len(args))
	for i, a := range args {
		expanded[i] = r.expand(a)
	}
	cmd := r.command(expanded)
	var stdout, stderr bytes.Buffer
	cmd.Stdin, cmd.Stdout, cmd.Stderr = strings.NewReader(r.stdin), &stdout, &stderr
	r.stdin = ""
	err := cmd.Run()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		t.Fatalf("line %d: %v", n, err)
	}
	code := cmd.ProcessState.ExitCode()
	r.collectIDs(stdout.String() + stderr.String())

	fmt.Fprintf(&r.out, "$ %s\n%s", line, ensureNewline(stdout.String()))
	for _, l := range strings.SplitAfter(ensureNewline(stderr.String()), "\n") {
		if l != "" {
			r.out.WriteString("2> " + l)
		}
	}
	if code != 0 {
		fmt.Fprintf(&r.out, "[exit %d]\n", code)
	}

	switch {
	case wantFail && code == 0:
		t.Errorf("line %d: %s succeeded:\n%s", n, line, stdout.String())
	case !wantFail && code != 0:
		t.Errorf("line %d: %s failed (%d):\n%s%s", n, line, code, stdout.String(), stderr.String())
	}
	if asksJSON(expanded) {
		body := stdout.String()
		if code != 0 {
			body = stderr.String()
		}
		if body != "" && !allJSON(body) {
			t.Errorf("line %d: %s did not answer in JSON:\n%s", n, line, body)
		}
	}
}

func asksJSON(args []string) bool {
	for _, a := range args {
		switch a {
		case "--":
			return false
		case "-j", "--json":
			return args[0] != "__complete"
		}
	}
	return false
}

// allJSON reports that s is JSON values and nothing else, but for stderr's one-line notes.
func allJSON(s string) bool {
	var kept []string
	for _, l := range strings.Split(s, "\n") {
		if !strings.HasPrefix(l, "ordo: ") {
			kept = append(kept, l)
		}
	}
	dec := json.NewDecoder(strings.NewReader(strings.Join(kept, "\n")))
	for {
		var v any
		if err := dec.Decode(&v); err != nil {
			return errors.Is(err, io.EOF)
		}
	}
}

// start runs a command that stays up, such as serve, and waits until it listens on its unix socket.
func (r *scriptRun) start(n int, line string, args []string) {
	t := r.t
	if len(args) == 0 || args[0] != "ordo" || r.daemon != nil {
		t.Fatalf("line %d: start ordo serve ..., one at a time", n)
	}
	var socket string
	expanded := make([]string, 0, len(args)-1)
	for _, a := range args[1:] {
		a = r.expand(a)
		if _, path, ok := strings.Cut(a, "unix:"); ok {
			socket = path
		}
		expanded = append(expanded, a)
	}
	r.daemon = r.command(expanded)
	r.logs = &bytes.Buffer{}
	r.daemon.Stdout, r.daemon.Stderr = r.logs, r.logs
	if err := r.daemon.Start(); err != nil {
		t.Fatal(err)
	}
	daemon := r.daemon
	t.Cleanup(func() { _ = daemon.Process.Kill() })
	for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		conn, err := net.Dial("unix", socket)
		if err == nil {
			_ = conn.Close()
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("line %d: nothing listens on %s:\n%s", n, socket, r.logs)
		}
	}
	fmt.Fprintf(&r.out, "$ %s\n", line)
}

func (r *scriptRun) stop(n int, line string) {
	if r.daemon == nil {
		r.t.Fatalf("line %d: nothing to stop", n)
	}
	_ = r.daemon.Process.Signal(syscall.SIGTERM)
	_ = r.daemon.Wait()
	fmt.Fprintf(&r.out, "$ %s\n", line)
	scan := bufio.NewScanner(r.logs)
	for scan.Scan() {
		r.out.WriteString("2> " + scan.Text() + "\n")
	}
	if code := r.daemon.ProcessState.ExitCode(); code != 0 {
		r.t.Errorf("line %d: exit %d", n, code)
	}
	r.daemon = nil
}

var (
	uuidPattern = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)
	shotPattern = regexp.MustCompile(`Screenshot \S+ \d\d\.\d\d\.\d\d`)
	pairPattern = regexp.MustCompile(`/pair/[A-Z2-7]{26}`)
	datePattern = regexp.MustCompile(`[A-Z][a-z]{2} \d{1,2}, \d{4} at \d{1,2}:\d{2} [AP]M`)
	timePattern = regexp.MustCompile(`\d{4}[-/]\d{2}[-/]\d{2}([ T]\d{2}:\d{2}(:\d{2}(\.\d+)?)?(Z|[+-]\d{2}:\d{2})?)?`)
)

// collectIDs notes the generated IDs in the order they appear, including those
// a message only shows the start of.
func (r *scriptRun) collectIDs(output string) {
	known := map[string]bool{}
	for _, id := range r.ids {
		known[id] = true
	}
	add := func(id string) {
		if !known[id] && !r.seeded[id] && uuidPattern.MatchString(id) {
			known[id] = true
			r.ids = append(r.ids, id)
		}
	}
	// By position in the output, so the numbering doesn't depend on the random IDs.
	var onDisk []string
	projects, _ := r.store().ReadableProjects()
	for _, p := range projects {
		onDisk = append(onDisk, p.ID)
		for _, row := range p.Tasks {
			onDisk = append(onDisk, row.ID)
		}
	}
	type found struct {
		at int
		id string
	}
	var all []found
	for _, at := range uuidPattern.FindAllStringIndex(output, -1) {
		all = append(all, found{at[0], output[at[0]:at[1]]})
	}
	for _, id := range onDisk {
		if len(id) >= shortIDLen {
			if at := strings.Index(output, id[:shortIDLen]); at >= 0 {
				all = append(all, found{at, id})
			}
		}
	}
	slices.SortStableFunc(all, func(a, b found) int { return a.at - b.at })
	for _, f := range all {
		add(f.id)
	}
}

func (r *scriptRun) normalise(out string) string {
	out = strings.ReplaceAll(out, r.work, "$WORK")
	for i, id := range r.ids {
		out = strings.ReplaceAll(out, id, fmt.Sprintf("{uuid:%03d}", i+1))
		out = strings.ReplaceAll(out, id[:shortIDLen], fmt.Sprintf("{id:%03d}", i+1))
	}
	out = timePattern.ReplaceAllString(out, "{time}")
	out = datePattern.ReplaceAllString(out, "{date}")
	out = pairPattern.ReplaceAllString(out, "/pair/{token}")
	out = shotPattern.ReplaceAllString(out, "Screenshot {time}")
	lines := strings.Split(out, "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " \t")
		// A section marker in a command's output would cut the golden short.
		if strings.HasPrefix(lines[i], "-- ") && strings.HasSuffix(lines[i], " --") {
			lines[i] = "\\" + lines[i]
		}
	}
	return strings.Join(lines, "\n")
}
