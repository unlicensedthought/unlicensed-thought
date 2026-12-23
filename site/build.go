package site

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

//go:embed templates/*.html
var templateFS embed.FS

//go:embed assets/*
var assetFS embed.FS

//go:embed portfolio.yaml
var portfolioYAML []byte

type navLink struct {
	Href, Label string
	Current     bool
}

type page struct {
	Path        string // URL path, e.g. /writing/
	FullTitle   string
	OGTitle     string
	Description string
	Type        string
	URL         string
	Error       int
	Nav         []navLink
	Year        int
	CSS         template.CSS
	Data        any
}

type Portfolio struct {
	Headline     struct{ Label, Title, Lede string }
	Expertise    []string
	Capabilities []struct {
		Area, Where string
		Items       []string
	}
	Glance []struct{ Figure, Text string }
	Cases  []struct {
		ID          string `yaml:"id"`
		Name        string
		Kicker      string
		Href        string
		LinkLabel   string `yaml:"linkLabel"`
		Headline    string
		Problem     string
		Role        string
		Actions     []string
		Results     []struct{ Figure, Text string }
		Constraints []string
		Open        []string
		Stack       string
	}
	OpenSource []struct {
		Repo, Post, What string
		Href             string `yaml:"-"`
		PostTitle        string `yaml:"-"`
	} `yaml:"openSource"`
	InExamples []string `yaml:"inExamples"`
	Supporting []struct {
		Where, When string
		Points      []string
	}
	Bridge string
}

func loadPortfolio(titles map[string]string) (*Portfolio, error) {
	var p Portfolio
	dec := yaml.NewDecoder(bytes.NewReader(portfolioYAML))
	dec.KnownFields(true)
	if err := dec.Decode(&p); err != nil {
		return nil, fmt.Errorf("portfolio.yaml: %w", err)
	}
	inExamples := map[string]bool{}
	for _, r := range p.InExamples {
		inExamples[r] = true
	}
	for i := range p.OpenSource {
		o := &p.OpenSource[i]
		t, ok := titles[o.Post]
		if !ok {
			return nil, fmt.Errorf("open-source list links %s to missing post %q", o.Repo, o.Post)
		}
		o.PostTitle = t
		if inExamples[o.Repo] {
			o.Href = "https://github.com/unlicensedthought/examples/tree/hee-haw/" + o.Repo
		} else {
			o.Href = "https://github.com/unlicensedthought/" + o.Repo
		}
	}
	return &p, nil
}

var funcs = template.FuncMap{
	"raw":  func(s string) template.HTML { return template.HTML(s) },
	"join": strings.Join,
}

func pageTemplate(name string) (*template.Template, error) {
	return template.New("layout.html").Funcs(funcs).ParseFS(templateFS, "templates/layout.html", "templates/"+name+".html")
}

func navFor(path string) []navLink {
	out := make([]navLink, len(Nav))
	for i, n := range Nav {
		out[i] = navLink{Href: n.Href, Label: n.Label, Current: path == n.Href || (n.Href != "/" && strings.HasPrefix(path, n.Href))}
	}
	return out
}

// Options for one build. Root is the repo checkout; Out is the directory written (it is replaced).
type Options struct {
	Root, Out, Date, Commit string
}

type builder struct {
	opt  Options
	year int
}

func (b *builder) write(rel string, data []byte) error {
	p := filepath.Join(b.opt.Out, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, data, 0o644)
}

func (b *builder) render(name string, pg page) error {
	t, err := pageTemplate(name)
	if err != nil {
		return err
	}
	var css bytes.Buffer
	if err := t.ExecuteTemplate(&css, "css", nil); err != nil {
		return fmt.Errorf("%s css: %w", name, err)
	}
	pg.CSS = template.CSS(strings.TrimSpace(css.String()))
	pg.Nav = navFor(pg.Path)
	pg.Year = b.year
	if pg.Error == 0 {
		pg.URL = Abs(pg.Path)
		if pg.Type == "" {
			pg.Type = "website"
		}
		if pg.Description == "" {
			pg.Description = SiteDescription
		}
		if pg.OGTitle == "" {
			pg.OGTitle = SiteName
			pg.FullTitle = SiteName + " · " + SiteAuthor
		} else {
			pg.FullTitle = pg.OGTitle + " · " + SiteName
		}
	}
	var out bytes.Buffer
	if err := t.Execute(&out, pg); err != nil {
		return fmt.Errorf("%s: %w", pg.Path, err)
	}
	rel := strings.TrimPrefix(pg.Path, "/") + "index.html"
	if pg.Error != 0 {
		rel = fmt.Sprintf("%d.html", pg.Error)
	}
	return b.write(rel, out.Bytes())
}

func esc(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "'", "&apos;", `"`, "&quot;").Replace(s)
}

func byReleasedDesc(posts []Post) []Post {
	out := append([]Post{}, posts...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Released > out[j].Released })
	return out
}

// Build writes the whole site for one release date.
func Build(opt Options) error {
	if opt.Date == "" {
		d, err := Today()
		if err != nil {
			return err
		}
		opt.Date = d
	}
	day, err := time.Parse("2006-01-02", opt.Date)
	if err != nil {
		return fmt.Errorf("release date: %w", err)
	}
	files, err := ReadPosts(opt.Root)
	if err != nil {
		return err
	}
	all, err := Collect(files, false, opt.Date)
	if err != nil {
		return err
	}
	held, err := Held(files, opt.Date)
	if err != nil {
		return err
	}
	groups, err := Resolve(all, held)
	if err != nil {
		return err
	}
	titles := map[string]string{}
	for _, p := range all {
		titles[p.Slug] = p.Title
	}
	portfolio, err := loadPortfolio(titles)
	if err != nil {
		return err
	}
	if err := os.RemoveAll(opt.Out); err != nil {
		return err
	}
	b := &builder{opt: opt, year: day.Year()}

	// Static files first, so a generated file of the same name wins.
	staticDir := filepath.Join(opt.Root, "static")
	if err := filepath.WalkDir(staticDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(staticDir, p)
		return b.write(filepath.ToSlash(rel), data)
	}); err != nil {
		return err
	}

	tokens, err := os.ReadFile(filepath.Join(opt.Root, "tokens/phosphene.tokens.json"))
	if err != nil {
		return err
	}
	tok, err := ParseTokens(tokens)
	if err != nil {
		return err
	}
	tokensCSS, err := CompileTokens(tok)
	if err != nil {
		return err
	}
	appCSS, _ := assetFS.ReadFile("assets/app.css")
	layoutCSS, _ := assetFS.ReadFile("assets/layout.css")
	siteJS, _ := assetFS.ReadFile("assets/site.js")
	if err := b.write("site.css", []byte(tokensCSS+"\n"+string(appCSS)+"\n"+string(layoutCSS))); err != nil {
		return err
	}
	if err := b.write("site.js", siteJS); err != nil {
		return err
	}

	featured := map[string]bool{}
	for _, p := range Proof {
		if _, ok := titles[p.Post]; !ok {
			return fmt.Errorf("home proof links to missing post %q", p.Post)
		}
		featured[p.Post] = true
	}
	var recent []Post
	for _, p := range byReleasedDesc(all) {
		if !featured[p.Slug] && len(recent) < 3 {
			recent = append(recent, p)
		}
	}
	topicOf := map[string]string{}
	var topics []string
	for _, g := range groups {
		topics = append(topics, g.Short)
		for _, e := range g.Entries {
			topicOf[e.Slug] = g.Short
		}
	}

	pages := []struct {
		tmpl string
		pg   page
	}{
		{"home", page{Path: "/", Data: map[string]any{"Proof": Proof, "Projects": Projects, "Recent": recent}}},
		{"start", page{Path: "/start/", OGTitle: "Start here", Description: "The write-ups in reading order, grouped by the problem each one solves, with one line on what each proves.", Data: groups}},
		{"writing", page{Path: "/writing/", OGTitle: "Writing", Description: "Write-ups on AI evaluation, model routing and agent infrastructure: what was built, what broke, and the numbers.", Data: map[string]any{"Posts": all, "Topics": topics, "TopicOf": topicOf}}},
		{"portfolio", page{Path: "/portfolio/", OGTitle: "Portfolio", Description: "LLM evaluation and cost-aware routing tools, and the operations data work behind them: problem, role, results and limits for each.", Data: portfolio}},
		{"about", page{Path: "/about/", OGTitle: "About", Description: "From industrial operations to AI evaluation infrastructure."}},
		{"error", page{Path: "/404/", Error: 404}},
	}
	for _, p := range all {
		pages = append(pages, struct {
			tmpl string
			pg   page
		}{"post", page{Path: "/writing/" + p.Slug + "/", OGTitle: p.Title, Description: p.Summary, Type: "article", Data: p}})
	}
	for _, p := range pages {
		if err := b.render(p.tmpl, p.pg); err != nil {
			return err
		}
	}

	var rss strings.Builder
	for _, p := range byReleasedDesc(all) {
		t, _ := time.Parse("2006-01-02", p.Released)
		link := Abs("/writing/" + p.Slug + "/")
		fmt.Fprintf(&rss, "<item><title>%s</title><link>%s</link><guid>%s</guid><pubDate>%s</pubDate><description>%s</description></item>",
			esc(p.Title), link, link, t.Add(12*time.Hour).Format("Mon, 02 Jan 2006 15:04:05 GMT"), esc(p.Summary))
	}
	if err := b.write("rss.xml", []byte(`<?xml version="1.0" encoding="UTF-8"?><rss version="2.0"><channel><title>`+esc(SiteName)+`</title><link>`+SiteURL+`/</link><description>`+esc(SiteDescription)+`</description><language>en-us</language>`+rss.String()+`</channel></rss>`)); err != nil {
		return err
	}

	paths := []string{"/", "/start/", "/writing/", "/portfolio/", "/about/"}
	for _, p := range all {
		paths = append(paths, "/writing/"+p.Slug+"/")
	}
	var sm strings.Builder
	for _, p := range paths {
		fmt.Fprintf(&sm, "<url><loc>%s</loc></url>", Abs(p))
	}
	if err := b.write("sitemap.xml", []byte(`<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`+sm.String()+`</urlset>`)); err != nil {
		return err
	}

	// What this build has released: the daily release job compares it with the live copy to see whether anything came due.
	var lines []string
	for _, p := range all {
		lines = append(lines, fmt.Sprintf("post %s %s", p.Slug, p.Released))
		for _, u := range p.Updates {
			lines = append(lines, fmt.Sprintf("update %s %s", p.Slug, u.Date))
		}
	}
	sort.Strings(lines)
	if err := b.write("released.txt", []byte(strings.Join(lines, "\n")+"\n")); err != nil {
		return err
	}
	if opt.Commit != "" {
		if err := b.write("build.txt", []byte(opt.Commit+"\n")); err != nil {
			return err
		}
	}
	return Check(opt.Out, files, opt.Date)
}
