// Package tasksmd reads task lines in the Obsidian Tasks plugin's emoji format
// (https://publish.obsidian.md/tasks/Reference/Task+Formats/Tasks+Emoji+Format):
// "- [ ] Title 📅 2026-12-15 ⏳ 2026-12-10 🛫 2026-12-01 ⏫ 🔁 every month".
package tasksmd

import (
	"bufio"
	"io"
	"regexp"
	"strings"
	"time"
)

// Task is one checkbox line. A zero time means no such date; dates are at 00:00 in the
// location given to Parse.
type Task struct {
	Status                rune // ' ' todo, '/' in progress, 'x' done, '-' cancelled, anything else as written
	Title                 string
	Due, Scheduled, Start time.Time
	Priority              int // 🔺 5, ⏫ 4, 🔼 3, none 2, 🔽 1, ⏬ 0
	Recurring             bool
	Line                  int // 1-based
}

// Open reports whether the task is still to do (todo or in progress).
func (t Task) Open() bool { return t.Status == ' ' || t.Status == '/' }

// signifier kinds
const (
	sigDue = iota + 1
	sigScheduled
	sigStart
	sigRecurring
	sigPriority
	sigOther // done, cancelled, created, id, depends on, on completion
)

var signifiers = map[rune]int{
	'📅': sigDue, '📆': sigDue, '🗓': sigDue,
	'⏳': sigScheduled, '⌛': sigScheduled,
	'🛫': sigStart,
	'🔁': sigRecurring,
	'🔺': sigPriority, '⏫': sigPriority, '🔼': sigPriority, '🔽': sigPriority, '⏬': sigPriority,
	'✅': sigOther, '❌': sigOther, '➕': sigOther, '🆔': sigOther, '⛔': sigOther, '🏁': sigOther,
}

var priorities = map[rune]int{'🔺': 5, '⏫': 4, '🔼': 3, '🔽': 1, '⏬': 0}

var taskLine = regexp.MustCompile(`^\s*[-*+] \[(.)\](?: (.*))?$`)

// Parse returns every checkbox line outside fenced code blocks (``` or ~~~), any status,
// in file order.
func Parse(r io.Reader, loc *time.Location) ([]Task, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	var (
		out       []Task
		fenceChar byte
		fenceLen  int
		n         int
	)
	for sc.Scan() {
		n++
		line := sc.Text()
		if c, l := fence(line); l > 0 {
			switch {
			case fenceLen == 0:
				fenceChar, fenceLen = c, l
			case c == fenceChar && l >= fenceLen && strings.TrimSpace(line) == strings.Repeat(string(c), l):
				fenceLen = 0
			}
			continue
		}
		if fenceLen > 0 {
			continue
		}
		m := taskLine.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		t := parseBody(m[2], loc)
		t.Status, t.Line = []rune(m[1])[0], n
		out = append(out, t)
	}
	return out, sc.Err()
}

// fence returns the fence character and run length when line opens or closes a code fence.
func fence(line string) (byte, int) {
	s := strings.TrimLeft(line, " ")
	if len(line)-len(s) > 3 || len(s) < 3 || (s[0] != '`' && s[0] != '~') {
		return 0, 0
	}
	l := 0
	for l < len(s) && s[l] == s[0] {
		l++
	}
	if l < 3 {
		return 0, 0
	}
	return s[0], l
}

// parseBody splits the text after the checkbox into a title (before the first
// signifier) and the signifiers' values (text up to the next signifier).
func parseBody(body string, loc *time.Location) Task {
	t := Task{Priority: 2}
	type mark struct {
		r          rune
		start, end int // byte offsets of the signifier and of the value's start
	}
	var marks []mark
	for i, r := range body {
		if _, ok := signifiers[r]; ok {
			end := i + len(string(r))
			if strings.HasPrefix(body[end:], "️") {
				end += len("️")
			}
			marks = append(marks, mark{r, i, end})
		}
	}
	if len(marks) == 0 {
		t.Title = strings.TrimSpace(body)
		return t
	}
	t.Title = strings.TrimSpace(body[:marks[0].start])
	for i, m := range marks {
		stop := len(body)
		if i+1 < len(marks) {
			stop = marks[i+1].start
		}
		val := strings.TrimSpace(body[m.end:stop])
		switch signifiers[m.r] {
		case sigDue:
			t.Due = date(val, loc)
		case sigScheduled:
			t.Scheduled = date(val, loc)
		case sigStart:
			t.Start = date(val, loc)
		case sigRecurring:
			t.Recurring = true
		case sigPriority:
			t.Priority = priorities[m.r]
		}
	}
	return t
}

func date(val string, loc *time.Location) time.Time {
	f := strings.Fields(val)
	if len(f) == 0 {
		return time.Time{}
	}
	d, err := time.ParseInLocation("2006-01-02", f[0], loc)
	if err != nil {
		return time.Time{}
	}
	return d
}
