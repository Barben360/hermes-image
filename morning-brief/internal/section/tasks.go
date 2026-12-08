package section

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"time"

	"github.com/Barben360/hermes-image/morning-brief/internal/brief"
	"github.com/Barben360/hermes-image/morning-brief/internal/source/tasksmd"
)

// TasksConfig configures the tasks section: the owner's todo list in the vault
// (Obsidian Tasks plugin format, skill todo).
type TasksConfig struct {
	Enabled     bool   `yaml:"enabled"`
	File        string `yaml:"file"`         // relative to sources.vault_dir
	HorizonDays int    `yaml:"horizon_days"` // upcoming = due within this many days after today
	MaxItems    int    `yaml:"max_items"`    // per group
}

func tasksDefault() *TasksConfig {
	return &TasksConfig{File: "Vie Quotidienne/✅ Tâches.md", HorizonDays: 7, MaxItems: 10}
}

func (c *TasksConfig) IsEnabled() bool { return c.Enabled }

func (c *TasksConfig) Validate() error {
	if c.File == "" || !filepath.IsLocal(filepath.FromSlash(c.File)) {
		return fmt.Errorf("tasks.file %q: must be a path inside the vault (relative, no ..)", c.File)
	}
	if c.HorizonDays < 1 || c.HorizonDays > 60 {
		return fmt.Errorf("tasks.horizon_days %d: must be 1 to 60", c.HorizonDays)
	}
	if c.MaxItems < 1 || c.MaxItems > 50 {
		return fmt.Errorf("tasks.max_items %d: must be 1 to 50", c.MaxItems)
	}
	return nil
}

func init() {
	brief.Register(brief.Section{
		Name:        "tasks",
		Description: "The owner's todo list in the vault: overdue, today, in progress, upcoming",
		Default:     func() brief.SectionConfig { return tasksDefault() },
		Collect:     collectTasks,
	})
}

// task groups, in output order
var taskGroups = []string{"overdue", "today", "in_progress", "upcoming"}

var priorityNames = map[int]string{5: "highest", 4: "high", 3: "medium", 1: "low", 0: "lowest"}

func collectTasks(_ context.Context, env *brief.Env, sc brief.SectionConfig) brief.Result {
	cfg := sc.(*TasksConfig)
	res := brief.Result{Name: "tasks"}
	if env.Sources.VaultDir == "" {
		res.Status, res.Err = brief.StatusError, "set sources.vault_dir (morning-brief config set sources.vault_dir <dir>)"
		return res
	}
	if vs, err := os.Stat(env.Sources.VaultDir); err != nil || !vs.IsDir() {
		res.Status, res.Err = brief.StatusError, "vault directory "+env.Sources.VaultDir+" missing or not a directory"
		return res
	}
	loc := env.Loc
	if loc == nil {
		loc = time.UTC
	}
	f, err := os.Open(filepath.Join(env.Sources.VaultDir, filepath.FromSlash(cfg.File)))
	if errors.Is(err, fs.ErrNotExist) {
		res.Status, res.Err = brief.StatusError, "todo file "+cfg.File+" missing"
		return res
	}
	if err != nil {
		res.Status, res.Err = brief.StatusError, "todo file "+cfg.File+": cannot open"
		return res
	}
	defer f.Close()
	if st, err := f.Stat(); err != nil || !st.Mode().IsRegular() {
		res.Status, res.Err = brief.StatusError, "todo file "+cfg.File+": not a regular file"
		return res
	}
	tasks, err := tasksmd.Parse(f, loc)
	if err != nil {
		res.Status, res.Err = brief.StatusError, "todo file "+cfg.File+": cannot read"
		return res
	}

	now := env.Now.In(loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	horizon := today.AddDate(0, 0, cfg.HorizonDays)
	groups := map[string][]tasksmd.Task{}
	undated := 0
	for _, t := range tasks {
		if !t.Open() || (!t.Start.IsZero() && t.Start.After(today)) {
			continue
		}
		switch {
		case !t.Due.IsZero() && t.Due.Before(today):
			groups["overdue"] = append(groups["overdue"], t)
		case t.Due.Equal(today) || (!t.Scheduled.IsZero() && !t.Scheduled.After(today)):
			groups["today"] = append(groups["today"], t)
		case t.Status == '/':
			groups["in_progress"] = append(groups["in_progress"], t)
		case !t.Due.IsZero() && t.Due.After(today) && !t.Due.After(horizon):
			groups["upcoming"] = append(groups["upcoming"], t)
		case t.Due.IsZero() && t.Scheduled.IsZero():
			undated++
		}
	}

	for _, g := range taskGroups {
		res.Facts = append(res.Facts, brief.Fact{Key: g, Value: strconv.Itoa(len(groups[g]))})
	}
	res.Facts = append(res.Facts, brief.Fact{Key: "undated", Value: strconv.Itoa(undated)})
	for _, g := range taskGroups {
		ts := groups[g]
		sort.SliceStable(ts, func(i, j int) bool {
			di, dj := taskDate(ts[i]), taskDate(ts[j])
			if !di.Equal(dj) {
				return di.Before(dj)
			}
			if ts[i].Priority != ts[j].Priority {
				return ts[i].Priority > ts[j].Priority
			}
			return ts[i].Line < ts[j].Line
		})
		if len(ts) > cfg.MaxItems {
			res.Facts = append(res.Facts, brief.Fact{Key: "more " + g, Value: strconv.Itoa(len(ts) - cfg.MaxItems)})
			ts = ts[:cfg.MaxItems]
		}
		for _, t := range ts {
			res.Items = append(res.Items, taskItem(g, t))
		}
	}
	if len(res.Items) == 0 && undated == 0 {
		res.Status = brief.StatusOK
	} else {
		res.Status = brief.StatusReport
	}
	return res
}

// taskDate is the date a task sorts by: due, else scheduled (zero for neither, first).
func taskDate(t tasksmd.Task) time.Time {
	if !t.Due.IsZero() {
		return t.Due
	}
	return t.Scheduled
}

func taskItem(group string, t tasksmd.Task) brief.Item {
	facts := []brief.Fact{{Key: "group", Value: group}, brief.Untrusted("title", t.Title)}
	if !t.Due.IsZero() {
		facts = append(facts, brief.Fact{Key: "due", Value: t.Due.Format("2006-01-02")})
	}
	if !t.Scheduled.IsZero() {
		facts = append(facts, brief.Fact{Key: "scheduled", Value: t.Scheduled.Format("2006-01-02")})
	}
	if p, ok := priorityNames[t.Priority]; ok {
		facts = append(facts, brief.Fact{Key: "priority", Value: p})
	}
	if t.Recurring {
		facts = append(facts, brief.Fact{Key: "recurring", Value: "yes"})
	}
	return brief.Item{Facts: facts}
}
