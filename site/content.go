// Package site builds unlicensedthought.com: posts from src/content/writing, rendered to static files.
package site

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	_ "time/tzdata" // America/Denver must resolve on hosts without a zoneinfo database.

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer/html"
	"gopkg.in/yaml.v3"
)

type Update struct {
	Date   string
	HTML   string
	Closes string
}

type Post struct {
	Slug     string
	Title    string
	Summary  string
	Date     string
	Updated  string
	Publish  string
	Released string
	Tags     []string
	Open     []string
	Updates  []Update
	Draft    bool
	Minutes  int
	HTML     string
}

var (
	slugRe   = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	dateRe   = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	fmRe     = regexp.MustCompile(`(?s)^---\n(.*?)\n---\n(.*)$`)
	markdown = goldmark.New(goldmark.WithExtensions(extension.GFM), goldmark.WithRendererOptions(html.WithUnsafe()))
)

func render(md string) (string, error) {
	var b bytes.Buffer
	if err := markdown.Convert([]byte(md), &b); err != nil {
		return "", err
	}
	return b.String(), nil
}

// renderInline renders one paragraph's worth of markdown without the <p> wrapper.
func renderInline(md string) (string, error) {
	h, err := render(md)
	if err != nil {
		return "", err
	}
	h = strings.TrimSpace(h)
	if strings.HasPrefix(h, "<p>") && strings.HasSuffix(h, "</p>") && strings.Count(h, "<p>") == 1 {
		h = h[3 : len(h)-4]
	}
	return h, nil
}

type frontmatter struct {
	Title   string   `yaml:"title"`
	Summary string   `yaml:"summary"`
	Date    string   `yaml:"date"`
	Updated string   `yaml:"updated"`
	Publish *string  `yaml:"publish"`
	Tags    []string `yaml:"tags"`
	Open    []string `yaml:"open"`
	Draft   any      `yaml:"draft"`
	Updates []struct {
		Date   string  `yaml:"date"`
		Text   string  `yaml:"text"`
		Closes *string `yaml:"closes"`
	} `yaml:"updates"`
}

func ParsePost(file, raw string) (Post, error) {
	slug := strings.TrimSuffix(filepath.Base(file), ".md")
	if !slugRe.MatchString(slug) {
		return Post{}, fmt.Errorf("%s: slug %q must be lowercase-hyphenated", file, slug)
	}
	m := fmRe.FindStringSubmatch(raw)
	if m == nil {
		return Post{}, fmt.Errorf("%s: missing --- frontmatter ---", file)
	}
	var fm frontmatter
	if err := yaml.Unmarshal([]byte(m[1]), &fm); err != nil {
		return Post{}, fmt.Errorf("%s: frontmatter: %w", file, err)
	}
	for k, v := range map[string]string{"title": fm.Title, "summary": fm.Summary, "date": fm.Date} {
		if v == "" {
			return Post{}, fmt.Errorf("%s: frontmatter needs %s", file, k)
		}
	}
	if !dateRe.MatchString(fm.Date) {
		return Post{}, fmt.Errorf("%s: date must be YYYY-MM-DD, got %s", file, fm.Date)
	}
	if fm.Updated != "" && !dateRe.MatchString(fm.Updated) {
		return Post{}, fmt.Errorf("%s: updated must be YYYY-MM-DD", file)
	}
	p := Post{Slug: slug, Title: fm.Title, Summary: fm.Summary, Date: fm.Date, Updated: fm.Updated, Draft: fm.Draft == true}
	if fm.Publish != nil {
		if !dateRe.MatchString(*fm.Publish) {
			return Post{}, fmt.Errorf("%s: publish must be YYYY-MM-DD", file)
		}
		p.Publish = *fm.Publish
	}
	p.Released = p.Date
	if p.Publish != "" {
		p.Released = p.Publish
	}
	p.Tags = append([]string{}, fm.Tags...)
	p.Open = append([]string{}, fm.Open...)
	for i, u := range fm.Updates {
		if !dateRe.MatchString(u.Date) || u.Text == "" {
			return Post{}, fmt.Errorf("%s: updates[%d] needs date YYYY-MM-DD and text", file, i)
		}
		up := Update{Date: u.Date}
		if u.Closes != nil {
			found := false
			for _, o := range p.Open {
				found = found || o == *u.Closes
			}
			if !found {
				return Post{}, fmt.Errorf("%s: updates[%d] closes %q, which is not in open", file, i, *u.Closes)
			}
			up.Closes = *u.Closes
		}
		h, err := renderInline(u.Text)
		if err != nil {
			return Post{}, fmt.Errorf("%s: updates[%d]: %w", file, i, err)
		}
		up.HTML = h
		p.Updates = append(p.Updates, up)
	}
	body := m[2]
	p.Minutes = int(math.Max(1, math.Round(float64(len(strings.Fields(body)))/230)))
	h, err := render(body)
	if err != nil {
		return Post{}, fmt.Errorf("%s: %w", file, err)
	}
	p.HTML = h
	return p, nil
}

// Today is the date a build counts as "today", in the author's time zone. RELEASE_DATE overrides it.
func Today() (string, error) {
	if forced := os.Getenv("RELEASE_DATE"); forced != "" {
		if !dateRe.MatchString(forced) {
			return "", fmt.Errorf("RELEASE_DATE must be YYYY-MM-DD, got %s", forced)
		}
		return forced, nil
	}
	loc, err := time.LoadLocation("America/Denver")
	if err != nil {
		return "", err
	}
	return time.Now().In(loc).Format("2006-01-02"), nil
}

const PaceDays = 7

func dayNum(d string) int {
	t, _ := time.Parse("2006-01-02", d)
	return int(t.Unix() / 86400)
}

func parseAll(files map[string]string) ([]Post, error) {
	names := make([]string, 0, len(files))
	for f := range files {
		names = append(names, f)
	}
	sort.Strings(names)
	seen := map[string]bool{}
	var all []Post
	for _, f := range names {
		p, err := ParsePost(f, files[f])
		if err != nil {
			return nil, err
		}
		if seen[p.Slug] {
			return nil, fmt.Errorf("duplicate slug %s", p.Slug)
		}
		seen[p.Slug] = true
		all = append(all, p)
	}
	return all, nil
}

// Collect releases a post or update on its publish date, never before. Scheduled posts must sit at least
// PaceDays apart, so a backlog worked ahead goes out one a week instead of all at once.
func Collect(files map[string]string, includeDrafts bool, on string) ([]Post, error) {
	all, err := parseAll(files)
	if err != nil {
		return nil, err
	}
	var queued []Post
	for _, p := range all {
		if !p.Draft && p.Publish != "" && p.Publish > on {
			queued = append(queued, p)
		}
	}
	sort.SliceStable(queued, func(i, j int) bool { return queued[i].Publish < queued[j].Publish })
	for i := 1; i < len(queued); i++ {
		if gap := dayNum(queued[i].Publish) - dayNum(queued[i-1].Publish); gap < PaceDays {
			return nil, fmt.Errorf("%s and %s are scheduled %d days apart; keep scheduled posts %d days apart", queued[i-1].Slug, queued[i].Slug, gap, PaceDays)
		}
	}
	var out []Post
	for _, p := range all {
		if !includeDrafts && (p.Draft || p.Released > on) {
			continue
		}
		var ups []Update
		for _, u := range p.Updates {
			if includeDrafts || u.Date <= on {
				ups = append(ups, u)
			}
		}
		sort.SliceStable(ups, func(i, j int) bool { return ups[i].Date < ups[j].Date })
		closed := map[string]bool{}
		for _, u := range ups {
			if u.Closes != "" {
				closed[u.Closes] = true
			}
		}
		open := []string{}
		for _, o := range p.Open {
			if !closed[o] {
				open = append(open, o)
			}
		}
		if len(ups) > 0 && ups[len(ups)-1].Date > p.Updated {
			p.Updated = ups[len(ups)-1].Date
		}
		for i := range ups {
			ups[i].Closes = ""
		}
		p.Updates, p.Open = ups, open
		out = append(out, p)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Date != out[j].Date {
			return out[i].Date > out[j].Date
		}
		return titleLess(out[i].Title, out[j].Title)
	})
	return out, nil
}

// titleLess approximates String.prototype.localeCompare for titles: case-insensitive first, and between two
// titles that differ only in case, lowercase first, as ICU orders them.
func titleLess(a, b string) bool {
	la, lb := strings.ToLower(a), strings.ToLower(b)
	if la != lb {
		return la < lb
	}
	return a > b
}

// Held lists slugs that exist but are not out yet, so pages that list posts by name can skip them until their day.
func Held(files map[string]string, on string) (map[string]bool, error) {
	all, err := parseAll(files)
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, p := range all {
		if p.Draft || p.Released > on {
			out[p.Slug] = true
		}
	}
	return out, nil
}

// ReadPosts loads every src/content/writing/*.md under root, keyed by its path relative to root.
func ReadPosts(root string) (map[string]string, error) {
	matches, err := filepath.Glob(filepath.Join(root, "src/content/writing/*.md"))
	if err != nil {
		return nil, err
	}
	files := map[string]string{}
	for _, f := range matches {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		rel, _ := filepath.Rel(root, f)
		files["/"+filepath.ToSlash(rel)] = string(b)
	}
	return files, nil
}
