---
title: "Success rate 100%: four green results that were failing the whole time"
summary: An alert path, a timeout, a model router and six guards all looked fine while they failed, and what I do now so a green result means something.
date: 2026-12-23
publish: 2026-12-29
tags: [reliability, testing, security, llm]
---

When a dashboard tells me something's at 100%, I don't relax anymore. I go look. Call it scar tissue. This post is where the scars came from.

This year I've written up four incidents from my own projects. On the surface they've got nothing in common: an audit of a Workers app, a timeout, a model router, and one bad day of guards. Read them back to back, though, and it's the same story four times. Something reported success, or reported nothing at all, which I read as success. And the thing underneath was failing the whole time.

Here's the pattern, one incident at a time. Then what I changed.

## Silence counted as a pass

The first is in [Three P0s that looked wired](/writing/three-p0s-that-looked-wired/). A Worker forwarded drift alerts to another of my Workers over a service binding, and it never set an `Authorization` header. Every alert came back 401 and was silently dropped. Nothing crashed. Nothing arrived.

From where I sat, that looked exactly like a quiet week. There were no errors at the call site and no alerts in the queue. The only sign that something was wrong was the alert I wasn't getting, and you can't notice a missing thing by staring at the place it isn't.

The same audit found a token validator that returned `true` for any string, called by code that stored the answer in a variable it never read. It also found a secret rotator whose read and save functions returned constants. The save wrote a log line saying the secrets were updated. It updated nothing. That log line was the green light, and the function that was failing wrote it about itself.

What stung most was that I'd labeled the stubs. They carried KNOWN DEFICIENCY comments. A comment doesn't fail a build, though, and it doesn't show up in the line that says the rotation succeeded.

## The test agreed with me

The second is [My AbortSignal was correct and the call still hung](/writing/my-abortsignal-was-correct-and-the-call-still-hung/). A model call hung for about six hours. I found a real gap (the abort timer was cleared when the headers arrived, so the body read had no deadline), fixed it, wrote a test, and the test passed.

Then a different step, on a deploy that already had the fix, hung for another six hours. Same symptom.

Was the fix wrong? No. The test was green because I'd written the fake to behave the way I hoped the runtime would. My fake body read listened for the abort and rejected. The real one, on that runtime, didn't. So the test was a careful check of my assumption and no check at all of the bug. A passing test is a report too, and this one was reporting on a world that didn't exist.

The fix was to stop relying on the signal and race the call against an independent timer. But the part I'd keep is the test that matters now: a call that never settles and never looks at its signal. Swap the race for abort-only handling and that test hangs. It's built around the worst case, not the hoped-for one.

## The number was right and nothing read it

The third, [3,380 consecutive provider failures were a policy failure](/writing/3380-provider-failures-in-a-row-were-a-policy-failure/), is the odd one out, and I think it's the most useful. Here the report wasn't lying. A baseline report listed one provider's arms at 0% success over "3,380+" samples. The bandit's failure signal was accurate the whole time.

The router kept sending traffic anyway. The provider's credits had run out, and a bandit treats failure as a score. A low score still gets explored, so every exploratory pull was a guaranteed failure.

So why's it in a post about green results? Because the router looked healthy. It picked arms, dispatched work, updated its scores, and did everything it was designed to do. Its sense that it was handling things came from the score being right. But a correct number that no rule acts on works out the same as no number. Nothing turned "bad" into "off."

The same post has a smaller version: a model listed under an endpoint where it didn't exist, a guaranteed 404 on every attempt. The bandit scored it down and kept spending task budget on it until I disabled it in the catalog.

## Required, and never seen to run

The fourth is [Six guards in one day that had never been shown to fail](/writing/six-guards-that-had-never-been-shown-to-fail/). It's the one where the pattern finally got a name.

A post-deploy smoke test captured a reply into a variable inside a subshell, so the assignment never reached the parent shell and checks 2 to 6 never ran. That script was the documented answer to "how do we know a deploy is good." A policy check marked required on one repo produced no check-run on the three merged pull requests I looked at, and if the merge rule only looks for failures, a check that never reports looks just like a pass. A fix for a git environment leak covered one fixture file out of three, and the leak was back within three days. A helper meant to replace a group's members on drift was handed an empty list, which would've removed everyone from a shared group.

None of those was red. Most of them weren't anything. They were declared, they looked present, and nobody, me included, had ever watched one fail.

That day had a version of it in my own reporting, too. I said a push had succeeded because the exit code I read came from `tail`, not from git, and a timeout had killed the push. Only `git ls-remote` showed what had happened. My report was a guard on my own claim, and I'd never tested that one either.

## What the four have in common

Line them up and the failure isn't really in the thing. It's in what I took as evidence.

- In the first, I took the absence of an error as success, and a log line as a write.
- In the second, I took a passing test as proof of how the runtime behaves.
- In the third, I took an accurate score as a decision.
- In the fourth, I took a check existing as a check working.

Each one is a report standing in for the thing it reports on. A report that's only ever been green hasn't told you anything yet, because you don't know what it looks like when it's wrong. Can it be wrong at all? If it can't, it's decoration.

That's why 100% makes me nervous now. Real systems fail a little, all the time. A check that's never once failed is either guarding something perfect or not guarding at all, and I know which one my code usually is.

## What I do now

Two habits. Both are cheap, and neither is clever.

**Feed it a known-bad and watch it fail.** Every check, gate or test I write or lean on gets run twice: once with an input it must refuse, and I read the refusal, and once with an input it must pass. For the smoke test, that's a deploy that returns the wrong body. For the required check, a pull request that breaks the policy. For the group helper, an empty list. For the timeout, a fake that never settles and ignores its signal. If I can't make it go red, I don't count its green.

**Measure the thing, not the report of it.** After a secrets write, I read the key back from the store through the supported read path. After a push, I ask the remote what it has, not the exit code of whatever happened to be piped last. After an outbound call, I read the response status and log it when it isn't a 2xx. The alert forwarder does that now, and it returns false so the alert isn't marked delivered. And for a provider that might be out of credit, the later fix in my router was a watchdog that checks whether the account is available and writes a flag the router refuses on. It doesn't count failures and hope somebody notices the count.

I won't pretend that's finished. The six-guards post says the known-bad rule was manual when I wrote it, and that a tool running every gate against a bad case would itself be a gate needing the same test. The three P0 fixes went out without a test file. These are habits, and habits live at some call sites and not at others.

But the question I ask has changed. I used to look at a green result and ask whether anything was wrong. Now I ask when I last saw it go red on purpose. If the answer's never, it isn't a result yet.
