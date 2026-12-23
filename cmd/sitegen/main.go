// sitegen builds unlicensedthought.com into a directory of static files.
//
//	sitegen [--root .] [--out build] [--date YYYY-MM-DD] [--commit SHA]   build the site (commit defaults to HEAD)
//	sitegen schedule [YYYY-MM-DD]                                          list what is queued, soonest first
//	sitegen tokens --check <upstream tokens.json>                          vendored phosphene matches upstream
//
// The release date defaults to RELEASE_DATE, else today in America/Denver.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/unlicensedthought/unlicensed-thought/site"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) > 0 {
		switch args[0] {
		case "schedule":
			return schedule(args[1:])
		case "tokens":
			return tokens(args[1:])
		}
	}
	fs := flag.NewFlagSet("sitegen", flag.ContinueOnError)
	root := fs.String("root", ".", "repo checkout")
	out := fs.String("out", "build", "output directory (replaced)")
	date := fs.String("date", "", "release date YYYY-MM-DD (default RELEASE_DATE, else today in America/Denver)")
	commit := fs.String("commit", "", "commit sha written to build.txt (default git rev-parse HEAD)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *date != "" {
		os.Setenv("RELEASE_DATE", *date)
	}
	d, err := site.Today()
	if err != nil {
		fmt.Fprintln(os.Stderr, "sitegen:", err)
		return 2
	}
	o := *out
	if !filepath.IsAbs(o) {
		o = filepath.Join(*root, o)
	}
	sha := *commit
	if sha == "" {
		b, err := exec.Command("git", "-C", *root, "rev-parse", "HEAD").Output()
		if err != nil {
			fmt.Fprintln(os.Stderr, "sitegen: no --commit and git rev-parse HEAD failed:", err)
			return 1
		}
		sha = strings.TrimSpace(string(b))
	}
	if err := site.Build(site.Options{Root: *root, Out: o, Date: d, Commit: sha}); err != nil {
		fmt.Fprintln(os.Stderr, "sitegen:", err)
		return 1
	}
	fmt.Fprintf(os.Stderr, "sitegen: built %s for %s\n", o, d)
	return 0
}

func schedule(args []string) int {
	if len(args) > 0 {
		os.Setenv("RELEASE_DATE", args[0])
	}
	on, err := site.Today()
	if err != nil {
		fmt.Fprintln(os.Stderr, "schedule:", err)
		return 2
	}
	files, err := site.ReadPosts(".")
	if err != nil {
		fmt.Fprintln(os.Stderr, "schedule:", err)
		return 1
	}
	rows, err := site.Schedule(files, on)
	if err != nil {
		fmt.Fprintln(os.Stderr, "schedule:", err)
		return 1
	}
	for _, r := range rows {
		fmt.Println(r)
	}
	return 0
}

func tokens(args []string) int {
	if len(args) != 2 || args[0] != "--check" {
		fmt.Fprintln(os.Stderr, "usage: sitegen tokens --check <upstream piggy tokens.json>")
		return 2
	}
	pick := func(path string) (string, error) {
		b, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		t, err := site.ParseTokens(b)
		if err != nil {
			return "", err
		}
		p, err := site.PickTokens(t)
		if err != nil {
			return "", err
		}
		return site.CanonicalJSON(p), nil
	}
	a, err := pick("tokens/phosphene.tokens.json")
	if err != nil {
		fmt.Fprintln(os.Stderr, "tokens --check: FAIL", err)
		return 1
	}
	b, err := pick(args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "tokens --check: FAIL", err)
		return 2
	}
	if a != b {
		fmt.Fprintln(os.Stderr, "tokens --check: FAIL vendored phosphene differs from upstream; re-vendor it")
		return 1
	}
	fmt.Println("tokens --check: OK vendored phosphene matches upstream")
	return 0
}
