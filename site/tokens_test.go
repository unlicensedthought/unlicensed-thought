package site

import (
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

func compiledTokens(t *testing.T) (string, *Obj) {
	t.Helper()
	root, _ := filepath.Abs("..")
	b, err := os.ReadFile(filepath.Join(root, "tokens/phosphene.tokens.json"))
	if err != nil {
		t.Fatal(err)
	}
	tok, err := ParseTokens(b)
	if err != nil {
		t.Fatal(err)
	}
	css, err := CompileTokens(tok)
	if err != nil {
		t.Fatal(err)
	}
	return css, tok
}

func tokenVar(css, name string) string {
	m := regexp.MustCompile(`--ut-` + regexp.QuoteMeta(name) + `: ([^;]+);`).FindStringSubmatch(css)
	if m == nil {
		return ""
	}
	return m[1]
}

// WCAG 2.x relative luminance and contrast ratio.
func luminance(hex string) float64 {
	var c [3]float64
	for i := range c {
		v, _ := strconv.ParseUint(hex[1+2*i:3+2*i], 16, 8)
		x := float64(v) / 255
		if x <= 0.03928 {
			c[i] = x / 12.92
		} else {
			c[i] = math.Pow((x+0.055)/1.055, 2.4)
		}
	}
	return 0.2126*c[0] + 0.7152*c[1] + 0.0722*c[2]
}

func contrast(a, b string) float64 {
	l := []float64{luminance(a), luminance(b)}
	sort.Float64s(l)
	return (l[1] + 0.05) / (l[0] + 0.05)
}

func TestTokensCompileThePhospheneValues(t *testing.T) {
	css, _ := compiledTokens(t)
	for name, want := range map[string]string{"surface-bg": "#04080c", "text-body": "#cfe6f2", "accent": "#36d2e6", "focus": "#e6a836"} {
		if got := tokenVar(css, name); got != want {
			t.Errorf("--ut-%s = %q, want %q", name, got, want)
		}
	}
}

func TestTokensFailLoudOnAnUnresolvedReference(t *testing.T) {
	_, tok := compiledTokens(t)
	sem, err := objAt(tok, "semantic", "phosphene")
	if err != nil {
		t.Fatal(err)
	}
	sem.Set("accent", "{primitive.phosphene.nope}")
	if _, err := CompileTokens(tok); err == nil || !strings.Contains(err.Error(), "unresolved token reference") {
		t.Errorf("got %v", err)
	}
}

func TestTokensMeetContrast(t *testing.T) {
	css, _ := compiledTokens(t)
	for _, surface := range []string{"surface-bg", "surface-card", "surface-raised"} {
		for _, text := range []string{"text-body", "text-secondary", "text-label", "text-meta", "accent"} {
			if r := contrast(tokenVar(css, text), tokenVar(css, surface)); r < 4.5 {
				t.Errorf("%s on %s is %.2f:1, under WCAG AA 4.5:1", text, surface, r)
			}
		}
		if r := contrast(tokenVar(css, "focus"), tokenVar(css, surface)); r < 3 {
			t.Errorf("focus ring on %s is %.2f:1, under 3:1", surface, r)
		}
	}
}

func TestContrastCheckRejectsAFailingPair(t *testing.T) {
	if r := contrast("#173040", "#04080c"); r >= 4.5 {
		t.Errorf("contrast check passed a failing pair: %.2f", r)
	}
}

func TestTokenParityComparesOnlyThePickedSubset(t *testing.T) {
	_, a := compiledTokens(t)
	_, b := compiledTokens(t)
	pa, _ := PickTokens(a)
	pb, _ := PickTokens(b)
	if CanonicalJSON(pa) != CanonicalJSON(pb) {
		t.Fatal("same token set picks differently")
	}
	sem, _ := objAt(b, "semantic", "phosphene")
	sem.Set("accent", "#000000")
	pb, _ = PickTokens(b)
	if CanonicalJSON(pa) == CanonicalJSON(pb) {
		t.Error("parity missed a changed semantic token")
	}
}

func TestTokensSkipDollarKeysAmongTheRoles(t *testing.T) {
	css, tok := compiledTokens(t)
	sem, _ := objAt(tok, "semantic", "phosphene")
	sem.Keys = append([]string{"$description"}, sem.Keys...)
	sem.Vals["$description"] = "not a role"
	got, err := CompileTokens(tok)
	if err != nil {
		t.Fatal(err)
	}
	if got != css {
		t.Errorf("a $ key changed the output:\n%s", firstDiff(css, got))
	}
}
