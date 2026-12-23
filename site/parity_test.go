package site

import (
	"bytes"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// tests/golden holds the live site as SvelteKit built it (commit 94c06ca, release date 2026-12-23), fetched
// before the generator replaced it. Pages must match it after normalize; feeds and robots.txt byte for byte.
const goldenDate = "2026-12-23"

// normalize renders a page as one line per node, dropping only what SvelteKit added and the Go build does not:
//   - <script>, <style>, <link rel=modulepreload|stylesheet> and the CSP <meta>: the hydration runtime and
//     its hashes; CSS moved from per-component bundles to site.css plus an inline <style>
//   - comments: Svelte's hydration markers (<!--[-->, <!--]-->, <!---->, <!--1mw5or0-->)
//   - class tokens svelte-*: scoped-CSS hashes; data-* attributes: SvelteKit's preload hints and the
//     filter hooks site.js reads
//   - the <div style="display: contents"> SvelteKit wraps the body in
//   - relative href/src (../favicon.svg) resolved against the page path, so asset URLs compare as paths
//   - whitespace: each run of text collapsed and trimmed, whitespace-only text dropped, and a space before
//     "·" ignored: Svelte drops the leading space of an {#if} block, so the live site printed "6 min read· llm"
//     where the Go build prints "6 min read · llm"
//
// Attributes are sorted, so attribute order does not count. Everything else (elements, their nesting,
// attribute values, visible text) must match.
func normalize(t *testing.T, doc []byte, pagePath string) string {
	t.Helper()
	root, err := html.Parse(bytes.NewReader(doc))
	if err != nil {
		t.Fatalf("parse %s: %v", pagePath, err)
	}
	base, _ := url.Parse("https://unlicensedthought.com" + pagePath)
	var out []string
	var walk, walkChildren func(n *html.Node, depth int)
	walk = func(n *html.Node, depth int) {
		switch n.Type {
		case html.CommentNode, html.DoctypeNode:
			return
		case html.TextNode:
			s := strings.Join(strings.Fields(n.Data), " ")
			if s != "" {
				out = append(out, strings.Repeat(" ", depth)+"#"+s)
			}
			return
		case html.ElementNode:
			switch n.Data {
			case "script", "style":
				return
			case "link":
				if rel := attr(n, "rel"); rel == "modulepreload" || rel == "stylesheet" {
					return
				}
			case "meta":
				if attr(n, "http-equiv") == "content-security-policy" {
					return
				}
			case "div":
				if attr(n, "style") == "display: contents" {
					walkChildren(n, depth)
					return
				}
			}
			var attrs []string
			for _, a := range n.Attr {
				if strings.HasPrefix(a.Key, "data-") {
					continue
				}
				v := a.Val
				if a.Key == "class" {
					var keep []string
					for _, c := range strings.Fields(v) {
						if !strings.HasPrefix(c, "svelte-") {
							keep = append(keep, c)
						}
					}
					if len(keep) == 0 {
						continue
					}
					v = strings.Join(keep, " ")
				}
				if (a.Key == "href" || a.Key == "src") && !strings.Contains(v, "://") && !strings.HasPrefix(v, "#") && !strings.HasPrefix(v, "mailto:") {
					if u, err := base.Parse(v); err == nil {
						v = u.Path
					}
				}
				attrs = append(attrs, a.Key+"="+v)
			}
			sort.Strings(attrs)
			out = append(out, strings.Repeat(" ", depth)+"<"+n.Data+" "+strings.Join(attrs, " "))
		}
		walkChildren(n, depth+1)
	}
	// Text split only by dropped comments is one run of text, as a browser shows it.
	walkChildren = func(n *html.Node, depth int) {
		var text strings.Builder
		flush := func() {
			s := strings.ReplaceAll(strings.Join(strings.Fields(text.String()), " "), " ·", "·")
			if s != "" {
				out = append(out, strings.Repeat(" ", depth)+"#"+s)
			}
			text.Reset()
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			switch c.Type {
			case html.TextNode:
				text.WriteString(c.Data)
			case html.CommentNode:
			default:
				flush()
				walk(c, depth)
			}
		}
		flush()
	}
	walk(root, 0)
	return strings.Join(out, "\n")
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func buildForTest(t *testing.T, root string) string {
	t.Helper()
	out := t.TempDir()
	t.Setenv("RELEASE_DATE", goldenDate)
	golden, err := os.ReadFile(filepath.Join(root, "tests/golden/build.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if err := Build(Options{Root: root, Out: out, Date: goldenDate, Commit: strings.TrimSpace(string(golden))}); err != nil {
		t.Fatalf("build: %v", err)
	}
	return out
}

// firstDiff reports the first differing line with a little context, so a failure names what changed.
func firstDiff(want, got string) string {
	w, g := strings.Split(want, "\n"), strings.Split(got, "\n")
	for i := 0; i < len(w) || i < len(g); i++ {
		var a, b string
		if i < len(w) {
			a = w[i]
		}
		if i < len(g) {
			b = g[i]
		}
		if a != b {
			return "line " + strconv.Itoa(i+1) + "\n  golden: " + strings.TrimSpace(a) + "\n  built:  " + strings.TrimSpace(b)
		}
	}
	return ""
}

// compareTree checks every golden file against the build in dir; the 404 page is checked separately
// because SvelteKit's was an empty client-rendered shell.
func compareTree(t *testing.T, root, built string) []string {
	t.Helper()
	golden := filepath.Join(root, "tests/golden")
	var diffs []string
	err := filepath.WalkDir(golden, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(golden, p)
		if rel == "tokens.css" {
			return nil
		}
		want, _ := os.ReadFile(p)
		got, err := os.ReadFile(filepath.Join(built, rel))
		if err != nil {
			diffs = append(diffs, rel+": not built")
			return nil
		}
		if !strings.HasSuffix(rel, ".html") {
			if !bytes.Equal(want, got) {
				diffs = append(diffs, rel+": bytes differ")
			}
			return nil
		}
		pagePath := "/" + strings.TrimSuffix(filepath.ToSlash(rel), "index.html")
		if d := firstDiff(normalize(t, want, pagePath), normalize(t, got, pagePath)); d != "" {
			diffs = append(diffs, rel+": "+d)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return diffs
}

func TestBuildMatchesSvelteKitGoldens(t *testing.T) {
	root, _ := filepath.Abs("..")
	built := buildForTest(t, root)
	for _, d := range compareTree(t, root, built) {
		t.Error(d)
	}
}

// The parity check is worth nothing unless it fails on a change: mutate one built page and one feed.
func TestParityFailsOnAChangedPage(t *testing.T) {
	root, _ := filepath.Abs("..")
	built := buildForTest(t, root)
	about := filepath.Join(built, "about/index.html")
	b, _ := os.ReadFile(about)
	os.WriteFile(about, bytes.Replace(b, []byte(">Portfolio</a>"), []byte(">Projects</a>"), 1), 0o644)
	rss := filepath.Join(built, "rss.xml")
	r, _ := os.ReadFile(rss)
	os.WriteFile(rss, bytes.Replace(r, []byte("<language>en-us"), []byte("<language>en-gb"), 1), 0o644)
	diffs := strings.Join(compareTree(t, root, built), "\n")
	for _, want := range []string{"about/index.html: line", "rss.xml: bytes differ"} {
		if !strings.Contains(diffs, want) {
			t.Errorf("parity did not catch the mutation (want %q in diffs):\n%s", want, diffs)
		}
	}
}

func TestNotFoundPageRendersWithoutJavaScript(t *testing.T) {
	root, _ := filepath.Abs("..")
	built := buildForTest(t, root)
	b, err := os.ReadFile(filepath.Join(built, "404.html"))
	if err != nil {
		t.Fatal(err)
	}
	n := normalize(t, b, "/404.html")
	for _, want := range []string{"#404· Unlicensed Thought", "content=noindex", "#Nothing at this address.", "href=/writing/"} {
		if !strings.Contains(n, want) {
			t.Errorf("404.html lacks %q", want)
		}
	}
}

func TestTokensMatchGolden(t *testing.T) {
	root, _ := filepath.Abs("..")
	b, _ := os.ReadFile(filepath.Join(root, "tokens/phosphene.tokens.json"))
	tok, err := ParseTokens(b)
	if err != nil {
		t.Fatal(err)
	}
	css, err := CompileTokens(tok)
	if err != nil {
		t.Fatal(err)
	}
	want, _ := os.ReadFile(filepath.Join(root, "tests/golden/tokens.css"))
	// Only the generator named in the header line changed (scripts/tokens.mjs -> site/tokens.go).
	strip := func(s string) string { return s[strings.Index(s, "\n")+1:] }
	if strip(css) != strip(string(want)) {
		t.Errorf("tokens.css differs from golden:\n%s", firstDiff(strip(string(want)), strip(css)))
	}
}

// The post-build gate refuses a held post that shipped, a missing canonical tag and a non-1:1 logo.
func TestCheckRefusesABadBuild(t *testing.T) {
	root, _ := filepath.Abs("..")
	built := buildForTest(t, root)
	files, err := ReadPosts(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := Check(built, files, goldenDate); err != nil {
		t.Fatalf("good build refused: %v", err)
	}
	files["/src/content/writing/zz-held.md"] = post("title: Held\nsummary: S\ndate: 2026-12-01\npublish: 2099-01-01")
	os.MkdirAll(filepath.Join(built, "writing/zz-held"), 0o755)
	about := filepath.Join(built, "about/index.html")
	b, _ := os.ReadFile(about)
	os.WriteFile(about, bytes.Replace(b, []byte(`rel="canonical"`), []byte(`rel="x"`), 1), 0o644)
	os.WriteFile(filepath.Join(built, "logo.svg"), []byte(`<svg viewBox="0 0 10 20"></svg>`), 0o644)
	err = Check(built, files, goldenDate)
	for _, want := range []string{"zz-held was built", "about/index.html: no canonical", "logo.svg is not 1:1"} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("check missed %q: %v", want, err)
		}
	}
}

func TestBuildTakesTheDateFromTheEnvironmentAndChecksWhatItWrote(t *testing.T) {
	root, _ := filepath.Abs("..")
	t.Setenv("RELEASE_DATE", goldenDate)
	out := t.TempDir()
	if err := Build(Options{Root: root, Out: out, Commit: strings.Repeat("a", 40)}); err != nil {
		t.Fatalf("no Date: %v", err)
	}
	if b, _ := os.ReadFile(filepath.Join(out, "released.txt")); !bytes.Contains(b, []byte("ten-months-as-a-one-person-ai-engineering-org 2026-12-22")) {
		t.Error("RELEASE_DATE was not used")
	}
	t.Setenv("RELEASE_DATE", "23/12/2026")
	if err := Build(Options{Root: root, Out: t.TempDir()}); err == nil || !strings.Contains(err.Error(), "RELEASE_DATE") {
		t.Errorf("bad RELEASE_DATE: %v", err)
	}
	t.Setenv("RELEASE_DATE", goldenDate)
	err := Build(Options{Root: root, Out: t.TempDir(), Date: goldenDate, Commit: "not-a-sha"})
	if err == nil || !strings.Contains(err.Error(), "build.txt is not one 40-char commit sha") {
		t.Errorf("a bad commit was not refused by the post-build check: %v", err)
	}
}

func TestCheckRefusesHeldPostsInFeedsAndAMissingBuild(t *testing.T) {
	root, _ := filepath.Abs("..")
	built := buildForTest(t, root)
	files, _ := ReadPosts(root)
	files["/src/content/writing/zz-held.md"] = post("title: Held\nsummary: S\ndate: 2026-12-01\npublish: 2099-01-01")
	for _, feed := range []string{"rss.xml", "sitemap.xml", "released.txt"} {
		p := filepath.Join(built, feed)
		b, _ := os.ReadFile(p)
		os.WriteFile(p, append(b, []byte("zz-held")...), 0o644)
	}
	os.Remove(filepath.Join(built, "logo.svg"))
	os.WriteFile(filepath.Join(built, "favicon.svg"), []byte(`<svg viewBox="0 0 10 20"></svg>`), 0o644)
	err := Check(built, files, goldenDate)
	for _, want := range []string{"zz-held is in rss.xml", "zz-held is in sitemap.xml", "zz-held is in released.txt", "missing logo.svg", "favicon.svg is not 1:1"} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("check missed %q: %v", want, err)
		}
	}
	if err := Check(filepath.Join(t.TempDir(), "nothing-here"), files, goldenDate); err == nil {
		t.Error("check passed a build directory that does not exist")
	}
}

func TestCheckDoesNotReportAMissingFeedAsHoldingAPost(t *testing.T) {
	root, _ := filepath.Abs("..")
	built := buildForTest(t, root)
	files, _ := ReadPosts(root)
	files["/src/content/writing/zz-held.md"] = post("title: Held\nsummary: S\ndate: 2026-12-01\npublish: 2099-01-01")
	os.Remove(filepath.Join(built, "rss.xml"))
	err := Check(built, files, goldenDate)
	if err == nil || !strings.Contains(err.Error(), "missing rss.xml") || strings.Contains(err.Error(), "is in rss.xml") {
		t.Errorf("got %v", err)
	}
}
