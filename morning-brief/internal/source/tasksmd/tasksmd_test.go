package tasksmd

import (
	"strings"
	"testing"
	"time"
)

var paris = mustLoc("Europe/Paris")

func mustLoc(name string) *time.Location {
	l, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return l
}

func day(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, paris) }

func parse(t *testing.T, text string) []Task {
	t.Helper()
	ts, err := Parse(strings.NewReader(text), paris)
	if err != nil {
		t.Fatal(err)
	}
	return ts
}

func one(t *testing.T, text string) Task {
	t.Helper()
	ts := parse(t, text)
	if len(ts) != 1 {
		t.Fatalf("want 1 task from %q, got %d: %+v", text, len(ts), ts)
	}
	return ts[0]
}

func TestParseMarkers(t *testing.T) {
	got := one(t, "- [ ] Payer X 📅 2026-12-15 ⏳ 2026-12-10 🛫 2026-12-01 ⏫ 🔁 every month")
	if got.Title != "Payer X" || got.Status != ' ' || got.Line != 1 {
		t.Fatalf("title/status/line: %+v", got)
	}
	if !got.Due.Equal(day(2026, 12, 15)) || !got.Scheduled.Equal(day(2026, 12, 10)) || !got.Start.Equal(day(2026, 12, 1)) {
		t.Fatalf("dates: due %v scheduled %v start %v", got.Due, got.Scheduled, got.Start)
	}
	if got.Due.Location() != paris {
		t.Fatalf("due not in loc: %v", got.Due.Location())
	}
	if got.Priority != 4 || !got.Recurring {
		t.Fatalf("priority %d recurring %v", got.Priority, got.Recurring)
	}
}

func TestParsePriorities(t *testing.T) {
	for marker, want := range map[string]int{"🔺": 5, "⏫": 4, "🔼": 3, "": 2, "🔽": 1, "⏬": 0} {
		if got := one(t, "- [ ] a "+marker).Priority; got != want {
			t.Errorf("%q: priority %d, want %d", marker, got, want)
		}
	}
}

func TestParseStatuses(t *testing.T) {
	ts := parse(t, "- [ ] a\n- [/] b\n- [x] c\n- [-] d\n- [?] e\n")
	want := []struct {
		s    rune
		open bool
	}{{' ', true}, {'/', true}, {'x', false}, {'-', false}, {'?', false}}
	if len(ts) != len(want) {
		t.Fatalf("got %d tasks", len(ts))
	}
	for i, w := range want {
		if ts[i].Status != w.s || ts[i].Open() != w.open || ts[i].Line != i+1 {
			t.Errorf("task %d: %+v open=%v, want status %q open=%v", i, ts[i], ts[i].Open(), w.s, w.open)
		}
	}
}

func TestParseAlternativeSignifiers(t *testing.T) {
	for _, line := range []string{"- [ ] a 📆 2026-12-15", "- [ ] a 🗓️ 2026-12-15", "- [ ] a 🗓 2026-12-15", "- [ ] a 📅️ 2026-12-15"} {
		if got := one(t, line); !got.Due.Equal(day(2026, 12, 15)) || got.Title != "a" {
			t.Errorf("%q: due %v title %q", line, got.Due, got.Title)
		}
	}
	if got := one(t, "- [ ] a ⌛ 2026-12-10"); !got.Scheduled.Equal(day(2026, 12, 10)) {
		t.Errorf("⌛: scheduled %v", got.Scheduled)
	}
}

func TestParseInvalidDate(t *testing.T) {
	got := one(t, "- [ ] Payer 📅 2026-13-40 ⏳ demain")
	if !got.Due.IsZero() || !got.Scheduled.IsZero() || got.Title != "Payer" {
		t.Fatalf("%+v", got)
	}
}

func TestParseIgnoresFences(t *testing.T) {
	text := "```tasks\n- [ ] in backticks\n```\n~~~\n- [ ] in tildes\n~~~\n- [ ] real\n"
	got := one(t, text)
	if got.Title != "real" || got.Line != 7 {
		t.Fatalf("%+v", got)
	}
}

func TestParseFenceNeedsMatchingCloser(t *testing.T) {
	// a ~~~ line does not close a ``` fence
	ts := parse(t, "```\n~~~\n- [ ] still code\n```\n- [ ] after\n")
	if len(ts) != 1 || ts[0].Title != "after" {
		t.Fatalf("%+v", ts)
	}
}

func TestParseListForms(t *testing.T) {
	ts := parse(t, "  * [ ] b\n+ [ ] c\n- [] d\n-[ ] e\ntext [ ] f\n\t- [ ] g\n")
	var titles []string
	for _, x := range ts {
		titles = append(titles, x.Title)
	}
	if strings.Join(titles, ",") != "b,c,g" {
		t.Fatalf("titles %v", titles)
	}
}

func TestParseTitleKeepsTags(t *testing.T) {
	got := one(t, "- [ ] Appeler #admin 🔽")
	if got.Title != "Appeler #admin" || got.Priority != 1 {
		t.Fatalf("%+v", got)
	}
}

func TestParseTitleStopsAtFirstSignifier(t *testing.T) {
	for line, want := range map[string]string{
		"- [x] Fait ✅ 2026-12-08":             "Fait",
		"- [-] Annulé ❌ 2026-12-08":           "Annulé",
		"- [ ] Créé ➕ 2026-12-01":             "Créé",
		"- [ ] Avec id 🆔 abc ⛔ def":           "Avec id",
		"- [ ] Fin 🏁 delete":                  "Fin",
		"- [ ] Rec 🔁 every week 📅 2026-12-09": "Rec",
	} {
		if got := one(t, line).Title; got != want {
			t.Errorf("%q: title %q, want %q", line, got, want)
		}
	}
}

func TestParseRecurrenceRuleDoesNotHideDates(t *testing.T) {
	got := one(t, "- [ ] Rec 🔁 every week when done 📅 2026-12-09")
	if !got.Recurring || !got.Due.Equal(day(2026, 12, 9)) {
		t.Fatalf("%+v", got)
	}
}

func TestParseLongLine(t *testing.T) {
	long := strings.Repeat("x", 200_000)
	if got := one(t, "- [ ] "+long); got.Title != long {
		t.Fatalf("title length %d", len(got.Title))
	}
}
