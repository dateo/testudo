---
type: How-to
title: "Persona QA: walk the console as each persona"
description: "Seed the personas into a console, walk their tasks in a real browser, file one clean issue per finding, and rank the UI/UX per persona."
status: draft
tags: [development, testing, how-to, qa, ux]
timestamp: "2026-12-09T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-09T08:10:00Z }
---

# Persona QA: walk the console as each persona

The [personas](personas.md) say what each person must and must not be
able to do. The Go tests prove the permissions. This walk proves the
experience: can Hannah find the vouchers, does Rita understand why a
button is missing, does Olivia manage at night on a phone.

The walk is done by a person or an agent driving a browser (the
Playwright MCP server). It has five steps: start, seed, walk, file,
rank.

## 1. Start a console

Build and start a console with an empty storage directory, listening
where the browser reaches it. In the agent stack the browser runs in its
own container: listen on `0.0.0.0` and a port of `$STACK_PORTS`, and
open `http://<hostname>:<port>`.

```sh
go build -o "$Q/testudo" ./cmd/testudo
"$Q/testudo" web --listen 0.0.0.0:3000 --storage "$Q" --db "$Q/testudo.db" \
  --privsep=false --topology-fixtures 2> "$Q/daemon.log" &
grep -m1 -o 'password: .*' "$Q/daemon.log"      # the first-run password of testudo
```

## 2. Seed the personas

```sh
go run ./internal/testutil/personas/seed -url http://<hostname>:3000 \
  -password '<first-run password>' -out "$Q/personas.json"
```

The seed makes the three sites, the personas' own roles and one local
account with a random password per persona that has one (P01-P12, P14,
P15, and P20 disabled). `personas.json` (mode 0600) holds the logins;
it never goes into the repository, an issue or a report.

Every walk account is local, so the browser can sign in with a password,
and needs no second factor; Ada's tasks cover enrolling one.

## 3. Walk

One persona at a time, in a fresh browser context:

1. Sign in with the persona's login. Note where the persona lands.
2. Work through the persona's **Must be able to** list in
   [personas.md](personas.md), as the persona would: from the landing
   page, through the navigation and search, not by typing URLs. Count the
   clicks to each task's start.
3. Try each **Must not**: the control should be hidden or refused with a
   reason the persona understands.
4. After each step record: a screenshot, the console errors and failed
   requests (403s the persona was never meant to make count), and a
   one-line note in the persona's words ("I can't see where the vouchers
   are").
5. Olivia (P02) walks again at 390 × 844 (a phone). Rita (P10) walks
   with the keyboard only.

Edge personas: Ben (P20) must fail to sign in with a clear message;
Mallory (P21) tries the API without a session and with a cross-origin
request. Network personas (P13, P16, P17) are not walked in the console;
their journeys need the netns or lab setup.

## 4. File one issue per finding

A finding is one problem one persona hit, with evidence. Before filing,
search open issues (`gh issue list --search "<words>" --state open`) and
add to an existing one instead of opening a second.

Use the **UX finding** issue form
(`.github/ISSUE_TEMPLATE/ux_finding.yml`). The title says what is wrong,
in the product's words, not who found it:

```text
Guest access: a front-desk user lands on an overview she cannot read
```

Severity:

| Severity | Meaning |
| --- | --- |
| S1 blocker | The persona cannot do a task they must do, or can see or do what they must not |
| S2 major | Done only with a workaround, or the page shows wrong or misleading information |
| S3 minor | Friction: extra steps, unclear wording, a missing hint |
| S4 cosmetic | Layout, alignment, typography |

Labels: `ux`, `persona:<id>` (for example `persona:P12`) and
`severity:<s1..s4>`; an S1 that lets a persona see or do what they must
not is a `bug` too. A security problem that others could exploit is not
an issue: report it privately (SECURITY.md).

Never paste a password, a session cookie or a key into an issue.
Screenshots show fixture data only.

## 5. Rank the UI/UX per persona

Score each persona on five dimensions, 1 (bad) to 5 (good):

| Dimension | Question |
| --- | --- |
| Findability | Does the persona find where each task starts without help? |
| Task success | Are the "must" tasks done, and the "must not" ones refused? |
| Efficiency | Steps and clicks against the shortest path |
| Clarity | Labels, errors and permission messages the persona understands |
| Fit | The persona sees what their job needs and not the rest: no empty tiles, no 403 noise |

Each persona weighs what matters for their job (weight 2, the rest 1):

| Persona | Weighs double |
| --- | --- |
| P01 Ada | Task success, Clarity (a mistake locks everyone out) |
| P02 Olivia | Efficiency (on call, on a phone) |
| P03 Felix, P04 Nora | Efficiency |
| P05 Sam, P06 Marco | Fit (only their site) |
| P07 Priya | Clarity (the request she decides on) |
| P08 Jonas | Findability |
| P09 Lena | Findability, Efficiency (a caller is waiting) |
| P10 Rita | Clarity (why something is read-only) |
| P11 Aaron | Task success |
| P12 Hannah | Fit, Findability (not technical) |
| P14 Victor, P15 Dana | Task success |

The persona's score is the weighted mean scaled to 0-100; grade A
(≥ 90), B (≥ 75), C (≥ 60), D (≥ 40), E (< 40). The report ranks the
personas worst first, so the people the console fails most come first,
with the issues behind each score.

## The report

Each run writes `dist/qa/<date>/report.md` (not committed): the
console's version, the ranking table, per persona the tasks with their
result and click count, and the issues filed. Post the ranking table in
the tracking issue or PR when the run was for one.
