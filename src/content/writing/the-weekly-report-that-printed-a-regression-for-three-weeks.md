---
title: The weekly report that printed a regression for three weeks
summary: A cost change in a model router dropped a classifier's agreement by 13 to 24 points. The weekly eval printed every bad number and compared it with nothing, so it took five weeks and a person to notice.
date: 2026-11-16
publish: 2026-12-08
tags: [evals, llm, release-gates]
---

A golden set with no baseline comparison isn't an eval. It's a logging job. I had one, it logged a 24-point regression in an LLM feature three Mondays running, and nobody noticed until the rows got laid side by side for an unrelated reason.

This is that incident, with the product, provider and model names taken out. The numbers are the project's own stored weekly rows. It's the reason [goldenwatch](https://github.com/unlicensedthought/goldenwatch) gates against a baseline instead of printing a score and wishing you luck.

## The setup

The feature classified incoming messages. The golden set was 38 hand-labelled cases, and every Monday a job ran each one through the classifier and through a generation step after it.

It tracked two numbers. The first was agreement between the classifier's structured output and the labels. The second was a mechanical pass rate on the generated text. The weekly report printed both. And it compared them with nothing at all.

## What happened

| Date | Agreement | Note |
|---|---|---|
| 2026-10-05 | 89.5% | baseline run |
| 2026-10-05 | 86.8% | baseline run |
| 2026-10-12 | 89.5% | baseline run |
| 2026-10-13 | | router change: provider fallback order reordered for quota and cost |
| 2026-10-26 | 71.1% | 18.4 points down |
| 2026-11-02 | 76.3% | 13.2 points down |
| 2026-11-09 | 65.8% | 23.7 points down |
| 2026-11-16 | 89.5% | after the fix |

So what changed? No prompt changed. No case changed. The same model family was now being served first by a different hosting provider, and that was enough.

The errors had one shape. In the worst run, 12 of the 13 disagreeing cases were two yes/no flags coming back false where the label said true. The classifier had just stopped raising its two warning flags. No error. No noise. Just fewer flags. The free-form category field stayed at one error the whole time, which is a lovely detail if you enjoy being misled by the part that still works.

## Why nobody saw it

Three bad runs went by. It was found on 2026-11-16, about five weeks after the change, by laying the weekly rows side by side during a review of cost and latency. Three things hid it.

**Nothing compared the week with a baseline.** The report printed 71.1% exactly the way it had printed 89.5%. Same font, same row, same cheerful lack of opinion.

**The other number went up.** Over the same runs, the pass rate on generated text rose from the 70s into the 80s. One metric fell while the other climbed, so the report read as mixed, not broken. Mixed is the most dangerous word a dashboard can make you think.

**It wasn't a prompt change.** It was a routing change made for cost, in a different part of the system, with no reason to think about the classifier. Nobody runs the evals after reordering a fallback list. That's the whole problem in one sentence.

## Was the set just too small?

That was my first excuse, so it's worth checking. Could 38 cases even see a drop like this? A 38-case set is small. For a feature at 89.5%, it has about a 29% chance of catching a 5-point drop, and 61% for a 10-point drop (one-sided test at 5%).

But this drop wasn't 5 points. It was 13 to 24, and for drops that size the same 38 cases have a 76% to 98% chance of seeing it:

```ts
import { detectionPower } from 'goldenwatch';

detectionPower(38, 0.895, 0.05);  // 0.29
detectionPower(38, 0.895, 0.132); // 0.76
detectionPower(38, 0.895, 0.237); // 0.98
```

So the set could see it. The report couldn't. I'd built an instrument with decent eyesight and then never asked it to look at anything.

## What a gate does with the same rows

Store the 2026-10-12 run as the baseline. With goldenwatch's default tolerance of 3 points, `regressionGate` returns `regressed` on 2026-10-26, the first run after the change. That's three weeks earlier than I found it, and it happens on the run itself, not whenever a person gets curious.

Tag the cases by the behaviour they exercise, with the two flags as tags, and the gate also names which tags fell. That's the part that took five weeks to learn by hand: not "agreement dropped", but "the classifier stopped flagging things".

## How it got pinned and fixed

By elimination, which is the unglamorous way most of these go. The one commit that touched a prompt file in that window didn't touch the classification prompt. The cases had no commits at all. The router order was the only change left standing. So, the router. Turning the model's reasoning mode on and off made no visible difference, so it wasn't that either.

The fix sent the classification step alone back to the original provider and left every other call on the new order. The next run scored 89.5%. Back where it started, five weeks late.

## What I'd tell you to take from it

1. **Gate on a baseline.** A score with nothing to compare against is a diary entry.
2. **Store the baseline with the dataset's hash,** so an edited set can't be compared with an old one by accident.
3. **Tag cases by behaviour.** A per-tag fall names the broken behaviour on the day it breaks.
4. **Treat a routing or provider change as a model change.** Run the golden set on it before it ships, not the Monday after.
5. **Know what your set size can and can't see,** and print it in the report next to the score.

The report did its job perfectly, three weeks in a row. It just never had a job worth doing.
