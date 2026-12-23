package site

const (
	SiteName        = "Unlicensed Thought"
	SiteAuthor      = "Adam Scheurer"
	SiteURL         = "https://unlicensedthought.com"
	SiteDescription = "AI evaluation and routing infrastructure, built by someone who came to it from industrial operations."
	LinkGitHub      = "https://github.com/unlicensedthought"
	LinkLinkedIn    = "https://www.linkedin.com/in/adamscheurer/"
)

type NavItem struct{ Href, Label string }

var Nav = []NavItem{
	{"/start/", "Start here"},
	{"/writing/", "Writing"},
	{"/portfolio/", "Portfolio"},
	{"/about/", "About"},
}

func Abs(path string) string { return SiteURL + path }

// Each card answers: what it does, which failure it addresses, how it is evaluated.
type Project struct{ Name, Href, What, Failure, Evaluated, Stack string }

var Projects = []Project{
	{
		Name:      "armwright",
		Href:      "https://github.com/unlicensedthought/armwright",
		What:      "Online, cost-aware model routing with a cascade tier gate and a per-provider circuit breaker.",
		Failure:   "A provider degrades or costs climb, and every request keeps paying for it.",
		Evaluated: "A seeded 20,000-call replay against four synthetic arms compares it with always-frontier, cheapest, random and an oracle. A simulation, labeled as one; 20 tests cover the cascade and breaker.",
		Stack:     "TypeScript · PolyForm Noncommercial 1.0.0",
	},
	{
		Name:      "goldenwatch",
		Href:      "https://github.com/unlicensedthought/goldenwatch",
		What:      "Golden-set regression harness for LLM output, with a baseline gate.",
		Failure:   "A prompt or model change quietly makes answers worse and ships anyway.",
		Evaluated: "Fails closed: a budget-cut run is incomplete, an edited golden set is incomparable, a crashed job sends a could-not-run notice, and detectionPower says when a set is too small to see the drop.",
		Stack:     "TypeScript · PolyForm Noncommercial 1.0.0",
	},
}

// Each figure links to the post that holds its receipt; the home page leaves those posts out of its recent list.
type ProofItem struct{ Figure, Post, Text string }

var Proof = []ProofItem{
	{"3,380", "3380-provider-failures-in-a-row-were-a-policy-failure", `failures in a row to a provider with no credit left, until "stop trying" moved out of the bandit score and into one routing gate`},
	{"6 in a day", "six-guards-that-had-never-been-shown-to-fail", "guards in my own repos that had never been shown to fail; now every gate gets a known-bad input before I trust it"},
	{"1 commit", "a-merge-queue-that-only-ships-what-it-verified", "built, verified and pushed by my merge queue, so trunk only moves to the commit its checks ran on"},
}
