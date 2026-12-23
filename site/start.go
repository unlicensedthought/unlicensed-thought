package site

import (
	"fmt"
	"strings"
)

type StartEntry struct {
	Slug   string
	Proves string
	Post   Post
}

type Group struct {
	Title   string
	Short   string
	Why     string
	Entries []StartEntry
}

var Groups = []Group{
	{
		Title: "Agents need a leash you can test",
		Short: "Agents and gates",
		Why:   "Agents write code faster than anyone can review it, so the checks around them have to be shown to fail on bad input, not just shown to exist.",
		Entries: []StartEntry{
			{Slug: "ten-months-as-a-one-person-ai-engineering-org", Proves: "Ten months of agent-built commits, the incidents each lesson cost, and why turning the volume down mattered more."},
			{Slug: "success-rate-100-percent", Proves: "Four incidents that reported green while failing, and the negative proofs that make a green result mean something."},
			{Slug: "six-guards-that-had-never-been-shown-to-fail", Proves: "Most of my own guards had never blocked anything, and one habit found that out."},
			{Slug: "a-commit-gate-you-can-watch-fail", Proves: "Each gate is published with the bad input it blocks."},
			{Slug: "a-merge-queue-that-only-ships-what-it-verified", Proves: "Trunk only moves to the exact commit the checks ran on."},
			{Slug: "two-gates-that-wanted-opposite-things", Proves: "When two gates disagree, run each one where it runs and bisect the input."},
			{Slug: "my-agent-transcripts-were-deleting-themselves", Proves: "An agent's transcript is an audit log, and the default keeps it for 30 days."},
			{Slug: "three-p0s-that-looked-wired", Proves: "Code that looks wired up can be a stub that returns true."},
			{Slug: "mutation-testing-scoped-to-a-diff", Proves: "A green suite is checked against the bugs it should catch."},
		},
	},
	{
		Title: "Routing models when providers fail",
		Short: "Model routing",
		Why:   "Running across many providers means planning for their failures, their prices and their quirks.",
		Entries: []StartEntry{
			{Slug: "3380-provider-failures-in-a-row-were-a-policy-failure", Proves: "A learning router needs a rule for a provider that is down, not just a score."},
			{Slug: "cost-in-the-reward-once", Proves: "Cost goes into the routing reward once, measured on real calls."},
			{Slug: "temperature-does-nothing-on-reasoning-models", Proves: "The same parameter means different things per provider, and a library that handles it."},
			{Slug: "my-abortsignal-was-correct-and-the-call-still-hung", Proves: "A correct timeout still hung, and the deadline that does not."},
		},
	},
	{
		Title: "Evals that refuse to pass by accident",
		Short: "Evals",
		Why:   "An evaluation that fails open is worse than none, because it is trusted.",
		Entries: []StartEntry{
			{Slug: "how-goldenwatch-refuses-a-release", Proves: "Six quiet ways a golden-set check goes wrong, each refused."},
			{Slug: "the-weekly-report-that-printed-a-regression-for-three-weeks", Proves: "A 24-point regression a weekly report printed, and the gate that catches it on the first run."},
			{Slug: "a-test-that-refuses-to-ship-an-llm-stage", Proves: "An LLM stage with no measured verdict cannot pass the test suite."},
			{Slug: "caching-made-my-rewrite-pipeline-cost-more", Proves: "Measuring before trusting the obvious optimization."},
			{Slug: "a-red-team-that-has-to-quote-its-sources", Proves: "One unsourced quote fails the whole red-team run."},
			{Slug: "an-on-device-llm-as-autocorrect", Proves: "What a small on-device model can and cannot be trusted with."},
		},
	},
	{
		Title: "Heavy work on small hardware",
		Short: "Small hardware",
		Why:   "Running many agents on a few machines takes admission control, not hope.",
		Entries: []StartEntry{
			{Slug: "admission-by-reservation-not-instantaneous-load", Proves: "Jobs reserve their peak before they start, so a machine is never overbooked."},
			{Slug: "a-durable-object-in-front-of-a-gpu-node", Proves: "Queueing and recovery in front of a GPU box that sleeps and drops off."},
			{Slug: "testing-firmware-logic-on-a-laptop-with-a-port", Proves: "Moving logic behind an interface so it can be tested without the hardware."},
		},
	},
	{
		Title: "Keeping the surface safe",
		Short: "Security",
		Why:   "Data, access and dependencies are where a fast-moving system leaks.",
		Entries: []StartEntry{
			{Slug: "redact-before-the-model-restore-after", Proves: "Personal data never reaches the model, and the test plants it to prove so."},
			{Slug: "80-access-apps-and-one-wildcard", Proves: "Access provisioned from config and audited as a whole."},
			{Slug: "patching-a-redos-in-picomatch-without-forking-the-world", Proves: "Fixing an upstream advisory with the smallest possible change."},
			{Slug: "porting-a-python-gate-to-go-with-golden-files", Proves: "Replacing a tool with byte-for-byte proof that nothing changed."},
		},
	},
}

// Resolve places every published post in exactly one start-page group and fails on any post it cannot place.
func Resolve(all []Post, held map[string]bool) ([]Group, error) {
	bySlug := map[string]Post{}
	for _, p := range all {
		bySlug[p.Slug] = p
	}
	listed := map[string]bool{}
	out := make([]Group, 0, len(Groups))
	for _, g := range Groups {
		ng := Group{Title: g.Title, Short: g.Short, Why: g.Why}
		for _, e := range g.Entries {
			if held[e.Slug] {
				continue
			}
			p, ok := bySlug[e.Slug]
			if !ok {
				return nil, fmt.Errorf("start page lists unknown post %s", e.Slug)
			}
			if listed[e.Slug] {
				return nil, fmt.Errorf("start page lists %s twice", e.Slug)
			}
			listed[e.Slug] = true
			ng.Entries = append(ng.Entries, StartEntry{Slug: e.Slug, Proves: e.Proves, Post: p})
		}
		out = append(out, ng)
	}
	var missing []string
	for _, p := range all {
		if !p.Draft && !listed[p.Slug] {
			missing = append(missing, p.Slug)
		}
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("start page is missing published posts: %s", strings.Join(missing, ", "))
	}
	return out, nil
}
