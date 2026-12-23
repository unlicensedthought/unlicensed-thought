package site

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var (
	viewBoxRe = regexp.MustCompile(`viewBox="-?[\d.]+ -?[\d.]+ ([\d.]+) ([\d.]+)"`)
	shaLineRe = regexp.MustCompile(`^[0-9a-f]{40}\n$`)
	pageNeeds = []struct {
		what string
		re   *regexp.Regexp
	}{
		{"<title>", regexp.MustCompile(`<title>[^<]+</title>`)},
		{"meta description", regexp.MustCompile(`<meta name="description" content="[^"]+"`)},
		{"canonical", regexp.MustCompile(`<link rel="canonical" href="https://unlicensedthought\.com/[^"]*"`)},
		{"og:title", regexp.MustCompile(`property="og:title"`)},
		{"og:image", regexp.MustCompile(`property="og:image" content="https://unlicensedthought\.com/og\.png"`)},
		{"prerendered body text", regexp.MustCompile(`(?s)<main[^>]*>.*<h1[^>]*>[^<]+`)},
	}
	buildNeeds = []string{"index.html", "writing/index.html", "start/index.html", "portfolio/index.html", "about/index.html", "404.html", "rss.xml", "sitemap.xml", "robots.txt", "_headers", "og.png", "favicon.svg", "build.txt", "released.txt", "logo.svg", "site.css", "site.js"}
)

// Check is the post-build gate: every page carries the tags crawlers and link previews read, drafts and posts
// scheduled after the release date never ship, every logo file stays 1:1, and build.txt names one commit.
func Check(out string, files map[string]string, on string) error {
	var fail []string
	for _, need := range buildNeeds {
		if _, err := os.Stat(filepath.Join(out, need)); err != nil {
			fail = append(fail, "missing "+need)
		}
	}
	pages := 0
	err := filepath.WalkDir(out, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".html") || strings.HasSuffix(p, "404.html") {
			return err
		}
		pages++
		h, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		for _, n := range pageNeeds {
			if !n.re.Match(h) {
				fail = append(fail, fmt.Sprintf("%s: no %s", p, n.what))
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	held, err := Held(files, on)
	if err != nil {
		return err
	}
	slugs := make([]string, 0, len(held))
	for s := range held {
		slugs = append(slugs, s)
	}
	sort.Strings(slugs)
	for _, slug := range slugs {
		if _, err := os.Stat(filepath.Join(out, "writing", slug)); err == nil {
			fail = append(fail, fmt.Sprintf("draft or scheduled post %s was built", slug))
		}
		for _, feed := range []string{"rss.xml", "sitemap.xml", "released.txt"} {
			b, err := os.ReadFile(filepath.Join(out, feed))
			if err == nil && strings.Contains(string(b), slug) {
				fail = append(fail, fmt.Sprintf("draft or scheduled post %s is in %s", slug, feed))
			}
		}
	}
	if b, err := os.ReadFile(filepath.Join(out, "build.txt")); err == nil && !shaLineRe.Match(b) {
		fail = append(fail, "build.txt is not one 40-char commit sha and a newline")
	}
	for _, f := range []string{"logo.svg", "favicon.svg"} {
		b, err := os.ReadFile(filepath.Join(out, f))
		if err != nil {
			continue
		}
		m := viewBoxRe.FindSubmatch(b)
		if m == nil || string(m[1]) != string(m[2]) {
			fail = append(fail, f+" is not 1:1")
		}
	}
	if len(fail) > 0 {
		return errors.New(fmt.Sprintf("check-build: FAIL (%d)\n  %s", len(fail), strings.Join(fail, "\n  ")))
	}
	fmt.Fprintf(os.Stderr, "check-build: OK (%d pages, %d draft or scheduled post(s) withheld)\n", pages, len(held))
	return nil
}

// Schedule lists what is written but not out yet, soonest first: "<date> post <slug>" or "<date> update <slug>".
func Schedule(files map[string]string, on string) ([]string, error) {
	var rows []string
	names := make([]string, 0, len(files))
	for f := range files {
		names = append(names, f)
	}
	sort.Strings(names)
	for _, f := range names {
		p, err := ParsePost(f, files[f])
		if err != nil {
			return nil, err
		}
		if p.Draft {
			continue
		}
		if p.Publish != "" && p.Publish > on {
			rows = append(rows, fmt.Sprintf("%s post %s", p.Publish, p.Slug))
		}
		for _, u := range p.Updates {
			if u.Date > on {
				rows = append(rows, fmt.Sprintf("%s update %s", u.Date, p.Slug))
			}
		}
	}
	sort.Strings(rows)
	return rows, nil
}
