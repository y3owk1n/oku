// Package status tells the user what oku is waiting for. On a terminal it keeps
// one line per package that is installing, and redraws them. Anywhere else it prints a
// line when a wait starts.
package status

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path"
	"slices"
	"strings"
	"sync"
	"time"

	"golang.org/x/term"

	"github.com/y3owk1n/oku/internal/ui"
)

const (
	frames   = "⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏"
	interval = 100 * time.Millisecond
	// grace is how long a wait runs before a terminal shows it. A lookup that
	// a cache answers ends sooner, and its line would only flash.
	grace = 200 * time.Millisecond
	// idleGrace is how long an Idle wait runs before a terminal shows it. A
	// request that answers at once draws nothing.
	idleGrace = time.Second
	// clearLine returns to the first column and erases the line.
	clearLine = "\r\x1b[2K"
	// upLine moves the cursor one line up and erases that line.
	upLine = "\x1b[1A\x1b[2K"
	// maxLines caps the redrawn lines, so a wide sync does not scroll the
	// terminal. The last line then counts the rest.
	maxLines = 8
)

// Reporter shows the waits of one command.
type Reporter struct {
	mu    sync.Mutex
	out   io.Writer
	live  bool
	style ui.Style
	width func() int
	tasks []*task
	stop  chan struct{}
	done  chan struct{}
	frame int
	// drawn counts the lines on the terminal from the last draw.
	drawn int
	// shownScopes holds the scopes a draw showed. Their next waits show at once,
	// so a package keeps its line from one wait to the next.
	shownScopes map[string]bool
	// paused stops the redraw while another program uses the terminal, or
	// while oku asks the user something. held is what the line writers got
	// meanwhile, which the resume writes out below the answer.
	paused bool
	held   []byte
	// prompt lets one pause at a time hold the terminal, so two packages that
	// need approval ask one after the other.
	prompt sync.Mutex
}

type task struct {
	text string
	// scope is the key of the Scope of the context that started the wait.
	scope   string
	started time.Time
	// read and total count the bytes of a download. total is -1 when unknown.
	read, total int64
	// idle marks a wait that shows only while its scope has no other wait.
	idle bool
}

// New returns a reporter that writes to out. It redraws a line when out is a
// terminal that understands escape codes.
func New(out io.Writer) *Reporter {
	r := &Reporter{out: out, style: ui.For(out)}

	file, ok := out.(*os.File)
	if ok && term.IsTerminal(int(file.Fd())) && os.Getenv("TERM") != "dumb" {
		r.live = true
		r.width = func() int {
			width, _, err := term.GetSize(int(file.Fd()))
			if err != nil || width <= 0 {
				return 80
			}

			return width
		}
	}

	return r
}

type reporterKey struct{}

type scopeKey struct{}

// scope names the package a wait belongs to. key stays the same once set, so
// the package's waits share one line while label changes, such as from "jq"
// to "jq 1.8.2".
type scope struct{ key, label string }

// With returns a context that carries r.
func With(ctx context.Context, r *Reporter) context.Context {
	return context.WithValue(ctx, reporterKey{}, r)
}

// Scope returns a context whose waits Start shows as "name: wait". Inside
// another scope the waits keep the line of the outer one.
func Scope(ctx context.Context, name string) context.Context {
	key := name
	if outer, ok := ctx.Value(scopeKey{}).(scope); ok {
		key = outer.key
	}

	return context.WithValue(ctx, scopeKey{}, scope{key: key, label: name})
}

// Start shows a wait until the caller calls the returned function. A wait that
// starts inside another one replaces it until it ends.
func Start(ctx context.Context, format string, args ...any) func() {
	return begin(ctx, false, format, args...)
}

// Idle shows a wait that no Start wait names, such as a request to a host.
// Only a terminal shows it, once it has run for a second, and only while its
// scope has no Start wait running.
func Idle(ctx context.Context, format string, args ...any) func() {
	return begin(ctx, true, format, args...)
}

func begin(ctx context.Context, idle bool, format string, args ...any) func() {
	// An idle wait is a request, which the trace has a line for already.
	traced := func(string) {}
	if !idle {
		traced = Trace(ctx, "wait "+format, args...)
	}

	r, _ := ctx.Value(reporterKey{}).(*Reporter)
	if r == nil || idle && !r.live {
		return func() { traced("") }
	}

	text := fmt.Sprintf(format, args...)

	own, _ := ctx.Value(scopeKey{}).(scope)
	if own.label != "" {
		text = own.label + ": " + text
	}

	text = ui.Line(text)

	stop := r.start(text, own.key, idle)

	return func() {
		stop()
		traced("")
	}
}

// Reader adds the bytes read from in to the innermost wait of ctx, which has read
// bytes already. total is the expected size, or -1. Packages install in parallel, so the wait is the newest
// one with the Scope of ctx.
func Reader(ctx context.Context, in io.Reader, read, total int64) io.Reader {
	r, _ := ctx.Value(reporterKey{}).(*Reporter)
	if r == nil || !r.live {
		return in
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	own, _ := ctx.Value(scopeKey{}).(scope)

	for _, t := range slices.Backward(r.tasks) {
		if t.scope == own.key && !t.idle {
			t.read, t.total = read, total

			return &countingReader{in: in, r: r, t: t}
		}
	}

	return in
}

// Writer returns a writer for output that may arrive during a wait, such as a
// build log. It keeps that output off the redrawn line.
func Writer(ctx context.Context, out io.Writer) io.Writer {
	r, _ := ctx.Value(reporterKey{}).(*Reporter)
	if r == nil || !r.live {
		return out
	}

	return &lineWriter{r: r, out: out}
}

// Pause hides the redrawn lines until the caller calls the returned function,
// so that oku or another program can ask the user something. Output that the
// other packages send through Writer meanwhile waits, and appears below the
// answer. A second Pause waits for the first to end.
func Pause(ctx context.Context) func() {
	r, _ := ctx.Value(reporterKey{}).(*Reporter)
	if r == nil {
		return func() {}
	}

	return r.pause()
}

func (r *Reporter) pause() func() {
	r.prompt.Lock()

	if !r.live {
		return r.prompt.Unlock
	}

	r.mu.Lock()
	r.paused = true
	r.clear()
	r.mu.Unlock()

	return func() {
		r.mu.Lock()
		r.paused = false

		if len(r.held) > 0 {
			_, _ = r.out.Write(r.held)
			r.held = nil
		}

		r.draw()
		r.mu.Unlock()
		r.prompt.Unlock()
	}
}

func (r *Reporter) start(text, scope string, idle bool) func() {
	t := &task{text: text, scope: scope, started: time.Now(), total: -1, idle: idle}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.tasks = append(r.tasks, t)

	if !r.live {
		fmt.Fprintln(r.out, text)
	} else if len(r.tasks) == 1 {
		r.stop, r.done = make(chan struct{}), make(chan struct{})

		go r.spin(r.stop, r.done)
	}

	return func() { r.end(t) }
}

func (r *Reporter) end(t *task) {
	r.mu.Lock()

	for i, other := range r.tasks {
		if other == t {
			r.tasks = append(r.tasks[:i], r.tasks[i+1:]...)

			break
		}
	}

	if !r.live || len(r.tasks) > 0 {
		r.mu.Unlock()

		return
	}

	stop, done := r.stop, r.done
	r.mu.Unlock()

	close(stop)
	<-done

	r.mu.Lock()
	r.clear()
	r.mu.Unlock()
}

// clear erases the drawn lines. The caller holds mu.
func (r *Reporter) clear() {
	if r.drawn == 0 {
		return
	}

	fmt.Fprint(r.out, clearLine+strings.Repeat(upLine, r.drawn-1))
	r.drawn = 0
}

func (r *Reporter) spin(stop, done chan struct{}) {
	defer close(done)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			r.mu.Lock()
			r.frame++
			r.draw()
			r.mu.Unlock()
		}
	}
}

// draw writes one line per scope, each with the innermost wait of that scope,
// and one for the waits with no scope. A scope shows once its outermost wait
// has run for grace. An Idle wait shows only in a scope with no other wait,
// once it has run for idleGrace. The caller holds mu.
func (r *Reporter) draw() {
	r.clear()

	if len(r.tasks) == 0 || r.paused {
		return
	}

	// outer and inner are the first and the last Start wait of a scope.
	type waits struct{ outer, inner, idle *task }

	var (
		scopes []string
		of     = map[string]*waits{}
	)

	for _, t := range r.tasks {
		w := of[t.scope]
		if w == nil {
			w = &waits{}
			of[t.scope] = w
			scopes = append(scopes, t.scope)
		}

		switch {
		case t.idle:
			w.idle = t
		case w.outer == nil:
			w.outer, w.inner = t, t
		default:
			w.inner = t
		}
	}

	var shown []*task

	for _, key := range scopes {
		w := of[key]

		switch {
		case w.outer == nil && time.Since(w.idle.started) < idleGrace:
			continue
		case w.outer == nil:
			shown = append(shown, w.idle)
		case !r.shownScopes[key] && time.Since(w.outer.started) < grace:
			continue
		default:
			shown = append(shown, w.inner)
		}

		if r.shownScopes == nil {
			r.shownScopes = map[string]bool{}
		}

		r.shownScopes[key] = true
	}

	spinner := r.style.Accent(string([]rune(frames)[r.frame%len([]rune(frames))]))
	lines := make([]string, 0, maxLines)

	for i, t := range shown {
		if i == maxLines-1 && len(shown) > maxLines {
			lines = append(lines, spinner+" "+r.style.Dim(fmt.Sprintf("and %d more", len(shown)-i)))

			break
		}

		lines = append(lines, spinner+" "+r.line(t))
	}

	fmt.Fprint(r.out, strings.Join(lines, "\n"))
	r.drawn = len(lines)
}

// line renders one wait, cut to the terminal's width. A URL shows as the file
// it names, and a download with a known size says how far it got.
func (r *Reporter) line(t *task) string {
	tail := ""

	switch {
	case t.total > 0:
		tail = fmt.Sprintf(
			" %s of %s, %d%%", Size(t.read), Size(t.total), min(100, t.read*100/t.total),
		)
	case t.read > 0:
		tail = " " + Size(t.read)
	}

	if elapsed := time.Since(t.started); elapsed >= time.Second {
		tail += " " + elapsed.Truncate(time.Second).String()
	}

	words := strings.Fields(t.text)
	for i, word := range words {
		if strings.Contains(word, "://") {
			words[i] = path.Base(word)
		}
	}

	// The spinner and its space take two columns, and a full line would wrap.
	room := max(r.width()-3-len(tail), 10)
	text := []rune(strings.Join(words, " "))

	// The end of a file name tells packages apart, so the cut takes the middle.
	if len(text) > room {
		head := (room - 1) / 2
		text = append(append(text[:head:head], '…'), text[len(text)-(room-1-head):]...)
	}

	return string(text) + r.style.Dim(tail)
}

type countingReader struct {
	in io.Reader
	r  *Reporter
	t  *task
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.in.Read(p)

	c.r.mu.Lock()
	c.t.read += int64(n)
	c.r.mu.Unlock()

	return n, err
}

// lineWriter passes on whole lines only, because the next redraw would erase
// the start of a line. While the reporter is paused for a question, the lines
// wait in the reporter, so that nothing writes over the question.
type lineWriter struct {
	r       *Reporter
	out     io.Writer
	pending []byte
}

func (w *lineWriter) Write(p []byte) (int, error) {
	w.r.mu.Lock()
	defer w.r.mu.Unlock()

	w.pending = append(w.pending, p...)

	end := bytes.LastIndexByte(w.pending, '\n') + 1
	if end == 0 {
		return len(p), nil
	}

	lines := w.pending[:end]
	w.pending = w.pending[end:]

	if w.r.paused {
		w.r.held = append(w.r.held, lines...)

		return len(p), nil
	}

	w.r.clear()

	_, err := w.out.Write(lines)

	w.r.draw()

	return len(p), err
}

// Size formats a byte count, such as "1.5 MiB".
func Size(n int64) string {
	const unit = 1024

	if n < unit {
		return fmt.Sprintf("%d B", n)
	}

	value, suffix := float64(n)/unit, "KiB"
	for _, next := range []string{"MiB", "GiB", "TiB"} {
		if value < unit {
			break
		}

		value, suffix = value/unit, next
	}

	return fmt.Sprintf("%.1f %s", value, suffix)
}
