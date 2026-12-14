package ui

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
)

type pickEntry struct {
	name string // shown; folders end in "/"
	path string
	dir  bool
	use  bool // the row that accepts: this folder, or the marked files
}

// picker browses folders to choose files, or one folder when dirs is set.
// Typing filters the current folder. It takes all keys while open.
type picker struct {
	dirs   bool
	dir    string
	all    []pickEntry // contents of dir, folders first
	filter string
	cursor int
	marked []string // chosen files, in the order they were marked
	err    error
}

// newPicker opens start, or the closest parent folder that exists.
func newPicker(start string, dirs bool) *picker {
	if abs, err := filepath.Abs(start); err == nil {
		start = abs
	}
	for {
		if info, err := os.Stat(start); err == nil && info.IsDir() {
			break
		}
		up := filepath.Dir(start)
		if up == start {
			break
		}
		start = up
	}
	p := &picker{dirs: dirs}
	p.open(start, "")
	return p
}

// open reads a folder. selectName puts the cursor on that entry.
func (p *picker) open(dir, selectName string) {
	items, err := os.ReadDir(dir)
	if err != nil {
		p.err = err // stay in the folder that could be read
		return
	}
	p.err = nil
	p.dir, p.filter, p.cursor, p.all = dir, "", 0, nil
	for _, it := range items {
		path := filepath.Join(dir, it.Name())
		isDir := it.IsDir()
		if it.Type()&os.ModeSymlink != 0 {
			if info, err := os.Stat(path); err == nil {
				isDir = info.IsDir()
			}
		}
		if p.dirs && !isDir {
			continue
		}
		name := it.Name()
		if isDir {
			name += "/"
		}
		p.all = append(p.all, pickEntry{name: name, path: path, dir: isDir})
	}
	sort.SliceStable(p.all, func(i, j int) bool {
		if p.all[i].dir != p.all[j].dir {
			return p.all[i].dir
		}
		return strings.ToLower(p.all[i].name) < strings.ToLower(p.all[j].name)
	})
	for i, e := range p.entries() {
		if selectName != "" && e.name == selectName+"/" {
			p.cursor = i
		}
	}
}

// entries returns the rows to show: an accept row when there is something to
// accept, then the matching contents. Hidden names show only when the filter
// starts with a dot.
func (p picker) entries() []pickEntry {
	var out []pickEntry
	if p.filter == "" {
		if p.dirs {
			out = append(out, pickEntry{name: "use this folder", path: p.dir, use: true})
		} else if len(p.marked) > 0 {
			out = append(out, pickEntry{name: "use " + plural(len(p.marked), "marked file"), use: true})
		}
	}
	q := strings.ToLower(p.filter)
	for _, e := range p.all {
		if strings.HasPrefix(e.name, ".") && !strings.HasPrefix(q, ".") {
			continue
		}
		if strings.Contains(strings.ToLower(e.name), q) {
			out = append(out, e)
		}
	}
	return out
}

func (p picker) isMarked(path string) bool {
	for _, m := range p.marked {
		if m == path {
			return true
		}
	}
	return false
}

// toggle marks or unmarks a file and keeps the cursor on it, since the accept
// row above it can appear or disappear.
func (p *picker) toggle(e pickEntry) {
	before := len(p.entries())
	if p.isMarked(e.path) {
		var rest []string
		for _, m := range p.marked {
			if m != e.path {
				rest = append(rest, m)
			}
		}
		p.marked = rest
	} else {
		p.marked = append(append([]string{}, p.marked...), e.path)
	}
	p.cursor += len(p.entries()) - before
}

// handleKey returns the picker to keep showing (nil once closed) and the
// chosen paths. Closing without a choice returns no paths.
func (p picker) handleKey(msg tea.KeyMsg) (*picker, []string) {
	list := p.entries()
	var cur pickEntry
	if p.cursor < len(list) {
		cur = list[p.cursor]
	}
	switch msg.Type {
	case tea.KeyUp:
		p.cursor = max(p.cursor-1, 0)
	case tea.KeyDown:
		p.cursor = max(min(p.cursor+1, len(list)-1), 0)
	case tea.KeyEsc:
		if p.filter == "" {
			return nil, nil
		}
		p.filter, p.cursor = "", 0
	case tea.KeyLeft:
		p.open(filepath.Dir(p.dir), filepath.Base(p.dir))
	case tea.KeyRight:
		if cur.dir {
			p.open(cur.path, "")
		}
	case tea.KeyBackspace:
		if r := []rune(p.filter); len(r) > 0 {
			p.filter, p.cursor = string(r[:len(r)-1]), 0
		} else {
			p.open(filepath.Dir(p.dir), filepath.Base(p.dir))
		}
	case tea.KeySpace:
		if !p.dirs && cur.path != "" && !cur.dir && !cur.use {
			p.toggle(cur)
		}
	case tea.KeyEnter:
		switch {
		case cur.use && p.dirs:
			return nil, []string{cur.path}
		case cur.use:
			return nil, p.marked
		case cur.dir:
			p.open(cur.path, "")
		case cur.path != "":
			if !p.isMarked(cur.path) {
				p.marked = append(append([]string{}, p.marked...), cur.path)
			}
			return nil, p.marked
		}
	case tea.KeyRunes:
		p.filter, p.cursor = p.filter+string(msg.Runes), 0
	}
	return &p, nil
}

func (p picker) view(width, height int) string {
	filter := styles.Subtitle.Render("type to filter")
	if p.filter != "" {
		filter = styles.Value.Render(p.filter)
	}
	// Keep the end of a long path: the current folder matters most.
	dir := []rune(p.dir)
	if room := max(width-1, 1); len(dir) > room {
		dir = append([]rune("…"), dir[len(dir)-room+1:]...)
	}
	lines := []string{
		styles.Label.Render(string(dir)),
		styles.Label.Render("Filter  ") + filter,
		"",
	}
	if p.err != nil {
		lines[2] = styles.Warn.Render(p.err.Error())
	}

	list := p.entries()
	start, end := window(p.cursor, len(list), height-len(lines))
	for i := start; i < end; i++ {
		e := list[i]
		mark := "  "
		if p.isMarked(e.path) {
			mark = "✓ "
		}
		if i == p.cursor {
			lines = append(lines, styles.Selected.Render("› "+mark+e.name))
			continue
		}
		style := styles.Value
		if e.use {
			style = styles.Good
		}
		lines = append(lines, "  "+style.Render(mark+e.name))
	}
	if len(list) == 0 {
		lines = append(lines, styles.Subtitle.Render("Nothing here matches."))
	}
	return fit(fitWidth(strings.Join(lines, "\n"), width), width, height)
}

func (p picker) help(k keyMap) []key.Binding {
	if p.dirs {
		return []key.Binding{k.PickOpen, k.PickUp, k.PickClose}
	}
	return []key.Binding{k.PickOpen, k.PickMark, k.PickUp, k.PickClose}
}

// splitPaths splits typed text into paths. Quotes or a backslash keep spaces
// inside a path, as in a shell.
func splitPaths(s string) []string {
	var out []string
	var cur strings.Builder
	var quote rune
	started, escaped := false, false
	for _, r := range s {
		switch {
		case escaped:
			cur.WriteRune(r)
			escaped = false
		case r == '\\' && quote != '\'':
			escaped, started = true, true
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				cur.WriteRune(r)
			}
		case r == '\'' || r == '"':
			quote, started = r, true
		case r == ' ' || r == '\t':
			if started {
				out = append(out, cur.String())
				cur.Reset()
				started = false
			}
		default:
			cur.WriteRune(r)
			started = true
		}
	}
	if started {
		out = append(out, cur.String())
	}
	return out
}

// joinPaths is the inverse of splitPaths.
func joinPaths(paths []string) string {
	out := make([]string, len(paths))
	for i, p := range paths {
		if strings.ContainsAny(p, " \t'\"\\") {
			p = `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(p) + `"`
		}
		out[i] = p
	}
	return strings.Join(out, " ")
}
