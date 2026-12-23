package site

import (
	"path/filepath"
	"regexp"
	"testing"
)

func liveContent(t *testing.T, on string) ([]Post, map[string]bool, map[string]string) {
	t.Helper()
	root, _ := filepath.Abs("..")
	files, err := ReadPosts(root)
	if err != nil {
		t.Fatal(err)
	}
	all, err := Collect(files, false, on)
	if err != nil {
		t.Fatal(err)
	}
	held, err := Held(files, on)
	if err != nil {
		t.Fatal(err)
	}
	return all, held, files
}

func count(gs []Group) int {
	n := 0
	for _, g := range gs {
		n += len(g.Entries)
	}
	return n
}

func TestStartListsEveryPublishedPostOnce(t *testing.T) {
	today, err := Today()
	if err != nil {
		t.Fatal(err)
	}
	all, held, _ := liveContent(t, today)
	gs, err := Resolve(all, held)
	if err != nil {
		t.Fatal(err)
	}
	if count(gs) != len(all) {
		t.Errorf("start lists %d of %d posts", count(gs), len(all))
	}
}

func TestStartRefusesAPublishedPostItDoesNotList(t *testing.T) {
	today, _ := Today()
	all, held, _ := liveContent(t, today)
	extra := all[0]
	extra.Slug = "a-new-post-nobody-placed"
	_, err := Resolve(append(append([]Post{}, all...), extra), held)
	if err == nil || !regexp.MustCompile(`missing published posts: a-new-post-nobody-placed`).MatchString(err.Error()) {
		t.Errorf("got %v", err)
	}
}

func TestStartRefusesASlugThatIsNotAPost(t *testing.T) {
	today, _ := Today()
	all, held, _ := liveContent(t, today)
	var live string
	for _, g := range Groups {
		for _, e := range g.Entries {
			if live == "" && !held[e.Slug] {
				live = e.Slug
			}
		}
	}
	var rest []Post
	for _, p := range all {
		if p.Slug != live {
			rest = append(rest, p)
		}
	}
	_, err := Resolve(rest, held)
	if err == nil || !regexp.MustCompile(`unknown post`).MatchString(err.Error()) {
		t.Errorf("got %v", err)
	}
}

func TestStartListsAScheduledPostOnlyOnItsDay(t *testing.T) {
	today, _ := Today()
	all, _, _ := liveContent(t, today)
	later, heldLater, _ := liveContent(t, "2099-01-01")
	gs, err := Resolve(later, heldLater)
	if err != nil {
		t.Fatal(err)
	}
	if count(gs) != len(later) || len(later) < len(all) {
		t.Errorf("2099: start lists %d of %d posts (today %d)", count(gs), len(later), len(all))
	}
}

func TestStartSkipsAHeldPostAndKeepsTheRestOfItsGroup(t *testing.T) {
	all, held, _ := liveContent(t, goldenDate)
	held[Groups[0].Entries[0].Slug] = true
	var rest []Post
	for _, p := range all {
		if !held[p.Slug] {
			rest = append(rest, p)
		}
	}
	gs, err := Resolve(rest, held)
	if err != nil {
		t.Fatal(err)
	}
	want := 0
	for _, e := range Groups[0].Entries {
		if !held[e.Slug] {
			want++
		}
	}
	if count(gs) != len(rest) || len(gs[0].Entries) != want || want >= len(Groups[0].Entries) {
		t.Errorf("start lists %d of %d; first group %d", count(gs), len(rest), len(gs[0].Entries))
	}
}
