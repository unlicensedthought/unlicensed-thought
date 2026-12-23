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
		"/w/0.md": post("title: D\nsummary: S\ndate: 2026-11-02\npublish: 2027-03-01\ndraft: true"),
		"/w/e.md": post("title: E\nsummary: S\ndate: 2026-11-02\npublish: 2026-12-01\nupdates:\n  - date: 2026-12-23\n    text: Today."),
		"/w/f.md": post("title: F\nsummary: S\ndate: 2026-11-02\npublish: 2026-12-23"),
	}
	rows, err := Schedule(files, "2026-12-23")
	if err != nil {
		t.Fatal(err)
	}
	// A draft (first in file order) is skipped, not the end of the list; anything out today or earlier is not queued.
	if got := strings.Join(rows, "|"); got != "2027-01-05 post b|2027-01-12 post a|2027-02-01 update b" {
		t.Errorf("schedule %s", got)
	}
}

func TestTitleTiesSortLikeLocaleCompare(t *testing.T) {
	files := map[string]string{
		"/w/b.md": post("title: beta\nsummary: S\ndate: 2026-11-15"),
		"/w/a.md": post("title: Alpha\nsummary: S\ndate: 2026-11-15"),
		"/w/c.md": post("title: Alpha\nsummary: S2\ndate: 2026-11-15"),
		"/w/d.md": post("title: alpha\nsummary: S\ndate: 2026-11-15"),
	}
	// localeCompare: case-insensitive first (Alpha before beta), lowercase before uppercase on a tie.
	if got := slugs(mustCollect(t, files, false, "2026-12-23")); got != "d,a,c,b" {
		t.Errorf("order %s", got)
	}
}

func TestADraftFirstInFileOrderDoesNotHideTheRest(t *testing.T) {
	files := map[string]string{
		"/w/0-wip.md": post("title: Wip\nsummary: S\ndate: 2026-07-01\ndraft: true\npublish: 2027-01-02"),
		"/w/1-wip.md": post("title: Wip2\nsummary: S\ndate: 2026-07-01\ndraft: true\npublish: 2027-01-03"),
		"/w/new.md":   post("title: New\nsummary: S\ndate: 2026-06-01"),
	}
	// Two drafts scheduled a day apart are not paced: only posts that will go out count.
	if got := slugs(mustCollect(t, files, false, "2026-12-23")); got != "new" {
		t.Errorf("got %q", got)
	}
}

func TestPacingCountsOnlyWhatIsStillQueued(t *testing.T) {
	ok := map[string]string{
		"/w/a.md": post("title: A\nsummary: S\ndate: 2026-11-01\npublish: 2027-01-24"),
		"/w/b.md": post("title: B\nsummary: S\ndate: 2026-11-01\npublish: 2027-01-10"),
		"/w/c.md": post("title: C\nsummary: S\ndate: 2026-11-01\npublish: 2027-01-17"),
		"/w/d.md": post("title: D\nsummary: S\ndate: 2026-11-01\npublish: 2026-12-23"),
		"/w/e.md": post("title: E\nsummary: S\ndate: 2026-11-01\npublish: 2026-12-25"),
	}
	// b, c, a are exactly a week apart once sorted; d goes out today, so only e and b (16 days) are queued with it.
	if _, err := Collect(ok, false, "2026-12-23"); err != nil {
		t.Errorf("a week apart and a post out today were refused: %v", err)
	}
	if out := mustCollect(t, ok, false, "2026-12-23"); slugs(out) != "d" {
		t.Errorf("released on its day: got %s", slugs(out))
	}
	tight := map[string]string{
		"/w/a.md": post("title: A\nsummary: S\ndate: 2026-11-01\npublish: 2027-01-16"),
		"/w/b.md": post("title: B\nsummary: S\ndate: 2026-11-01\npublish: 2027-01-10"),
	}
	_, err := Collect(tight, false, "2026-12-23")
	wantErr(t, err, "6 days apart")
}

func TestUpdatesSortByDateAndNeedText(t *testing.T) {
	files := map[string]string{
		"/w/out.md": post("title: Out\nsummary: S\ndate: 2026-04-01\nupdates:\n  - date: 2026-12-08\n    text: Later.\n  - date: 2026-12-01\n    text: Earlier."),
	}
	p := mustCollect(t, files, false, "2026-12-23")[0]
	if p.Updates[0].Date != "2026-12-01" || p.Updates[1].Date != "2026-12-08" || p.Updated != "2026-12-08" {
		t.Errorf("updates %+v updated %s", p.Updates, p.Updated)
	}
	_, err := ParsePost("/w/x.md", post(okFM+"\nupdates:\n  - date: 2026-12-01"))
	wantErr(t, err, `updates\[0\] needs date YYYY-MM-DD and text`)
}

func TestInlineUpdatesKeepParagraphsWhenThereAreSeveral(t *testing.T) {
	one, _ := renderInline("Added an *idle* timer.")
	two, _ := renderInline("First.\n\nSecond.")
	head, _ := renderInline("# Heading")
	if one != "Added an <em>idle</em> timer." {
		t.Errorf("one paragraph: %q", one)
	}
	if two != "<p>First.</p>\n<p>Second.</p>" {
		t.Errorf("two paragraphs: %q", two)
	}
	if head != "<h1>Heading</h1>" {
		t.Errorf("heading: %q", head)
	}
}

func TestAPostReleasedTodayIsNotHeld(t *testing.T) {
	files := map[string]string{"/w/a.md": post("title: A\nsummary: S\ndate: 2026-11-01\npublish: 2026-12-23")}
	if h, _ := Held(files, "2026-12-23"); len(h) != 0 {
		t.Errorf("held on its own day: %v", h)
	}
	if h, _ := Held(files, "2026-12-22"); !h["a"] {
		t.Errorf("not held the day before: %v", h)
	}
}

func TestInlineKeepsBlocksThatAreNotOneParagraph(t *testing.T) {
	got, _ := renderInline("# H\n\nb")
	if got != "<h1>H</h1>\n<p>b</p>" {
		t.Errorf("heading then paragraph: %q", got)
	}
}

func TestUpdatesOnTheSameDayKeepTheirOrder(t *testing.T) {
	files := map[string]string{
		"/w/out.md": post("title: Out\nsummary: S\ndate: 2026-04-01\nupdates:\n  - date: 2026-12-08\n    text: First.\n  - date: 2026-12-08\n    text: Second."),
	}
	p := mustCollect(t, files, false, "2026-12-23")[0]
	if p.Updates[0].HTML != "First." || p.Updates[1].HTML != "Second." {
		t.Errorf("same-day updates reordered: %+v", p.Updates)
	}
}
