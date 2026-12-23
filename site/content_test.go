package site

import (
	"regexp"
	"strings"
	"testing"
)

func post(fm string, body ...string) string {
	b := "Hello world."
	if len(body) > 0 {
		b = body[0]
	}
	return "---\n" + fm + "\n---\n" + b
}

const okFM = "title: T\nsummary: S\ndate: 2026-11-18"

func slugs(ps []Post) string {
	s := make([]string, len(ps))
	for i, p := range ps {
		s[i] = p.Slug
	}
	return strings.Join(s, ",")
}

func mustCollect(t *testing.T, files map[string]string, drafts bool, on string) []Post {
	t.Helper()
	ps, err := Collect(files, drafts, on)
	if err != nil {
		t.Fatal(err)
	}
	return ps
}

func wantErr(t *testing.T, err error, re string) {
	t.Helper()
	if err == nil || !regexp.MustCompile(re).MatchString(err.Error()) {
		t.Errorf("want error matching %q, got %v", re, err)
	}
}

func TestParsesFrontmatterReadingTimeAndHTML(t *testing.T) {
	p, err := ParsePost("/src/content/writing/a-post.md", post(okFM, strings.Repeat("word ", 460)))
	if err != nil {
		t.Fatal(err)
	}
	if p.Slug != "a-post" || p.Title != "T" || p.Date != "2026-11-18" || p.Minutes != 2 || p.Draft {
		t.Errorf("parsed %+v", p)
	}
	if !strings.Contains(p.HTML, "<p>") {
		t.Errorf("html %q has no <p>", p.HTML)
	}
}

func TestOrdersSameDatePostsByTitle(t *testing.T) {
	files := map[string]string{
		"/w/b.md": post("title: Beta\nsummary: S\ndate: 2026-11-15"),
		"/w/a.md": post("title: Alpha\nsummary: S\ndate: 2026-11-15"),
		"/w/c.md": post("title: Gamma\nsummary: S\ndate: 2026-11-16"),
	}
	if got := slugs(mustCollect(t, files, false, "2026-12-23")); got != "c,a,b" {
		t.Errorf("order %s", got)
	}
}

func TestRefusesMissingFieldBadDateBadSlug(t *testing.T) {
	_, err := ParsePost("/x/a.md", post("title: T\ndate: 2026-11-18"))
	wantErr(t, err, "summary")
	_, err = ParsePost("/x/a.md", post("title: T\nsummary: S\ndate: 11/18/2026"))
	wantErr(t, err, "YYYY-MM-DD")
	_, err = ParsePost("/x/Bad_Slug.md", post(okFM))
	wantErr(t, err, "slug")
	_, err = ParsePost("/x/a.md", "no frontmatter")
	wantErr(t, err, "frontmatter")
}

func TestDropsDraftsSortsNewestFirstRefusesDuplicates(t *testing.T) {
	files := map[string]string{
		"/w/old.md": post("title: Old\nsummary: S\ndate: 2026-01-01"),
		"/w/new.md": post("title: New\nsummary: S\ndate: 2026-06-01"),
		"/w/wip.md": post("title: Wip\nsummary: S\ndate: 2026-07-01\ndraft: true"),
	}
	if got := slugs(mustCollect(t, files, false, "2026-12-23")); got != "new,old" {
		t.Errorf("without drafts %s", got)
	}
	if got := slugs(mustCollect(t, files, true, "2026-12-23")); got != "wip,new,old" {
		t.Errorf("with drafts %s", got)
	}
	_, err := Collect(map[string]string{"/a/x.md": post(okFM), "/b/x.md": post(okFM)}, false, "2026-12-23")
	wantErr(t, err, "duplicate")
}

func TestHoldsPostUntilPublishAndUpdateUntilItsDate(t *testing.T) {
	files := map[string]string{
		"/w/out.md":  post("title: Out\nsummary: S\ndate: 2026-04-01\nopen: [No idle timer.]\nupdates:\n  - date: 2026-12-08\n    text: Added an *idle* timer.\n    closes: No idle timer."),
		"/w/soon.md": post("title: Soon\nsummary: S\ndate: 2026-11-03\npublish: 2026-12-01"),
	}
	before := mustCollect(t, files, false, "2026-11-30")
	if slugs(before) != "out" {
		t.Fatalf("before %s", slugs(before))
	}
	if o := before[0]; len(o.Open) != 1 || o.Open[0] != "No idle timer." || len(o.Updates) != 0 || o.Updated != "" {
		t.Errorf("before: %+v", o)
	}
	held, err := Held(files, "2026-11-30")
	if err != nil || len(held) != 1 || !held["soon"] {
		t.Errorf("held %v %v", held, err)
	}
	after := mustCollect(t, files, false, "2026-12-08")
	if slugs(after) != "soon,out" {
		t.Fatalf("after %s", slugs(after))
	}
	if after[0].Released != "2026-12-01" {
		t.Errorf("released %s", after[0].Released)
	}
	out := after[1]
	if len(out.Open) != 0 || out.Updated != "2026-12-08" {
		t.Errorf("out: %+v", out)
	}
	if !strings.Contains(out.Updates[0].HTML, "<em>idle</em>") {
		t.Errorf("update html %q", out.Updates[0].HTML)
	}
	if h, _ := Held(files, "2026-12-08"); len(h) != 0 {
		t.Errorf("still held %v", h)
	}
}

func TestRefusesScheduledPostsUnderAWeekApartAndUpdatesThatCloseNothing(t *testing.T) {
	files := map[string]string{
		"/w/a.md": post("title: A\nsummary: S\ndate: 2026-11-01\npublish: 2026-12-01"),
		"/w/b.md": post("title: B\nsummary: S\ndate: 2026-11-02\npublish: 2026-12-05"),
	}
	_, err := Collect(files, false, "2026-11-25")
	wantErr(t, err, "4 days apart")
	if got := slugs(mustCollect(t, files, false, "2026-12-05")); got != "b,a" {
		t.Errorf("after both are out %s", got)
	}
	_, err = ParsePost("/w/c.md", post(okFM+"\nupdates:\n  - date: 2026-12-01\n    text: T\n    closes: nope"))
	wantErr(t, err, "not in open")
}

func TestRefusesABadReleaseDate(t *testing.T) {
	t.Setenv("RELEASE_DATE", "12/23/2026")
	_, err := Today()
	wantErr(t, err, "RELEASE_DATE must be YYYY-MM-DD")
}

func TestScheduleListsWhatIsQueuedSoonestFirst(t *testing.T) {
	files := map[string]string{
		"/w/a.md": post("title: A\nsummary: S\ndate: 2026-11-01\npublish: 2027-01-12"),
		"/w/b.md": post("title: B\nsummary: S\ndate: 2026-11-02\npublish: 2027-01-05\nupdates:\n  - date: 2027-02-01\n    text: More."),
		"/w/d.md": post("title: D\nsummary: S\ndate: 2026-11-02\npublish: 2027-03-01\ndraft: true"),
	}
	rows, err := Schedule(files, "2026-12-23")
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(rows, "|"); got != "2027-01-05 post b|2027-01-12 post a|2027-02-01 update b" {
		t.Errorf("schedule %s", got)
	}
}
