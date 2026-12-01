package section

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Barben360/hermes-image/morning-brief/internal/brief"
	"github.com/Barben360/hermes-image/morning-brief/internal/source/github"
)

// GitHubConfig configures the github section.
type GitHubConfig struct {
	Enabled          bool     `yaml:"enabled"`
	Owner            string   `yaml:"owner"`
	Hours            int      `yaml:"hours"`
	IncludeOwnLabels []string `yaml:"include_own_labels"`
	ExcludeRepos     []string `yaml:"exclude_repos"`
	Renovate         bool     `yaml:"renovate"`
	APIURL           string   `yaml:"api_url"`
	UnansweredDays   int      `yaml:"unanswered_days"`
}

func githubDefault() *GitHubConfig {
	return &GitHubConfig{Enabled: true, Owner: "Barben360", Hours: 24, IncludeOwnLabels: []string{"hermes"},
		ExcludeRepos: []string{}, Renovate: true, APIURL: "https://api.github.com", UnansweredDays: 30}
}

func (c *GitHubConfig) IsEnabled() bool { return c.Enabled }

func (c *GitHubConfig) Validate() error {
	if strings.TrimSpace(c.Owner) == "" {
		return fmt.Errorf("set github.owner (morning-brief config set github.owner <login>)")
	}
	if c.Hours <= 0 {
		return fmt.Errorf("github.hours must be positive")
	}
	if strings.TrimSpace(c.APIURL) == "" {
		return fmt.Errorf("set github.api_url (morning-brief config set github.api_url https://api.github.com)")
	}
	if c.UnansweredDays < 0 {
		return fmt.Errorf("github.unanswered_days must not be negative")
	}
	return nil
}

func init() {
	brief.Register(brief.Section{
		Name:        "github",
		Description: "New issues on the owner's repositories, unanswered issues awaiting a reply, open PRs from Hermes and Renovate",
		ThirdParty:  true,
		Credentials: []string{"github_issues_token"},
		Default:     func() brief.SectionConfig { return githubDefault() },
		Collect:     collectGitHub,
	})
}

func inListFold(list []string, v string) bool {
	for _, x := range list {
		if strings.EqualFold(x, v) {
			return true
		}
	}
	return false
}

func collectGitHub(ctx context.Context, env *brief.Env, sc brief.SectionConfig) brief.Result {
	cfg := sc.(*GitHubConfig)
	res := brief.Result{Name: "github"}
	fail := func(err error) brief.Result {
		res.Status, res.Err = brief.StatusError, err.Error()
		return res
	}
	tok, err := env.Secrets.Read("github_issues_token")
	if err != nil {
		return fail(err)
	}
	c := &github.Client{BaseURL: cfg.APIURL, Token: tok, HTTP: env.HTTP}
	cutoff := env.Now.Add(-time.Duration(cfg.Hours) * time.Hour).UTC()

	excluded := func(repo string) bool {
		if inListFold(cfg.ExcludeRepos, repo) {
			return true
		}
		if i := strings.IndexByte(repo, '/'); i >= 0 {
			return inListFold(cfg.ExcludeRepos, repo[i+1:])
		}
		return false
	}
	item := func(kind string, i github.Issue) brief.Item {
		return brief.Item{Facts: []brief.Fact{
			{Key: "kind", Value: kind},
			{Key: "repo", Value: i.Repo()},
			{Key: "number", Value: strconv.Itoa(i.Number)},
			brief.Untrusted("title", i.Title),
			brief.Untrusted("author", i.User.Login),
			{Key: "url", Value: i.HTMLURL},
		}}
	}

	incomplete := false
	issues, inc, err := c.Search(ctx, fmt.Sprintf("is:issue user:%s created:>=%s", cfg.Owner, cutoff.Format(time.RFC3339)))
	if err != nil {
		return fail(err)
	}
	incomplete = incomplete || inc
	seenIssue := map[string]int{}
	for _, i := range issues {
		created, perr := time.Parse(time.RFC3339, i.CreatedAt)
		if perr != nil {
			return fail(fmt.Errorf("github: unreadable created_at on an issue"))
		}
		if created.Before(cutoff) || excluded(i.Repo()) {
			continue
		}
		if strings.EqualFold(i.User.Login, cfg.Owner) {
			keep := false
			for _, l := range i.Labels {
				if inListFold(cfg.IncludeOwnLabels, l.Name) {
					keep = true
				}
			}
			if !keep {
				continue
			}
		}
		res.Items = append(res.Items, item("issue", i))
		seenIssue[i.HTMLURL] = len(res.Items) - 1
	}

	prQueries := []string{fmt.Sprintf("is:pr is:open user:%s label:hermes", cfg.Owner)}
	if cfg.Renovate {
		prQueries = append(prQueries, fmt.Sprintf("is:pr is:open user:%s author:app/renovate", cfg.Owner))
	}
	seen := map[string]bool{}
	for _, q := range prQueries {
		prs, inc, err := c.Search(ctx, q)
		if err != nil {
			return fail(err)
		}
		incomplete = incomplete || inc
		for _, p := range prs {
			if excluded(p.Repo()) || seen[p.HTMLURL] {
				continue
			}
			seen[p.HTMLURL] = true
			res.Items = append(res.Items, item("pr", p))
		}
	}

	// Unanswered issues: open, created by someone else, and the owner has not
	// commented on them. Listed every run until the owner replies or closes them.
	// Queried after the PRs so the replay's response ordering stays stable.
	if cfg.UnansweredDays > 0 {
		ucutoff := env.Now.Add(-time.Duration(cfg.UnansweredDays) * 24 * time.Hour).UTC()
		uq := fmt.Sprintf("is:issue is:open user:%s -author:%s -commenter:%s created:>=%s",
			cfg.Owner, cfg.Owner, cfg.Owner, ucutoff.Format(time.RFC3339))
		uissues, uinc, uerr := c.Search(ctx, uq)
		if uerr != nil {
			return fail(uerr)
		}
		incomplete = incomplete || uinc
		for _, i := range uissues {
			created, perr := time.Parse(time.RFC3339, i.CreatedAt)
			if perr != nil {
				return fail(fmt.Errorf("github: unreadable created_at on an issue"))
			}
			if created.Before(ucutoff) || excluded(i.Repo()) || strings.EqualFold(i.User.Login, cfg.Owner) {
				continue
			}
			reminder := []brief.Fact{
				{Key: "reminder", Value: "yes"},
				{Key: "waiting_since", Value: created.Format("2006-01-02")},
			}
			if idx, ok := seenIssue[i.HTMLURL]; ok {
				res.Items[idx].Facts = append(res.Items[idx].Facts, reminder...)
				continue
			}
			it := item("issue", i)
			it.Facts = append(it.Facts, reminder...)
			res.Items = append(res.Items, it)
			seenIssue[i.HTMLURL] = len(res.Items) - 1
		}
	}

	// the number of repositories the token sees: how `check --live` shows a token that lost its scope
	if n, err := c.VisibleRepos(ctx); err != nil {
		res.Facts = append(res.Facts, brief.Fact{Key: "visible_repos", Value: "unavailable"})
	} else {
		res.Facts = append(res.Facts, brief.Fact{Key: "visible_repos", Value: strconv.Itoa(n)})
	}
	res.Status = brief.StatusOK
	if incomplete {
		res.Facts = append(res.Facts, brief.Fact{Key: "warning", Value: "GitHub search results incomplete (timed out); some issues may be missing"})
		res.Status = brief.StatusReport
	}
	if len(res.Items) > 0 {
		res.Status = brief.StatusReport
	}
	return res
}
