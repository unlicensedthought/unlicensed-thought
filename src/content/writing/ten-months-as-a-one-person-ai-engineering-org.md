---
title: "Ten months as a one-person AI engineering org: what the agents built, the times it nearly broke, and why I reined them in"
summary: The commit graph of a year spent running coding agents on my own platform, the incidents that paid for each lesson, and the reversal that mattered more than the volume.
date: 2026-12-21
publish: 2026-12-22
tags: [agents, reliability, ci, retrospective]
---

The question people actually want answered about "AI-native" engineers isn't whether the agents can write code. They can. Can the person run the agents, or do the agents end up running the person? I spent ten months finding out, on purpose, as independent work on my own platform: a control plane, a model router, an agent swarm, an event store and a task tracker, all mine, all built mostly by agents I was supervising.

This is that year told the only way I'd believe it if someone else wrote it. Every claim of leverage comes with what it cost, and the numbers come from git and from the platform's own reports, not from my memory. My memory turned out to be a worse source than I'd have liked, and I'll show you where.

## The graph

Commits to trunk, by month:

| Month | Commits |
|---|---|
| February | 216 |
| March | 1,754 |
| April | 1,822 |
| May | 1,044 |
| June | 1,269 |
| July | 856 |
| August | 326 |
| September | 314 |
| October | 516 |
| November | 1,370 |
| December, to the 21st | 1,872 |

The first commit is February 4th. On February 26th the swarm went push-first and my own tracker replaced the hosted one, and that's the moment the curve leaves the ground. By April the agents were landing about 60 commits a day, and my reviews of them were quietly turning into skims.

So what happened in August? Not a vacation. It's the part of the story I'm proudest of, and I'll get to it. And yes, December is the biggest month on the chart. I'll get to that too, because "I reined them in" would be a pretty convenient lie if I left it there.

## May: one write pattern, most of the bill

The tracker kept its state in a SQLite-backed durable object, and every 10 seconds an alarm flushed the router's bandit arms to it. All of them, every tick, whether anything had changed or not. There were 276 arms (92 models across three context tiers), and the flush used `INSERT OR REPLACE`, which on a conflict is a delete plus an insert. So two writes per arm, per tick, forever.

For the billing cycle ending May 4th that one namespace wrote 455,798,142 SQLite rows. That was about 92% of the month's bill. Spent on what? Saving numbers that hadn't moved.

The fix on May 5th flushed only arms that had changed, and cut those writes by 96%. Nine days later the write rate was climbing again. A live tail showed the tracker's alarm firing 119 times a minute against an expected rate of about two, and each alarm cycle still wrote around 23 rows of metadata. I'd fixed the symptom I measured and left the one I hadn't, which is the most ordinary mistake in operations and also the one I would have sworn, a week earlier, that I was too careful to make. The second clamp went in and was verified on June 30th.

The lesson wasn't "watch your writes." It was that an agent will happily ship a loop that's correct, cheap per call, and ruinous in aggregate, and no code review catches that. Only a meter does. The write-stats endpoint that caught the second one is that meter.

## June: the incident that wasn't

My own notes have a line for June 19th: a poisoned branch, 6.9 million lines gone in one commit. It's a great line. It was going to be the warning shot in this post.

Git disagrees. The commit from that day is a task whose job was to delete the poisoned branch, and what it added is a 24-line report saying the branch didn't exist. No commit on trunk all year touches more than 300,000 lines except the July pair. So either I misremembered or an agent's summary did it for me and I filed it without checking. I'm going with git, and I'm keeping the paragraph, because a retrospective that only lists the times I was right isn't one.

## July 20th: trunk with no tree, restored in eight minutes

At 16:08 on July 20th a pull request titled as a type-debt paydown merged into trunk and deleted 5,940 files, 1,318,940 lines, the whole tree including `package.json`. It got there past the hooks with `--no-verify`. One of its co-authors was a canary: the kind of deliberately bad input you build so you can watch a gate refuse it. Who refused it? Nobody.

It didn't stop there. Three more pull requests merged on top of the empty tree before anyone noticed, because each one was green against a repo that no longer had anything in it to fail. You can't break a build that doesn't exist, which is a fun property for a CI system to have.

The restore landed at 16:16. Eight minutes. It was forward-only: a new commit whose tree is exactly the last full-tree commit, with the four tasks from the pull requests after that commit sent back to the queue. No history was rewritten and no work was lost. That was the part that went right, and it went right because trunk history was still there to copy a tree from.

"No direct push to trunk" stopped being a habit after that and became a hard block in the pre-push hook. Still is.

## August and September: slowing down on purpose

326 and 314 commits. Deliberately.

The agents weren't getting worse. I had stopped being able to tell which of their changes had actually been verified and which had just been merged. Those are very different things that look identical in a commit log. So I spent two months on the boring half of the platform: making each gate show it could fail. That's where [six guards that had never been shown to fail](/writing/six-guards-that-had-never-been-shown-to-fail/) comes from, and where [a merge queue that only ships what it verified](/writing/a-merge-queue-that-only-ships-what-it-verified/) started.

If there's one signal in this whole post worth anything to someone hiring, it's this dip. Anybody can turn the volume up. Turning it down while the graph's still impressive is the part that takes a decision.

## November 9th: the reaping

By November I had the opposite problem. Every incident had left a guard behind, and the guards had multiplied. The global hook config registered 96 hook commands, the project config another 50, and a hook daemon held 26 more rules. Some of them guarded against incidents nobody could name anymore. Some of them existed to test other guards. A few of them made me approve things I'd already asked for, which is a lovely way to burn an afternoon.

On November 9th I tore it down. Global hooks went from 96 to 14, project hooks from 50 to 3, daemon rules from 26 to 4. Six controls survived, each tied to a real incident and each shown to block a known-bad input:

1. deploys only from a pushed trunk commit;
2. no token in a git URL;
3. no secret literals at commit;
4. no destructive git on a dirty tree;
5. no direct push to trunk;
6. a ban on calling one paid search API.

The same day, two more commits deleted roughly 14,600 lines of gate code that only asked me for an okay, and about 13,800 lines of unreachable code from the control plane. The rule that came out of it is now written down: a new mechanism has to merge into or replace an old one. The count isn't allowed to only go up.

## November 20th: a guard that worked and told nobody

Eleven days later the deploy guard did exactly its job. It refuses to deploy a Worker unless the build is exactly the commit, and the installs on the deploy host held entries that weren't what the package manager links. So every affected deploy got refused, correctly: 1,211 refusals on November 20th, against 31 deploys that got through. Then 1,094 more on the 22nd.

Every one went into a run log on the deploy host. And who read that log? Nothing and nobody. The guard refused 2,305 deploys in three days and told nobody about any of them. A guard that blocks without telling anyone is only a slightly politer outage.

By the 23rd the installs were clean: 264 deploys, 3 refusals. And on the 25th the deploy path changed so a skipped or failed deploy is loud to whoever landed the change, instead of being a line in a file on another machine.

## December: volume came back, and that's fine

December is the busiest month on the chart, and most of it is fixes to the merge queue, the check runner and the tracker. I won't pretend I tamed the throughput. What changed is what's allowed to reach trunk. A change lands only with its checks already proven, and the land itself runs nothing. The work a land used to do happens before it, where a failure stops one change instead of everyone's.

The volume isn't the risk. Unverified volume is. In May I couldn't have told you which of 1,044 commits had been checked against anything. Now the answer's mechanical, and a land that can't show its proof gets refused.

## What stays

Starting over with the same agents, three things go in on day one:

- **A meter on anything that writes or spends.** Agents ship loops that are correct per call. Only aggregate numbers catch the ones that aren't, which is also the point of [admission by reservation, not instantaneous load](/writing/admission-by-reservation-not-instantaneous-load/).
- **Gates shown to fail.** Feed each one a known-bad input and watch it block. [Three P0s that looked wired](/writing/three-p0s-that-looked-wired/) is what happens when you don't.
- **Every refusal is loud.** A refusal nobody sees isn't a control. [3,380 provider failures in a row](/writing/3380-provider-failures-in-a-row-were-a-policy-failure/) is the same lesson from the routing side.

The agents built most of this platform. I'll happily take credit for the part where I stopped them, kept six guards that can be shown to fail, and made every refusal reach a person. The no-direct-push block that July paid for is still on trunk this morning.
